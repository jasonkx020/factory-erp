package biz

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/integration"
	"erp/internal/middleware"
)

// destroyBoxCode marks an unused box as destroyed (loss/scrap), removes it from WIP, and adjusts stock.
func (s *Services) destroyBoxCode(c *gin.Context) bool {
	id := paramID(c)
	if id <= 0 {
		api.FailJSON(c, "ID_REQUIRED")
		return true
	}
	body := bindBody(c)
	reason := strings.TrimSpace(strOr(body["reason"]))
	if reason == "" {
		api.FailJSON(c, "REASON_REQUIRED")
		return true
	}

	var code, status, trace string
	var productID, whID int64
	var weight, qty float64
	err := s.DB.QueryRow(`SELECT code, COALESCE(status,''), COALESCE(trace_code,''), COALESCE(product_id,0),
		COALESCE(warehouse_id,1), COALESCE(weight,0), COALESCE(qty,0)
		FROM inv_board_code WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
		Scan(&code, &status, &trace, &productID, &whID, &weight, &qty)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "destroyed":
		api.FailJSON(c, "ALREADY_DESTROYED")
		return true
	case "finished", "void", "closed":
		api.FailJSON(c, "BOX_STATUS_INVALID")
		return true
	}

	var uid int64
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
	}
	before := gin.H{"id": id, "code": code, "status": status, "weight": weight, "trace_code": trace}

	outW := weight
	if outW <= 0 {
		outW = qty
	}
	tx, err := s.DB.Begin()
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer func() { _ = tx.Rollback() }()
	if _, err = tx.Exec(`UPDATE inv_board_code SET status='destroyed', destroyed_at=NOW(), destroyed_by=?,
		destroy_reason=?, current_process_id=NULL, current_step_id=NULL, updated_at=NOW() WHERE id=?`,
		uid, reason, id); err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	key := ""
	if outW > 0 && productID > 0 {
		move := s.boxDestroyMove(id, code, whID, productID, outW, reason)
		key = move.IdempotencyKey
		if err := s.enqueueIntegration(tx, "stock_move", key, move); err != nil {
			api.FailJSON(c, "STOCK_ADJUST_ERROR:"+err.Error())
			return true
		}
	}
	if err := tx.Commit(); err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	if key != "" {
		if err := s.flushOutboxKey(key); err != nil {
			api.FailJSON(c, "STOCK_ADJUST_ERROR:"+err.Error())
			return true
		}
	}

	after := gin.H{
		"id": id, "code": code, "status": "destroyed", "weight": weight,
		"trace_code": trace, "destroy_reason": reason, "destroyed_by": uid,
	}
	s.writeAuditCtx(c, "board_code", id, "destroy", reason, before, after)
	api.OK(c, after)
	return true
}

func (s *Services) boxDestroyMove(boxID int64, boxCode string, warehouseID, productID int64, qty float64, reason string) integration.StockMove {
	if warehouseID <= 0 {
		warehouseID = 1
	}
	return integration.StockMove{
		IdempotencyKey: fmt.Sprintf("box-destroy:%d", boxID),
		DocNo:          fmt.Sprintf("BXDEST-%d", boxID),
		DocType:        "box_destroy",
		BizDate:        time.Now().Format("2006-01-02"),
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            qty,
		Direction:      "out",
		BatchNo:        time.Now().Format("2006-01-02"),
		BoardCodeID:      boxID,
		Remark:         fmt.Sprintf("destroy %s: %s", boxCode, reason),
	}
}

func (s *Services) writeBoxDestroyTxn(boxID int64, boxCode string, warehouseID, productID int64, qty float64, reason string) error {
	if qty <= 0 || productID <= 0 {
		return nil
	}
	_, err := s.PostStockMove(s.boxDestroyMove(boxID, boxCode, warehouseID, productID, qty, reason))
	return err
}
