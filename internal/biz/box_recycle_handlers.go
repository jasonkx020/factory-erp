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

// recycleBoxCode clears a physical board so its code can be reused (keeps code, resets content).
// Unlike destroy, the QR/code stays valid and status returns to open.
func (s *Services) recycleBoxCode(c *gin.Context) bool {
	if !s.requireAnyRole(c, "warehouse", "foreman", "admin", "sys_admin") {
		return true
	}
	id := paramID(c)
	if id <= 0 {
		api.FailJSON(c, "ID_REQUIRED")
		return true
	}
	body := bindBody(c)
	reason := strings.TrimSpace(strOrDef(body["reason"], "仓管回收板码"))
	confirmClear := boolOr(body["confirm_clear"], false)

	var code, status, trace string
	var productID, whID, processID int64
	var weight, qty float64
	err := s.DB.QueryRow(`SELECT code, COALESCE(status,''), COALESCE(trace_code,''), COALESCE(product_id,0),
		COALESCE(warehouse_id,1), COALESCE(weight,0), COALESCE(qty,0), COALESCE(current_process_id,0)
		FROM inv_board_code WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
		Scan(&code, &status, &trace, &productID, &whID, &weight, &qty, &processID)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	st := strings.ToLower(strings.TrimSpace(status))
	switch st {
	case "destroyed", "void":
		api.FailJSON(c, "BOX_STATUS_INVALID")
		return true
	}

	var openIssues int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_process_issue
		WHERE board_id=? AND status='open' AND (issue_kg - returned_kg - completed_kg) > 0.0005`, id).Scan(&openIssues)
	if openIssues > 0 {
		api.FailJSON(c, "OPEN_ISSUES_REMAIN")
		return true
	}
	var pendIn int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pd_process_stock_in
		WHERE board_id=? AND status='pending_warehouse'`, id).Scan(&pendIn)
	if pendIn > 0 {
		api.FailJSON(c, "STOCK_IN_PENDING")
		return true
	}

	remain := weight
	if remain <= kgEps {
		remain = qty
	}
	remain = roundKg(remain)
	if remain > kgEps && !confirmClear {
		api.HandleBusiness(c, &api.BusinessError{
			Msg: "BOARD_NOT_EMPTY",
			Data: gin.H{
				"id": id, "code": code, "weight": remain, "trace_code": trace,
				"hint": "板上仍有重量，确认清空后可回收（将记仓库出库并清零）",
			},
		}, nil)
		return true
	}

	var uid int64
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
	}
	before := gin.H{
		"id": id, "code": code, "status": status, "weight": weight, "qty": qty,
		"trace_code": trace, "product_id": productID, "process_id": processID,
	}
	after := gin.H{
		"id": id, "code": code, "status": "open", "weight": 0.0, "qty": 0.0,
		"trace_code": "", "cleared_kg": remain, "recycle_reason": reason, "recycled_by": uid,
	}

	tx, err := s.DB.Begin()
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE inv_board_code SET
		weight=0, qty=0, status='open',
		trace_code='', current_process_id=NULL, current_step_id=NULL,
		task_id=NULL, work_order_id=NULL, parent_board_id=NULL,
		updated_at=NOW()
		WHERE id=?`, id); err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	logID, err := s.insertStationFlowLogTx(tx, stationFlowEvent{
		EventType: "board_recycle", BoardID: id, BoardCode: code, TraceCode: trace,
		ProcessID: processID, ActorUserID: uid, Kg: remain,
		RefType: "inv_board_code", RefID: id,
		Payload: gin.H{"reason": reason, "confirm_clear": confirmClear},
		After:   after,
	})
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	key := ""
	if remain > kgEps && productID > 0 {
		move := s.boxRecycleMove(id, logID, code, whID, productID, remain, reason)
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
	s.writeAuditCtx(c, "board_code", id, "recycle", reason, before, after)
	if key != "" {
		if err := s.flushOutboxKey(key); err != nil {
			api.FailJSON(c, "STOCK_ADJUST_ERROR:"+err.Error())
			return true
		}
	}
	api.OK(c, after)
	return true
}

func (s *Services) boxRecycleMove(boxID, logID int64, boxCode string, warehouseID, productID int64, qty float64, reason string) integration.StockMove {
	if warehouseID <= 0 {
		warehouseID = 1
	}
	keyID := logID
	if keyID <= 0 {
		keyID = boxID
	}
	return integration.StockMove{
		IdempotencyKey: fmt.Sprintf("box-recycle:%d", keyID),
		DocNo:          fmt.Sprintf("BXRCY-%d", keyID),
		DocType:        "box_recycle_clear",
		BizDate:        time.Now().Format("2006-01-02"),
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            qty,
		Direction:      "out",
		BatchNo:        boxCode,
		BoardCodeID:      boxID,
		ClearBox:       true,
		Remark:         fmt.Sprintf("recycle clear %s: %s", boxCode, reason),
	}
}

func (s *Services) writeBoxRecycleClearTxn(boxID, logID int64, boxCode string, warehouseID, productID int64, qty float64, reason string) error {
	if qty <= kgEps || productID <= 0 {
		return nil
	}
	_, err := s.PostStockMove(s.boxRecycleMove(boxID, logID, boxCode, warehouseID, productID, qty, reason))
	return err
}
