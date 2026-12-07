package biz

import (
	"fmt"
	"testing"
	"time"

	"erp/internal/integration"
)

func TestStockMoveIdempotent(t *testing.T) {
	db := openSmokeDB(t)
	s := &Services{DB: db, Driver: "postgres"}
	key := fmt.Sprintf("test-stock-%d", time.Now().UnixNano())
	m := integration.StockMove{
		IdempotencyKey: key,
		DocNo:          "T-" + key,
		DocType:        "adjust",
		WarehouseID:    1,
		ProductID:      1,
		Qty:            0.01,
		Direction:      "in",
		Remark:         "idempotency test",
	}
	id1, err := s.postStockMoveLocal(m)
	if err != nil {
		t.Fatal(err)
	}
	id2, err := s.postStockMoveLocal(m)
	if err != nil {
		t.Fatal(err)
	}
	if id1 == 0 || id1 != id2 {
		t.Fatalf("txn id %d %d", id1, id2)
	}
	var n int
	_ = db.QueryRow(`SELECT COUNT(1) FROM inv_stock_txn WHERE doc_no=?`, m.DocNo).Scan(&n)
	if n != 1 {
		t.Fatalf("stock txns=%d", n)
	}
}

func TestOutboxDeadLetter(t *testing.T) {
	db := openSmokeDB(t)
	s := &Services{DB: db, Driver: "postgres", Role: "combined"}
	key := fmt.Sprintf("test-dead-%d", time.Now().UnixNano())
	if err := s.enqueueIntegration(nil, "unknown", key, map[string]string{"k": key}); err != nil {
		t.Fatal(err)
	}
	if err := s.enqueueIntegration(nil, "unknown", key, map[string]string{"k": key}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(1) FROM int_outbox WHERE idempotency_key=?`, key).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("outbox rows=%d", n)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM int_outbox WHERE idempotency_key=?`, key).Scan(&id); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 8; i++ {
		var attempts int
		var payload string
		if err := db.QueryRow(`SELECT attempts, payload_json FROM int_outbox WHERE id=?`, id).Scan(&attempts, &payload); err != nil {
			t.Fatal(err)
		}
		s.finishOutbox(id, "unknown", key, payload, attempts)
	}
	var status string
	if err := db.QueryRow(`SELECT status FROM int_outbox WHERE id=?`, id).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "dead" {
		t.Fatalf("status=%s", status)
	}
	res, err := db.Exec(`UPDATE int_outbox SET status='pending', attempts=0, next_retry_at=NOW() WHERE id=? AND status='dead'`, id)
	if err != nil {
		t.Fatal(err)
	}
	affected, _ := res.RowsAffected()
	if affected != 1 {
		t.Fatalf("replay rows=%d", affected)
	}
}
