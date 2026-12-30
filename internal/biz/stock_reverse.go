package biz

import (
	"database/sql"
	"fmt"
	"strings"
	"time"
)

func (s *Services) reversePostedStockTxn(id int64) (int64, error) {
	var status, docNo, docType, bizDate, remark string
	var wh int64
	err := s.DB.QueryRow(`SELECT status, doc_no, doc_type, COALESCE(biz_date,''), COALESCE(warehouse_id,0), COALESCE(remark,'')
		FROM inv_stock_txn WHERE id=? AND COALESCE(is_deleted,0)=0`, id).Scan(&status, &docNo, &docType, &bizDate, &wh, &remark)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("NOT_FOUND")
	}
	if err != nil {
		return 0, err
	}
	if strings.HasPrefix(docNo, "REV-") {
		return 0, fmt.Errorf("DOC_LOCKED")
	}
	if status == "reversed" {
		var revID int64
		_ = s.DB.QueryRow(`SELECT id FROM inv_stock_txn WHERE doc_no=?`, "REV-"+docNo).Scan(&revID)
		return revID, nil
	}
	if status != "posted" {
		return 0, fmt.Errorf("DOC_NOT_POSTED")
	}
	if wh == 0 {
		wh = 1
	}
	rows, err := s.DB.Query(`SELECT product_id, qty, COALESCE(direction,'in'), COALESCE(batch_no,''), COALESCE(board_code_id,0)
		FROM inv_stock_txn_line WHERE txn_id=? ORDER BY id`, id)
	legacyLines := false
	if err != nil {
		legacyLines = true
		rows, err = s.DB.Query(`SELECT product_id, qty, COALESCE(direction,'in') FROM inv_stock_txn_line WHERE txn_id=? ORDER BY id`, id)
		if err != nil {
			return 0, err
		}
	}
	type line struct {
		pid   int64
		qty   float64
		dir   string
		batch string
		board int64
	}
	lines := []line{}
	for rows.Next() {
		var l line
		if legacyLines {
			if nerr := rows.Scan(&l.pid, &l.qty, &l.dir); nerr != nil {
				continue
			}
		} else if nerr := rows.Scan(&l.pid, &l.qty, &l.dir, &l.batch, &l.board); nerr != nil {
			continue
		}
		lines = append(lines, l)
	}
	_ = rows.Close()
	if len(lines) == 0 {
		return 0, fmt.Errorf("TXN_LINE_REQUIRED")
	}
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	revNo := "REV-" + docNo
	var exist int64
	if qerr := tx.QueryRow(`SELECT id FROM inv_stock_txn WHERE doc_no=?`, revNo).Scan(&exist); qerr == nil && exist > 0 {
		_, _ = tx.Exec(`UPDATE inv_stock_txn SET status='reversed' WHERE id=?`, id)
		if err = tx.Commit(); err != nil {
			return 0, err
		}
		return exist, nil
	}
	res, err := tx.Exec(`INSERT INTO inv_stock_txn(doc_no, doc_type, biz_date, status, warehouse_id, remark)
		VALUES(?,?,?,'posted',?,?)`, revNo, docType+"_reverse", bizDate, wh, "reverse of "+docNo+"; "+remark)
	if err != nil {
		return 0, err
	}
	revID, _ := res.LastInsertId()
	if revID <= 0 {
		_ = tx.QueryRow(`SELECT id FROM inv_stock_txn WHERE doc_no=?`, revNo).Scan(&revID)
	}
	for i, l := range lines {
		originalOut := strings.EqualFold(l.dir, "out") || strings.Contains(strings.ToLower(docType), "out")
		revDir := "out"
		delta := -l.qty
		if originalOut {
			revDir = "in"
			delta = l.qty
		}
		_, _ = tx.Exec(`SAVEPOINT revline`)
		if _, err = tx.Exec(`INSERT INTO inv_stock_txn_line(txn_id, line_no, product_id, qty, base_qty, direction, batch_no, board_code_id)
			VALUES(?,?,?,?,?,?,?,?)`, revID, i+1, l.pid, l.qty, l.qty, revDir, l.batch, l.board); err != nil {
			_, _ = tx.Exec(`ROLLBACK TO SAVEPOINT revline`)
			if _, err = tx.Exec(`INSERT INTO inv_stock_txn_line(txn_id, line_no, product_id, qty, base_qty, direction) VALUES(?,?,?,?,?,?)`,
				revID, i+1, l.pid, l.qty, l.qty, revDir); err != nil {
				return 0, err
			}
		}
		_, _ = tx.Exec(`RELEASE SAVEPOINT revline`)
		if err = s.adjustReverseBalance(tx, wh, l.pid, l.batch, l.board, delta); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Exec(`UPDATE inv_stock_txn SET status='reversed' WHERE id=?`, id); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return revID, nil
}

func (s *Services) adjustReverseBalance(tx *sql.Tx, wh, pid int64, batch string, board int64, delta float64) error {
	var bid int64
	var onHand float64
	var qerr error
	if board > 0 {
		qerr = tx.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? AND COALESCE(board_code_id,0)=? LIMIT 1`,
			wh, pid, board).Scan(&bid, &onHand)
	} else {
		qerr = tx.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? AND COALESCE(batch_no,'')=? AND COALESCE(location_id,0)=0 AND COALESCE(board_code_id,0)=0`,
			wh, pid, batch).Scan(&bid, &onHand)
		if qerr != nil && batch == "" {
			qerr = tx.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? AND batch_no='' AND location_id=0 AND board_code_id=0`,
				wh, pid).Scan(&bid, &onHand)
		}
	}
	if qerr != nil {
		if delta < 0 {
			return fmt.Errorf("INSUFFICIENT_STOCK")
		}
		_, err := tx.Exec(`INSERT INTO inv_balance(warehouse_id, location_id, product_id, batch_no, board_code_id, qty) VALUES(?,0,?,?,?,?)`,
			wh, pid, batch, board, delta)
		return err
	}
	nq := onHand + delta
	if nq < -0.0001 {
		return fmt.Errorf("INSUFFICIENT_STOCK")
	}
	_, err := tx.Exec(`UPDATE inv_balance SET qty=? WHERE id=?`, nq, bid)
	return err
}
