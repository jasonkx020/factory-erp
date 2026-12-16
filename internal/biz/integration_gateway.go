package biz

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/integration"
)

// IntegrationClient talks to the peer process. Nil means in-process (combined or owner).
type IntegrationClient struct {
	BaseURL string
	Token   string
	HTTP    *http.Client
}

func (s *Services) useRemoteLedger() bool {
	return s.Remote != nil && s.Remote.BaseURL != "" && s.Role == "mes"
}

func (s *Services) ledgerDB() *sql.DB {
	if s.ErpDB != nil {
		return s.ErpDB
	}
	return s.DB
}

// splitLedger is true when inventory rows live outside the process database.
func (s *Services) splitLedger() bool {
	return s.useRemoteLedger() || (s.ErpDB != nil && s.ErpDB != s.DB)
}

func (s *Services) ensureIntegrationTables() {
	db := s.ledgerDB()
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS int_stock_move (
		idempotency_key TEXT PRIMARY KEY,
		txn_id BIGINT NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT NOW()
	)`)
	_, _ = db.Exec(`ALTER TABLE int_stock_move ADD COLUMN IF NOT EXISTS id BIGSERIAL`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS int_piecework_entry (
		id BIGSERIAL PRIMARY KEY,
		idempotency_key TEXT NOT NULL UNIQUE,
		worker_id BIGINT NOT NULL,
		process_id BIGINT NOT NULL,
		biz_date TEXT NOT NULL,
		qty DOUBLE PRECISION NOT NULL DEFAULT 0,
		amount DOUBLE PRECISION NOT NULL DEFAULT 0,
		rate DOUBLE PRECISION NOT NULL DEFAULT 0,
		status TEXT NOT NULL DEFAULT 'open',
		created_at TEXT NOT NULL DEFAULT NOW()
	)`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS int_farmer_receipt (
		idempotency_key TEXT PRIMARY KEY,
		settlement_id BIGINT NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL DEFAULT NOW()
	)`)
	_, _ = db.Exec(`ALTER TABLE int_farmer_receipt ADD COLUMN IF NOT EXISTS id BIGSERIAL`)
	_, _ = db.Exec(`CREATE TABLE IF NOT EXISTS int_production_order (
		idempotency_key TEXT PRIMARY KEY,
		doc_no TEXT NOT NULL,
		product_id BIGINT NOT NULL DEFAULT 0,
		qty DOUBLE PRECISION NOT NULL DEFAULT 0,
		biz_date TEXT NOT NULL DEFAULT '',
		created_at TEXT NOT NULL DEFAULT NOW()
	)`)
	_, _ = db.Exec(`ALTER TABLE inv_stock_txn_line ADD COLUMN IF NOT EXISTS batch_no TEXT`)
}

type rowExec interface {
	Exec(query string, args ...any) (sql.Result, error)
	QueryRow(query string, args ...any) *sql.Row
}

func (s *Services) postStockMoveLocal(m integration.StockMove) (int64, error) {
	s.ensureIntegrationTables()
	db := s.ledgerDB()
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var existing int64
	err = tx.QueryRow(`SELECT txn_id FROM int_stock_move WHERE idempotency_key=?`, m.IdempotencyKey).Scan(&existing)
	if err == nil && existing > 0 {
		return existing, nil
	}
	if m.Qty < 0 {
		m.Qty = -m.Qty
	}
	if m.BizDate == "" {
		m.BizDate = time.Now().Format("2006-01-02")
	}
	if m.DocNo == "" {
		m.DocNo = "INT-" + m.IdempotencyKey
	}
	if m.ClearBox && m.BoardCodeID > 0 {
		if m.Direction == "" {
			m.Direction = "out"
		}
		if m.Qty <= 0 {
			_ = tx.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM inv_balance WHERE COALESCE(board_code_id,0)=?`, m.BoardCodeID).Scan(&m.Qty)
		}
	}
	dir := strings.ToLower(m.Direction)
	if dir != "in" && dir != "out" {
		return 0, fmt.Errorf("DIRECTION_REQUIRED")
	}
	res, err := tx.Exec(`INSERT INTO inv_stock_txn(doc_no, doc_type, biz_date, status, warehouse_id, remark) VALUES(?,?,?,'posted',?,?)`,
		m.DocNo, m.DocType, m.BizDate, m.WarehouseID, m.Remark)
	if err != nil {
		return 0, err
	}
	tid, _ := res.LastInsertId()
	_, _ = tx.Exec(`SAVEPOINT lineins`)
	if _, err = tx.Exec(`INSERT INTO inv_stock_txn_line(txn_id, line_no, product_id, qty, base_qty, direction, batch_no) VALUES(?,?,?,?,?,?,?)`,
		tid, 1, m.ProductID, m.Qty, m.Qty, dir, m.BatchNo); err != nil {
		_, _ = tx.Exec(`ROLLBACK TO SAVEPOINT lineins`)
		if _, err = tx.Exec(`INSERT INTO inv_stock_txn_line(txn_id, line_no, product_id, qty, base_qty, direction) VALUES(?,?,?,?,?,?)`,
			tid, 1, m.ProductID, m.Qty, m.Qty, dir); err != nil {
			return 0, err
		}
	}
	_, _ = tx.Exec(`RELEASE SAVEPOINT lineins`)
	if m.ClearBox && m.BoardCodeID > 0 {
		if _, err = tx.Exec(`UPDATE inv_balance SET qty=0 WHERE COALESCE(board_code_id,0)=?`, m.BoardCodeID); err != nil {
			return 0, err
		}
	} else {
		delta := m.Qty
		if dir == "out" {
			delta = -m.Qty
		}
		if m.BoardCodeID > 0 {
			var bid int64
			var onHand float64
			qerr := tx.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? AND COALESCE(board_code_id,0)=? LIMIT 1`,
				m.WarehouseID, m.ProductID, m.BoardCodeID).Scan(&bid, &onHand)
			if qerr == nil {
				newQty := onHand + delta
				if newQty < -0.0001 {
					return 0, fmt.Errorf("INSUFFICIENT_STOCK")
				}
				if _, err = tx.Exec(`UPDATE inv_balance SET qty=? WHERE id=?`, newQty, bid); err != nil {
					return 0, err
				}
			} else if _, err = tx.Exec(`INSERT INTO inv_balance(warehouse_id, location_id, product_id, batch_no, board_code_id, qty) VALUES(?,0,?,?,?,?)`,
				m.WarehouseID, m.ProductID, m.BatchNo, m.BoardCodeID, delta); err != nil {
				return 0, err
			}
		} else if err = s.adjustBalanceOn(tx, m.WarehouseID, m.ProductID, m.BatchNo, delta); err != nil {
			return 0, err
		}
	}
	if _, err = tx.Exec(`INSERT INTO int_stock_move(idempotency_key, txn_id) VALUES(?,?)`, m.IdempotencyKey, tid); err != nil {
		_ = tx.Rollback()
		var again int64
		if qerr := db.QueryRow(`SELECT txn_id FROM int_stock_move WHERE idempotency_key=?`, m.IdempotencyKey).Scan(&again); qerr == nil && again > 0 {
			return again, nil
		}
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return tid, nil
}

func (s *Services) adjustBalanceOn(db rowExec, warehouseID, productID int64, batchNo string, delta float64) error {
	var id int64
	var qty float64
	var err error
	if batchNo != "" {
		err = db.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? AND COALESCE(batch_no,'')=? LIMIT 1`,
			warehouseID, productID, batchNo).Scan(&id, &qty)
	}
	if err == sql.ErrNoRows || batchNo == "" {
		err = db.QueryRow(`SELECT id, qty FROM inv_balance WHERE warehouse_id=? AND product_id=? ORDER BY id LIMIT 1`,
			warehouseID, productID).Scan(&id, &qty)
	}
	if err == sql.ErrNoRows {
		_, err = db.Exec(`INSERT INTO inv_balance(warehouse_id, location_id, product_id, batch_no, board_code_id, qty) VALUES(?,0,?,?,0,?)`,
			warehouseID, productID, batchNo, delta)
		return err
	}
	if err != nil {
		return err
	}
	newQty := qty + delta
	if newQty < -0.0001 {
		return fmt.Errorf("INSUFFICIENT_STOCK")
	}
	_, err = db.Exec(`UPDATE inv_balance SET qty=? WHERE id=?`, newQty, id)
	return err
}

func (s *Services) postPieceworkLocal(m integration.PieceworkEntry) error {
	s.ensureIntegrationTables()
	tx, err := s.ledgerDB().Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec(`INSERT INTO int_piecework_entry(idempotency_key, worker_id, process_id, biz_date, qty, amount, rate)
		VALUES(?,?,?,?,?,?,?) ON CONFLICT (idempotency_key) DO NOTHING`,
		m.IdempotencyKey, m.WorkerID, m.ProcessID, m.BizDate, m.Qty, m.Amount, m.Rate); err != nil {
		return err
	}
	return tx.Commit()
}

func (s *Services) postFarmerReceiptLocal(m integration.FarmerReceipt) (int64, error) {
	s.ensureIntegrationTables()
	db := s.ledgerDB()
	tx, err := db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback() }()
	var existing int64
	if err := tx.QueryRow(`SELECT settlement_id FROM int_farmer_receipt WHERE idempotency_key=?`, m.IdempotencyKey).Scan(&existing); err == nil && existing > 0 {
		return existing, nil
	}
	var existID int64
	_ = tx.QueryRow(`SELECT id FROM pur_farmer_settlement WHERE weigh_ticket_id=? ORDER BY id DESC LIMIT 1`, m.WeighTicketID).Scan(&existID)
	if existID > 0 {
		if _, err = tx.Exec(`INSERT INTO int_farmer_receipt(idempotency_key, settlement_id) VALUES(?,?) ON CONFLICT (idempotency_key) DO NOTHING`, m.IdempotencyKey, existID); err != nil {
			return 0, err
		}
		if err = tx.Commit(); err != nil {
			return 0, err
		}
		return existID, nil
	}
	if m.UnitPrice <= 0 {
		if m.Grade != "" {
			_ = tx.QueryRow(`SELECT unit_price FROM pur_grade_price WHERE grade=? AND status='active'`, m.Grade).Scan(&m.UnitPrice)
		}
		if m.UnitPrice <= 0 && m.FarmerID > 0 {
			_ = tx.QueryRow(`SELECT COALESCE(default_unit_price,0) FROM pur_farmer WHERE id=?`, m.FarmerID).Scan(&m.UnitPrice)
		}
	}
	goods, total := settleAmount(m.NetWeight, m.UnitPrice, m.FreightFee, m.LoadingFee, m.WeighFee)
	docNo := fmt.Sprintf("FS%d%04d", m.WeighTicketID, m.WeighTicketID%10000)
	if m.BizDate == "" {
		m.BizDate = time.Now().Format("2006-01-02")
	}
	var supplierID int64
	if m.WeighTicketID > 0 {
		_ = tx.QueryRow(`SELECT COALESCE(supplier_id,0) FROM pur_weigh_ticket WHERE id=?`, m.WeighTicketID).Scan(&supplierID)
	}
	res, err := tx.Exec(`INSERT INTO pur_farmer_settlement(doc_no, farmer_id, supplier_id, weigh_ticket_id, biz_date, net_weight, unit_price, amount, status, remark,
		freight_fee, loading_fee, weigh_fee, goods_amount)
		VALUES(?,?,?,?,?,?,?,?,'settle_pending',?,?,?,?,?)`,
		docNo, m.FarmerID, nullIf0(supplierID), m.WeighTicketID, m.BizDate, m.NetWeight, m.UnitPrice, total, m.Remark,
		m.FreightFee, m.LoadingFee, m.WeighFee, goods)
	if err != nil {
		// fallback without supplier_id
		res, err = tx.Exec(`INSERT INTO pur_farmer_settlement(doc_no, farmer_id, weigh_ticket_id, biz_date, net_weight, unit_price, amount, status, remark,
			freight_fee, loading_fee, weigh_fee, goods_amount)
			VALUES(?,?,?,?,?,?,?,'settle_pending',?,?,?,?,?)`,
			docNo, m.FarmerID, m.WeighTicketID, m.BizDate, m.NetWeight, m.UnitPrice, total, m.Remark,
			m.FreightFee, m.LoadingFee, m.WeighFee, goods)
	}
	if err != nil {
		return 0, err
	}
	sid, _ := res.LastInsertId()
	if _, err = tx.Exec(`INSERT INTO int_farmer_receipt(idempotency_key, settlement_id) VALUES(?,?)`, m.IdempotencyKey, sid); err != nil {
		return 0, err
	}
	if err = tx.Commit(); err != nil {
		return 0, err
	}
	return sid, nil
}

func (c *IntegrationClient) post(path string, body any, out any) error {
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 15 * time.Second}
	}
	b, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(c.BaseURL, "/")+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Integration-Token", c.Token)
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	raw, _ := io.ReadAll(res.Body)
	var env struct {
		Code int             `json:"code"`
		Msg  string          `json:"msg"`
		Data json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("INTEGRATION_BAD_RESPONSE")
	}
	if env.Code != 1 {
		if env.Msg == "" {
			env.Msg = "INTEGRATION_FAILED"
		}
		return fmt.Errorf("%s", env.Msg)
	}
	if out != nil && len(env.Data) > 0 {
		return json.Unmarshal(env.Data, out)
	}
	return nil
}

func (s *Services) handleIntegration(c *gin.Context, method, openapiPath string) bool {
	if !strings.HasPrefix(openapiPath, "/api/v1/integration/") {
		return false
	}
	if openapiPath == "/api/v1/integration/outbox" || openapiPath == "/api/v1/integration/outbox/{id}/replay" || openapiPath == "/api/v1/integration/reconcile" {
		return s.handleOutboxAdmin(c, method, openapiPath)
	}
	if !s.allowIntegration(c) {
		return true
	}
	switch {
	case openapiPath == "/api/v1/integration/stock-moves" && method == "POST":
		var m integration.StockMove
		if err := c.ShouldBindJSON(&m); err != nil {
			api.FailJSON(c, "BAD_BODY")
			return true
		}
		id, err := s.postStockMoveLocal(m)
		if err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		api.OK(c, gin.H{"txn_id": id})
		return true
	case openapiPath == "/api/v1/integration/piecework-entries" && method == "POST":
		var m integration.PieceworkEntry
		if err := c.ShouldBindJSON(&m); err != nil {
			api.FailJSON(c, "BAD_BODY")
			return true
		}
		if err := s.postPieceworkLocal(m); err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		api.OK(c, gin.H{"ok": true})
		return true
	case openapiPath == "/api/v1/integration/farmer-receipts" && method == "POST":
		var m integration.FarmerReceipt
		if err := c.ShouldBindJSON(&m); err != nil {
			api.FailJSON(c, "BAD_BODY")
			return true
		}
		id, err := s.postFarmerReceiptLocal(m)
		if err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		api.OK(c, gin.H{"settlement_id": id})
		return true
	case openapiPath == "/api/v1/integration/inbox-exists" && method == "POST":
		var body struct {
			Keys []string `json:"keys"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			api.FailJSON(c, "BAD_BODY")
			return true
		}
		api.OK(c, gin.H{"items": s.inboxExists(body.Keys)})
		return true
	case openapiPath == "/api/v1/integration/masters" && method == "GET":
		api.OK(c, s.integrationMasters(c.Query("since")))
		return true
	case openapiPath == "/api/v1/integration/production-orders" && method == "POST":
		var m integration.ProductionOrder
		if err := c.ShouldBindJSON(&m); err != nil {
			api.FailJSON(c, "BAD_BODY")
			return true
		}
		s.ensureIntegrationTables()
		db := s.DB
		if s.Role == "erp" && s.MesDB != nil {
			db = s.MesDB
		}
		_, err := db.Exec(`INSERT INTO int_production_order(idempotency_key, doc_no, product_id, qty, biz_date) VALUES(?,?,?,?,?)
			ON CONFLICT (idempotency_key) DO NOTHING`, m.IdempotencyKey, m.DocNo, m.ProductID, m.Qty, m.BizDate)
		if err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		api.OK(c, gin.H{"ok": true})
		return true
	case openapiPath == "/api/v1/integration/wip" && method == "GET":
		api.OK(c, gin.H{"list": s.integrationWIP()})
		return true
	case openapiPath == "/api/v1/integration/station-events" && method == "GET":
		api.OK(c, gin.H{"list": s.integrationStationEvents()})
		return true
	}
	api.FailJSON(c, "NOT_FOUND")
	return true
}

func (s *Services) allowIntegration(c *gin.Context) bool {
	token := c.GetHeader("X-Integration-Token")
	if s.IntegrationToken != "" && token == s.IntegrationToken {
		return true
	}
	api.FailJSON(c, "INTEGRATION_UNAUTHORIZED")
	return false
}

func (s *Services) integrationMasters(since string) gin.H {
	db := s.ledgerDB()
	limit := " LIMIT 200"
	sinceClause := ""
	args := []any{}
	if since != "" {
		sinceClause = " AND created_at>=?"
		args = append(args, since)
	}
	products := queryMaps(db, `SELECT id, code, name, product_type, status FROM prd_product WHERE COALESCE(is_deleted,0)=0`+sinceClause+limit, args...)
	wh := queryMaps(db, `SELECT id, code, name, warehouse_type, status FROM inv_warehouse WHERE 1=1`+sinceClause+limit, args...)
	farmers := queryMaps(db, `SELECT id, code, name, mobile, status FROM pur_farmer WHERE COALESCE(is_deleted,0)=0`+sinceClause+limit, args...)
	employees := queryMaps(db, `SELECT id, emp_no, name, status FROM hr_employee WHERE status='active'`+limit)
	rates := queryMaps(db, `SELECT id, process_id, rate, status FROM pay_process_wage_rate WHERE status='active'`+limit)
	return gin.H{"products": products, "warehouses": wh, "farmers": farmers, "employees": employees, "wage_rates": rates, "as_of": time.Now().Format(time.RFC3339)}
}

func (s *Services) integrationWIP() []gin.H {
	db := s.DB
	if s.Role == "erp" && s.MesDB != nil {
		db = s.MesDB
	}
	return queryMaps(db, `SELECT id, board_code, trace_code, process_id, worker_id, issue_kg, completed_kg, status
		FROM pd_process_issue WHERE status='open' ORDER BY id DESC LIMIT 200`)
}

func (s *Services) integrationStationEvents() []gin.H {
	db := s.DB
	if s.Role == "erp" && s.MesDB != nil {
		db = s.MesDB
	}
	return queryMaps(db, `SELECT id, event_type, biz_date, board_code, trace_code, process_id, worker_id, kg, amount
		FROM pd_station_flow_log ORDER BY id DESC LIMIT 200`)
}

func queryMaps(db *sql.DB, q string, args ...any) []gin.H {
	rows, err := db.Query(q, args...)
	if err != nil {
		return []gin.H{}
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	out := []gin.H{}
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			continue
		}
		m := gin.H{}
		for i, col := range cols {
			m[col] = vals[i]
		}
		out = append(out, m)
	}
	return out
}
