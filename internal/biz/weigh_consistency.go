package biz

import (
	"database/sql"
	"fmt"
	"strings"

	"erp/internal/integration"
)

// calcGateNetWeight 入厂净重：默认 毛重-扣损-拒收；请求 net_weight>0 时允许人工覆盖。
func calcGateNetWeight(gross, deductRate, deductWeight, reject, overrideNet float64, hasRate, hasDeduct, hasOverride bool) (rate, deduct, net float64) {
	rate = deductRate
	deduct = deductWeight
	if hasRate && rate > 0 {
		if rate > 1 {
			rate = rate / 100
		}
		deduct = gross * rate
	} else if hasDeduct && deduct > 0 && gross > 0 {
		rate = deduct / gross
	}
	net = gross - deduct - reject
	if hasOverride && overrideNet > 0 {
		net = overrideNet
	}
	if net < 0 {
		net = 0
	}
	return rate, deduct, net
}

func EnsureWeighConsistencySchema(db *sql.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS idempotency_key TEXT`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_pur_weigh_ticket_idempotency
			ON pur_weigh_ticket (idempotency_key)
			WHERE idempotency_key IS NOT NULL AND idempotency_key <> ''`,
		`ALTER TABLE pur_trace_batch_code ADD COLUMN IF NOT EXISTS supplier_id BIGINT`,
		`ALTER TABLE pur_inbound_arrival ADD COLUMN IF NOT EXISTS supplier_id BIGINT`,
		`ALTER TABLE pur_inbound_arrival ALTER COLUMN farmer_id DROP NOT NULL`,
		`CREATE UNIQUE INDEX IF NOT EXISTS uq_pur_farmer_settlement_weigh_open
			ON pur_farmer_settlement (weigh_ticket_id)
			WHERE weigh_ticket_id IS NOT NULL AND COALESCE(status,'') <> 'void'`,
	}
	for _, stmt := range stmts {
		_, _ = db.Exec(stmt)
	}
}

func (s *Services) findOpenWeighByIdempotency(key string) int64 {
	key = strings.TrimSpace(key)
	if key == "" {
		return 0
	}
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM pur_weigh_ticket
		WHERE idempotency_key=? AND COALESCE(status,'')<>'void' AND COALESCE(is_deleted,0)=0
		ORDER BY id DESC LIMIT 1`, key).Scan(&id)
	return id
}

func (s *Services) findOpenWeighDuplicate(bizDate string, supplierID int64, batchNo, kind string) int64 {
	batchNo = strings.ToUpper(strings.TrimSpace(batchNo))
	kind = strings.ToLower(strings.TrimSpace(kind))
	if bizDate == "" || supplierID <= 0 || batchNo == "" || kind == "" {
		return 0
	}
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM pur_weigh_ticket
		WHERE COALESCE(is_deleted,0)=0 AND COALESCE(status,'')<>'void'
		  AND biz_date=? AND COALESCE(supplier_id,0)=? AND UPPER(COALESCE(batch_no,''))=?
		  AND LOWER(COALESCE(receive_kind,''))=?
		ORDER BY id DESC LIMIT 1`, bizDate, supplierID, batchNo, kind).Scan(&id)
	return id
}

func (s *Services) abortWeighCreate(id int64) {
	if id <= 0 {
		return
	}
	s.releaseTraceBatchCode(id)
	_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET status='void', updated_at=NOW() WHERE id=?`, id)
}

func (s *Services) voidWeighTicketCascade(id int64) error {
	var status string
	var paid int
	_ = s.DB.QueryRow(`SELECT COALESCE(status,'') FROM pur_weigh_ticket WHERE id=?`, id).Scan(&status)
	if status == "" {
		return fmt.Errorf("NOT_FOUND")
	}
	if status == "void" {
		return nil
	}
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pur_farmer_settlement
		WHERE weigh_ticket_id=? AND COALESCE(status,'') IN ('settle_paid','paid')`, id).Scan(&paid)
	if paid > 0 {
		return fmt.Errorf("SETTLEMENT_PAID")
	}
	if status == "stocked" {
		if err := s.reverseWeighStockIn(id); err != nil {
			return err
		}
	}
	_, _ = s.DB.Exec(`UPDATE pur_farmer_settlement SET status='void', updated_at=NOW()
		WHERE weigh_ticket_id=? AND COALESCE(status,'') NOT IN ('void','settle_paid','paid')`, id)
	s.releaseTraceBatchCode(id)
	_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET status='void', updated_at=NOW() WHERE id=?`, id)
	return err
}

func (s *Services) reverseWeighStockIn(weighID int64) error {
	var issued int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM inv_board_code b
		WHERE COALESCE(b.trace_code,'') = (SELECT COALESCE(trace_code, batch_no, '') FROM pur_weigh_ticket WHERE id=?)
		  AND (COALESCE(b.status,'') NOT IN ('open','') OR COALESCE(b.current_process_id,0) > 0)`, weighID).Scan(&issued)
	if issued > 0 {
		return fmt.Errorf("VOID_IN_PRODUCTION")
	}
	var warehouseID, productID int64
	var qty float64
	var bizDate, sourceType, trace string
	err := s.DB.QueryRow(`SELECT COALESCE(warehouse_id,0), COALESCE(product_id,0), COALESCE(net_weight,0),
		COALESCE(biz_date,''), COALESCE(source_type,'self'), COALESCE(trace_code, batch_no, '')
		FROM pur_weigh_ticket WHERE id=?`, weighID).
		Scan(&warehouseID, &productID, &qty, &bizDate, &sourceType, &trace)
	if err != nil {
		return err
	}
	if warehouseID <= 0 || productID <= 0 || qty <= 0 {
		return nil
	}
	docType := "purchase_in_void"
	if sourceType == "outsource" {
		docType = "outsource_in_void"
	}
	key := fmt.Sprintf("weigh-in-void:%d", weighID)
	_, err = s.PostStockMove(integration.StockMove{
		IdempotencyKey: key,
		DocNo:          fmt.Sprintf("WVOID-%d", weighID),
		DocType:        docType,
		BizDate:        bizDate,
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            qty,
		Direction:      "out",
		BatchNo:        bizDate,
		Remark:         fmt.Sprintf("void weigh ticket #%d trace=%s", weighID, trace),
	})
	if err != nil {
		return err
	}
	_, _ = s.DB.Exec(`UPDATE inv_board_code SET status='void' WHERE COALESCE(trace_code,'')=? AND COALESCE(status,'open')='open'`, trace)
	return nil
}
