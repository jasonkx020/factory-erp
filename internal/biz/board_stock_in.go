package biz

import (
	"fmt"
	"strings"
	"time"

	"erp/internal/integration"
)

// stockInNewBoardFrom creates a child board code marked with the completed process/step,
// posts produce_in, and links inv_balance to the new box when possible.
func (s *Services) stockInNewBoardFrom(old *boardState, warehouseID, processID, stepID int64, qty float64) (newCode string, newID int64, err error) {
	if old == nil || qty <= kgEps {
		return "", 0, fmt.Errorf("INVALID_QTY")
	}
	if warehouseID <= 0 {
		warehouseID = old.WarehouseID
	}
	if warehouseID <= 0 {
		warehouseID = 1
	}
	productID := old.ProductID
	if productID <= 0 {
		return "", 0, fmt.Errorf("PRODUCT_REQUIRED")
	}
	var farmerID int64
	var trace, origin, receiveDate, sourceType string
	_ = s.DB.QueryRow(`SELECT COALESCE(farmer_id,0), COALESCE(trace_code,''), COALESCE(origin,''), COALESCE(receive_date,''), COALESCE(source_type,'')
		FROM inv_board_code WHERE id=?`, old.ID).Scan(&farmerID, &trace, &origin, &receiveDate, &sourceType)
	if trace == "" {
		trace = old.Trace
	}
	if strings.TrimSpace(trace) == "" {
		return "", 0, fmt.Errorf("TRACE_CODE_REQUIRED")
	}
	newCode = fmt.Sprintf("BX%d", time.Now().UnixNano()%1e12)
	tx, err := s.DB.Begin()
	if err != nil {
		return "", 0, err
	}
	defer func() { _ = tx.Rollback() }()
	res, err := tx.Exec(`INSERT INTO inv_board_code(code, product_id, warehouse_id, batch_no, qty, weight, parent_board_id,
		current_process_id, current_step_id, task_id, work_order_id, farmer_id, trace_code, origin, receive_date, source_type, status)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,'open')`,
		newCode, productID, warehouseID, time.Now().Format("20060102"), qty, qty, old.ID,
		processID, stepID, nullIf0(old.TaskID), nullIf0(old.WoID),
		nullIf0(farmerID), trace, origin, receiveDate, sourceType)
	if err != nil {
		return "", 0, err
	}
	newID, _ = res.LastInsertId()
	if newID <= 0 {
		_ = tx.QueryRow(`SELECT id FROM inv_board_code WHERE code=?`, newCode).Scan(&newID)
	}
	key := fmt.Sprintf("produce-in:%d", newID)
	if err := s.enqueueIntegration(tx, "stock_move", key, integration.StockMove{
		IdempotencyKey: key,
		DocNo:          fmt.Sprintf("PIN-%d", newID),
		DocType:        "produce_in",
		BizDate:        time.Now().Format("2006-01-02"),
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            qty,
		Direction:      "in",
		BoardCodeID:      newID,
		Remark:         "auto:" + newCode,
	}); err != nil {
		return newCode, newID, err
	}
	if err := tx.Commit(); err != nil {
		return newCode, newID, err
	}
	if err := s.flushOutboxKey(key); err != nil {
		return newCode, newID, err
	}
	return newCode, newID, nil
}

func (s *Services) autoStockProduceInBox(boxCode string, boxID, warehouseID, productID int64, qty float64) error {
	if warehouseID <= 0 {
		warehouseID = 1
	}
	if productID <= 0 {
		productID = 1
	}
	docNo := fmt.Sprintf("PIN-%d", boxID)
	_, err := s.PostStockMove(integration.StockMove{
		IdempotencyKey: fmt.Sprintf("produce-in:%d", boxID),
		DocNo:          docNo,
		DocType:        "produce_in",
		BizDate:        time.Now().Format("2006-01-02"),
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            qty,
		Direction:      "in",
		BoardCodeID:      boxID,
		Remark:         "auto:" + boxCode,
	})
	return err
}
