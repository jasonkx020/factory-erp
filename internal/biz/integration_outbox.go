package biz

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/alert"
	"erp/internal/api"
	"erp/internal/integration"
	"erp/internal/middleware"
)

func (s *Services) ensureOutboxTable() {
	s.ensureOutboxTableTx(nil)
}

func (s *Services) ensureOutboxTableTx(tx *sql.Tx) {
	createSQL := `CREATE TABLE IF NOT EXISTS int_outbox (
		id BIGSERIAL PRIMARY KEY,
		kind TEXT NOT NULL,
		idempotency_key TEXT NOT NULL UNIQUE,
		payload_json TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'pending',
		attempts INTEGER NOT NULL DEFAULT 0,
		next_retry_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		last_error TEXT NOT NULL DEFAULT '',
		remote_id BIGINT NOT NULL DEFAULT 0,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
		updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`
	indexSQL := `CREATE INDEX IF NOT EXISTS idx_int_outbox_due ON int_outbox (status, next_retry_at)`
	if tx != nil {
		_, _ = tx.Exec(createSQL)
		_, _ = tx.Exec(indexSQL)
		return
	}
	_, _ = s.DB.Exec(createSQL)
	_, _ = s.DB.Exec(indexSQL)
}

func (s *Services) enqueueIntegration(tx *sql.Tx, kind, key string, payload any) error {
	s.ensureOutboxTableTx(tx)
	if strings.TrimSpace(key) == "" {
		return fmt.Errorf("IDEMPOTENCY_REQUIRED")
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	q := `INSERT INTO int_outbox(kind, idempotency_key, payload_json, status, attempts, next_retry_at)
		VALUES(?,?,?,'pending',0,NOW()) ON CONFLICT (idempotency_key) DO NOTHING`
	if tx != nil {
		_, err = tx.Exec(q, kind, key, string(raw))
		return err
	}
	_, err = s.DB.Exec(q, kind, key, string(raw))
	return err
}

func (s *Services) PostStockMove(m integration.StockMove) (int64, error) {
	if m.IdempotencyKey == "" {
		m.IdempotencyKey = m.DocNo
	}
	if err := s.enqueueIntegration(nil, "stock_move", m.IdempotencyKey, m); err != nil {
		return 0, err
	}
	if err := s.flushOutboxKey(m.IdempotencyKey); err != nil {
		return 0, err
	}
	return s.outboxRemoteID(m.IdempotencyKey), nil
}

func (s *Services) PostPiecework(m integration.PieceworkEntry) error {
	if m.IdempotencyKey == "" {
		return fmt.Errorf("IDEMPOTENCY_REQUIRED")
	}
	if err := s.enqueueIntegration(nil, "piecework", m.IdempotencyKey, m); err != nil {
		return err
	}
	return s.flushOutboxKey(m.IdempotencyKey)
}

func (s *Services) PostFarmerReceipt(m integration.FarmerReceipt) (int64, error) {
	if m.IdempotencyKey == "" {
		m.IdempotencyKey = fmt.Sprintf("weigh-%d", m.WeighTicketID)
	}
	if err := s.enqueueIntegration(nil, "farmer_receipt", m.IdempotencyKey, m); err != nil {
		return 0, err
	}
	if err := s.flushOutboxKey(m.IdempotencyKey); err != nil {
		return 0, err
	}
	return s.outboxRemoteID(m.IdempotencyKey), nil
}

func outboxBackoffSeconds(attempt int) int {
	switch attempt {
	case 1:
		return 2
	case 2:
		return 8
	case 3:
		return 30
	case 4:
		return 120
	default:
		return 600
	}
}

var outboxMu sync.Mutex

func (s *Services) flushOutboxKey(key string) error {
	s.drainOutbox()
	var status, last string
	err := s.DB.QueryRow(`SELECT status, COALESCE(last_error,'') FROM int_outbox WHERE idempotency_key=?`, key).Scan(&status, &last)
	if err != nil {
		return err
	}
	if status == "sent" {
		return nil
	}
	if last == "" {
		last = "SYNC_PENDING"
	}
	return fmt.Errorf("%s", last)
}

func (s *Services) outboxRemoteID(key string) int64 {
	var id int64
	_ = s.DB.QueryRow(`SELECT COALESCE(remote_id,0) FROM int_outbox WHERE idempotency_key=?`, key).Scan(&id)
	return id
}

func (s *Services) StartOutboxWorker(stop <-chan struct{}) {
	if s == nil || s.DB == nil {
		return
	}
	if s.Role == "erp" {
		return
	}
	s.ensureOutboxTable()
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		recon := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()
		defer recon.Stop()
		s.drainOutbox()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				s.drainOutbox()
			case <-recon.C:
				_, _ = s.reconcileOutbox()
			}
		}
	}()
}

func (s *Services) drainOutbox() {
	if s == nil || s.DB == nil {
		return
	}
	outboxMu.Lock()
	defer outboxMu.Unlock()
	s.ensureOutboxTable()
	_, _ = s.DB.Exec(`UPDATE int_outbox SET status='pending', updated_at=NOW()
		WHERE status='sending' AND updated_at < NOW() - INTERVAL '2 minutes'`)
	for i := 0; i < 10; i++ {
		rows, err := s.DB.Query(`UPDATE int_outbox SET status='sending', updated_at=NOW()
			WHERE id IN (
				SELECT id FROM int_outbox
				WHERE status='pending' AND next_retry_at <= NOW()
				ORDER BY id
				LIMIT 20
				FOR UPDATE SKIP LOCKED
			)
			RETURNING id, kind, idempotency_key, payload_json, attempts`)
		if err != nil || rows == nil {
			return
		}
		type item struct {
			id       int64
			kind     string
			key      string
			payload  string
			attempts int
		}
		var batch []item
		for rows.Next() {
			var it item
			if rows.Scan(&it.id, &it.kind, &it.key, &it.payload, &it.attempts) == nil {
				batch = append(batch, it)
			}
		}
		rows.Close()
		if len(batch) == 0 {
			return
		}
		for _, it := range batch {
			s.finishOutbox(it.id, it.kind, it.key, it.payload, it.attempts)
		}
	}
}

func (s *Services) finishOutbox(id int64, kind, key, payload string, attempts int) {
	remoteID, err := s.dispatchOutbox(kind, payload)
	if err == nil {
		_, _ = s.DB.Exec(`UPDATE int_outbox SET status='sent', remote_id=?, last_error='', updated_at=NOW() WHERE id=?`, remoteID, id)
		return
	}
	attempts++
	msg := err.Error()
	if len(msg) > 500 {
		msg = msg[:500]
	}
	if attempts >= 8 {
		_, _ = s.DB.Exec(`UPDATE int_outbox SET status='dead', attempts=?, last_error=?, updated_at=NOW() WHERE id=?`, attempts, msg, id)
		s.notifyOutboxDead(id, key, msg)
		return
	}
	sec := outboxBackoffSeconds(attempts)
	_, _ = s.DB.Exec(`UPDATE int_outbox SET status='pending', attempts=?, last_error=?, next_retry_at=NOW() + (? || ' seconds')::interval, updated_at=NOW() WHERE id=?`,
		attempts, msg, fmt.Sprintf("%d", sec), id)
}

func (s *Services) dispatchOutbox(kind, payload string) (int64, error) {
	switch kind {
	case "stock_move":
		var m integration.StockMove
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			return 0, err
		}
		if s.useRemoteLedger() {
			var out struct {
				TxnID int64 `json:"txn_id"`
			}
			if err := s.Remote.post("/integration/stock-moves", m, &out); err != nil {
				return 0, err
			}
			return out.TxnID, nil
		}
		return s.postStockMoveLocal(m)
	case "piecework":
		var m integration.PieceworkEntry
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			return 0, err
		}
		if s.useRemoteLedger() {
			return 0, s.Remote.post("/integration/piecework-entries", m, nil)
		}
		return 0, s.postPieceworkLocal(m)
	case "farmer_receipt":
		var m integration.FarmerReceipt
		if err := json.Unmarshal([]byte(payload), &m); err != nil {
			return 0, err
		}
		if s.useRemoteLedger() {
			var out struct {
				SettlementID int64 `json:"settlement_id"`
			}
			if err := s.Remote.post("/integration/farmer-receipts", m, &out); err != nil {
				return 0, err
			}
			return out.SettlementID, nil
		}
		return s.postFarmerReceiptLocal(m)
	default:
		return 0, fmt.Errorf("UNKNOWN_OUTBOX_KIND")
	}
}

func (s *Services) notifyOutboxDead(id int64, key, msg string) {
	alert.Default.Warn("outbox_dead", fmt.Sprintf("id=%d key=%s err=%s", id, key, msg))
	db := s.ledgerDB()
	payload, _ := json.Marshal(gin.H{"idempotency_key": key, "error": msg})
	for _, role := range []string{"finance", "warehouse"} {
		dedupe := fmt.Sprintf("integration.dead:%d:%s", id, role)
		_, _ = db.Exec(`INSERT INTO wf_task(event_key, biz_type, biz_id, doc_no, trace_code, from_role, to_role, payload_json, status, dedupe_key)
			VALUES('integration.dead','int_outbox',?,?,'','mes',?,?,'pending',?)
			ON CONFLICT (dedupe_key) DO NOTHING`, id, key, role, string(payload), dedupe)
	}
}

func (s *Services) reconcileOutbox() (gin.H, error) {
	s.ensureOutboxTable()
	s.ensureIntegrationTables()
	rows, err := s.DB.Query(`SELECT idempotency_key, kind FROM int_outbox
		WHERE status='sent' AND updated_at >= NOW() - INTERVAL '2 days'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type pair struct{ key, kind string }
	var sent []pair
	for rows.Next() {
		var p pair
		if rows.Scan(&p.key, &p.kind) == nil {
			sent = append(sent, p)
		}
	}
	missing := 0
	if s.useRemoteLedger() && len(sent) > 0 {
		keys := make([]string, 0, len(sent))
		for _, p := range sent {
			keys = append(keys, p.key)
		}
		var out struct {
			Items []struct {
				Key    string `json:"key"`
				Exists bool   `json:"exists"`
			} `json:"items"`
		}
		if err := s.Remote.post("/integration/inbox-exists", gin.H{"keys": keys}, &out); err != nil {
			return nil, err
		}
		have := map[string]bool{}
		for _, it := range out.Items {
			have[it.Key] = it.Exists
		}
		for _, p := range sent {
			if have[p.key] {
				continue
			}
			missing++
			_, _ = s.DB.Exec(`UPDATE int_outbox SET status='pending', last_error='mismatch', next_retry_at=NOW(), updated_at=NOW() WHERE idempotency_key=? AND status='sent'`, p.key)
		}
	} else if !s.useRemoteLedger() {
		for _, p := range sent {
			if s.inboxHas(p.kind, p.key) {
				continue
			}
			missing++
			_, _ = s.DB.Exec(`UPDATE int_outbox SET status='pending', last_error='mismatch', next_retry_at=NOW(), updated_at=NOW() WHERE idempotency_key=? AND status='sent'`, p.key)
		}
	}
	var pendingOld, dead int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM int_outbox WHERE status='pending' AND created_at <= NOW() - INTERVAL '10 minutes'`).Scan(&pendingOld)
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM int_outbox WHERE status='dead'`).Scan(&dead)
	return gin.H{"checked": len(sent), "missing": missing, "pending_old": pendingOld, "dead": dead}, nil
}

func (s *Services) inboxHas(kind, key string) bool {
	db := s.ledgerDB()
	var n int
	switch kind {
	case "stock_move":
		_ = db.QueryRow(`SELECT COUNT(1) FROM int_stock_move WHERE idempotency_key=?`, key).Scan(&n)
	case "piecework":
		_ = db.QueryRow(`SELECT COUNT(1) FROM int_piecework_entry WHERE idempotency_key=?`, key).Scan(&n)
	case "farmer_receipt":
		_ = db.QueryRow(`SELECT COUNT(1) FROM int_farmer_receipt WHERE idempotency_key=?`, key).Scan(&n)
	}
	return n > 0
}

func (s *Services) inboxExists(keys []string) []gin.H {
	s.ensureIntegrationTables()
	out := make([]gin.H, 0, len(keys))
	for _, key := range keys {
		kind := ""
		var remote int64
		switch {
		case s.inboxHas("stock_move", key):
			kind = "stock_move"
			_ = s.ledgerDB().QueryRow(`SELECT txn_id FROM int_stock_move WHERE idempotency_key=?`, key).Scan(&remote)
		case s.inboxHas("piecework", key):
			kind = "piecework"
			_ = s.ledgerDB().QueryRow(`SELECT id FROM int_piecework_entry WHERE idempotency_key=?`, key).Scan(&remote)
		case s.inboxHas("farmer_receipt", key):
			kind = "farmer_receipt"
			_ = s.ledgerDB().QueryRow(`SELECT settlement_id FROM int_farmer_receipt WHERE idempotency_key=?`, key).Scan(&remote)
		}
		out = append(out, gin.H{"key": key, "kind": kind, "exists": kind != "", "remote_id": remote})
	}
	return out
}

func (s *Services) allowOutboxAdmin(c *gin.Context) bool {
	cl := middleware.Claims(c)
	if cl == nil {
		api.FailJSON(c, "UNAUTHORIZED")
		return false
	}
	if claimsIsSysAdmin(cl.Roles, cl.Permissions) || claimsHasCode(cl.Permissions, "系统管理:集成同步:查看", "系统管理:集成同步:编辑", "*:*:*") {
		return true
	}
	if s.claimsHasAnyRole(c, "finance", "warehouse", "admin") {
		return true
	}
	api.FailJSON(c, "PERM_DENIED")
	return false
}

func (s *Services) handleOutboxAdmin(c *gin.Context, method, openapiPath string) bool {
	if !s.allowOutboxAdmin(c) {
		return true
	}
	switch {
	case openapiPath == "/api/v1/integration/outbox" && method == "GET":
		s.ensureOutboxTable()
		status := strings.TrimSpace(c.Query("status"))
		q := `SELECT id, kind, idempotency_key, status, attempts, COALESCE(last_error,''), remote_id, created_at::text, updated_at::text
			FROM int_outbox`
		args := []any{}
		switch status {
		case "":
		case "mismatch":
			q += ` WHERE last_error='mismatch'`
		default:
			q += ` WHERE status=?`
			args = append(args, status)
		}
		q += ` ORDER BY id DESC LIMIT 200`
		rows, err := s.DB.Query(q, args...)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id, remote int64
			var attempts int
			var kind, key, st, last, created, updated string
			if rows.Scan(&id, &kind, &key, &st, &attempts, &last, &remote, &created, &updated) != nil {
				continue
			}
			list = append(list, gin.H{
				"id": id, "kind": kind, "idempotency_key": key, "status": st,
				"attempts": attempts, "last_error": last, "remote_id": remote,
				"created_at": created, "updated_at": updated,
			})
		}
		counts := gin.H{}
		crows, cerr := s.DB.Query(`SELECT status, COUNT(1) FROM int_outbox GROUP BY status`)
		if cerr == nil {
			defer crows.Close()
			for crows.Next() {
				var st string
				var n int
				if crows.Scan(&st, &n) == nil {
					counts[st] = n
				}
			}
		}
		var mismatch int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM int_outbox WHERE last_error='mismatch' AND status='pending'`).Scan(&mismatch)
		counts["mismatch"] = mismatch
		api.OK(c, gin.H{"list": list, "counts": counts})
		return true
	case openapiPath == "/api/v1/integration/outbox/{id}/replay" && method == "POST":
		id := paramID(c)
		res, err := s.DB.Exec(`UPDATE int_outbox SET status='pending', attempts=0, last_error='', next_retry_at=NOW(), updated_at=NOW()
			WHERE id=? AND status IN ('dead','mismatch','pending')`, id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			api.FailJSON(c, "NOT_REPLAYABLE")
			return true
		}
		s.drainOutbox()
		var st, last string
		var attempts int
		var remote int64
		_ = s.DB.QueryRow(`SELECT status, attempts, COALESCE(last_error,''), COALESCE(remote_id,0) FROM int_outbox WHERE id=?`, id).
			Scan(&st, &attempts, &last, &remote)
		api.OK(c, gin.H{"id": id, "status": st, "attempts": attempts, "last_error": last, "remote_id": remote})
		return true
	case openapiPath == "/api/v1/integration/reconcile" && method == "POST":
		out, err := s.reconcileOutbox()
		if err != nil {
			api.FailJSON(c, err.Error())
			return true
		}
		s.drainOutbox()
		api.OK(c, out)
		return true
	default:
		return false
	}
}
