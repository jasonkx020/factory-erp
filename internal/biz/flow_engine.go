package biz

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/integration"
	"erp/internal/middleware"
)

type routingStep struct {
	ID                      int64
	RoutingID               int64
	SeqNo                   int
	ProcessID               int64
	StepCode                string
	StepName                string
	IsPiecework             bool
	IsInboundCheckpoint     bool
	CheckpointBindWarehouse bool
	AutoNext                bool
	AutoStockIn             bool
	AutoStockOut            bool
	WarehouseID             int64
	IsQCRequired            bool
	ToolNames               string
	InputProductID          int64
	AuxProductID            int64
	OutputProductID         int64
	ByproductType           string
	SkuChange               bool
	AllowReturn             bool
	AllowScrap              bool
	DefaultExit             string
}

// legacyReportWorkSideEffects: 旧 report-works / AfterReportWork 旁路记账开关。
// false（默认）时不写计件汇总、不自动出入库、不累加任务完成量——经营量只走板码领料/确认结束/日结。
const legacyReportWorkSideEffects = false

// AfterReportWork drives automation after a report-work is created.
// When legacyReportWorkSideEffects is false, returns a no-op payload (FEATURE_REMOVED).
func (s *Services) AfterReportWork(c *gin.Context, reportID, processID, workerID int64, qty float64, boxCode string, taskID, workOrderID, stepID int64, extra ...float64) map[string]interface{} {
	traceID := middleware.TraceID(c)
	if !legacyReportWorkSideEffects {
		return gin.H{
			"report_id":           reportID,
			"feature":             "REMOVED",
			"legacy_side_effects": false,
			"hint":                "use_board_issues_confirm_done_and_day_settle",
			"piecework":           false,
			"next":                gin.H{},
			"trace_id":            traceID,
			"process_id":          processID,
			"worker_id":           workerID,
			"qty":                 qty,
			"board_code":          boxCode,
		}
	}

	out := gin.H{"report_id": reportID}
	inputWeight, loss, utilization := 0.0, 0.0, 0.0
	if len(extra) > 0 {
		inputWeight = extra[0]
	}
	if len(extra) > 1 {
		loss = extra[1]
	}
	if len(extra) > 2 {
		utilization = extra[2]
	}
	if inputWeight <= 0 {
		inputWeight = qty
	}
	if utilization <= 0 && inputWeight > 0 {
		utilization = qty / inputWeight
	}

	step := s.loadStep(stepID)
	if step == nil && workOrderID > 0 {
		var sid int64
		_ = s.DB.QueryRow(`SELECT COALESCE(routing_step_id,0) FROM pd_work_order WHERE id=?`, workOrderID).Scan(&sid)
		step = s.loadStep(sid)
	}

	// piecework summary: only piecework steps (worker × process × day)
	doPiece := processID > 0 && workerID > 0 && (step == nil || step.IsPiecework)
	if step == nil && processID > 0 && workerID > 0 {
		// fallback: process-level is_piecework when step missing
		var pPiece int
		_ = s.DB.QueryRow(`SELECT COALESCE(is_piecework,0) FROM pd_process WHERE id=?`, processID).Scan(&pPiece)
		doPiece = pPiece == 1
	}
	if doPiece {
		s.upsertPieceworkSummary(workerID, processID, reportID, qty, inputWeight, qty, loss, utilization)
		var rate float64
		_ = s.DB.QueryRow(`SELECT rate FROM pay_process_wage_rate WHERE process_id=? AND status='active' ORDER BY id DESC LIMIT 1`, processID).Scan(&rate)
		out["wage_amount"] = qty * rate
		out["rate"] = rate
		out["input_weight"] = inputWeight
		out["output_weight"] = qty
		out["loss"] = loss
		out["utilization"] = utilization
		out["piecework"] = true
	} else {
		out["piecework"] = false
		out["input_weight"] = inputWeight
		out["output_weight"] = qty
		out["loss"] = loss
		out["utilization"] = utilization
	}

	// accumulate task completed qty
	if taskID > 0 {
		_, _ = s.DB.Exec(`UPDATE pd_production_task_item SET completed_qty = completed_qty + ? WHERE task_id=?`, qty, taskID)
	}

	nextInfo := gin.H{}
	status := "ok"
	errMsg := ""
	var toStepID int64

	if step != nil {
		payload := map[string]interface{}{
			"board_code": boxCode, "qty": qty, "process_id": processID,
			"input_weight": inputWeight, "output_weight": qty, "loss": loss, "utilization": utilization,
			"checkpoint_bind_warehouse": step.CheckpointBindWarehouse,
		}
		doOut := func() {
			if !step.AutoStockOut {
				return
			}
			consumeQty := inputWeight
			if consumeQty <= 0 {
				consumeQty = qty
			}
			if err := s.autoStock(boxCode, step.WarehouseID, processID, consumeQty, "consume"); err != nil {
				status = "failed"
				errMsg = "stock_out:" + err.Error()
			}
		}
		doIn := func() {
			if !step.AutoStockIn {
				return
			}
			wh := step.WarehouseID
			if wh == 0 {
				wh = 2
			}
			newCode, err := s.autoStockInNewBox(boxCode, wh, processID, qty, taskID, workOrderID, step.ID)
			if err != nil {
				status = "failed"
				errMsg = "stock_in:" + err.Error()
			} else {
				payload["new_box_code"] = newCode
				nextInfo["new_box_code"] = newCode
				boxCode = newCode
			}
		}
		// 卡点绑仓：先入库再出库；普通加工步：先出（投料）后入（产出）
		if step.IsInboundCheckpoint && step.CheckpointBindWarehouse {
			doIn()
			doOut()
			nextInfo["stock_order"] = "in_then_out"
		} else {
			doOut()
			doIn()
			nextInfo["stock_order"] = "out_then_in"
		}
		if step.IsInboundCheckpoint {
			woID, dID := s.spawnCheckpointWO(taskID, step)
			nextInfo["checkpoint_work_order_id"] = woID
			nextInfo["checkpoint_dispatch_id"] = dID
		}
		if step.AutoNext {
			next := s.nextStep(step)
			if next != nil {
				toStepID = next.ID
				var woID, dID int64
				if next.IsInboundCheckpoint {
					woID, dID = s.spawnNextWO(taskID, next, qty)
					nextInfo["next_work_order_id"] = woID
					nextInfo["next_dispatch_id"] = dID
				}
				nextInfo["next_step"] = next.StepName
				nextInfo["next_step_id"] = next.ID
				_, _ = s.DB.Exec(`UPDATE inv_board_code SET current_process_id=?, current_step_id=?, work_order_id=COALESCE(NULLIF(?,0),work_order_id), updated_at=NOW() WHERE code=?`,
					next.ProcessID, next.ID, woID, boxCode)
			} else {
				nextInfo["finished"] = true
				_, _ = s.DB.Exec(`UPDATE inv_board_code SET status='finished', updated_at=NOW() WHERE code=?`, boxCode)
			}
		} else {
			nextInfo["finished"] = true
			_, _ = s.DB.Exec(`UPDATE inv_board_code SET status='finished', updated_at=NOW() WHERE code=?`, boxCode)
		}
		b, _ := json.Marshal(payload)
		evID := s.writeFlowEvent("report_work", reportID, step.ID, toStepID, "after_report", traceID, status, errMsg, string(b))
		nextInfo["flow_event_id"] = evID
	}

	out["next"] = nextInfo
	out["trace_id"] = traceID
	return out
}

func (s *Services) loadStep(id int64) *routingStep {
	if id <= 0 {
		return nil
	}
	var st routingStep
	var piece, cp, bind, an, asi, aso, qc, sku, ret, scrap int
	err := s.DB.QueryRow(`SELECT id, routing_id, seq_no, process_id, COALESCE(step_code,''), COALESCE(step_name,''),
		COALESCE(is_piecework,0), COALESCE(is_inbound_checkpoint,0), COALESCE(checkpoint_bind_warehouse,0), COALESCE(auto_next,1),
		COALESCE(auto_stock_in,0), COALESCE(auto_stock_out,0), COALESCE(warehouse_id,0),
		COALESCE(is_qc_required,0), COALESCE(tool_names,''), COALESCE(input_product_id,0), COALESCE(aux_product_id,0),
		COALESCE(output_product_id,0), COALESCE(byproduct_type,''), COALESCE(sku_change,0), COALESCE(allow_return,1),
		COALESCE(allow_scrap,1), COALESCE(default_exit,'next')
		FROM pd_routing_step WHERE id=?`, id).
		Scan(&st.ID, &st.RoutingID, &st.SeqNo, &st.ProcessID, &st.StepCode, &st.StepName, &piece, &cp, &bind, &an, &asi, &aso, &st.WarehouseID,
			&qc, &st.ToolNames, &st.InputProductID, &st.AuxProductID, &st.OutputProductID, &st.ByproductType, &sku, &ret, &scrap, &st.DefaultExit)
	if err != nil {
		return s.loadStepLegacy(id)
	}
	st.IsPiecework = piece == 1
	st.IsInboundCheckpoint = cp == 1
	st.CheckpointBindWarehouse = bind == 1
	st.AutoNext = an == 1
	st.AutoStockIn = asi == 1
	st.AutoStockOut = aso == 1
	st.IsQCRequired = qc == 1
	st.SkuChange = sku == 1
	st.AllowReturn = ret != 0
	st.AllowScrap = scrap != 0
	if st.OutputProductID <= 0 {
		st.OutputProductID = st.InputProductID
	}
	if st.DefaultExit == "" {
		if st.AutoStockIn {
			st.DefaultExit = "warehouse"
		} else {
			st.DefaultExit = "next"
		}
	}
	return &st
}

func (s *Services) loadStepLegacy(id int64) *routingStep {
	if id <= 0 {
		return nil
	}
	var st routingStep
	var piece, cp, bind, an, asi, aso int
	err := s.DB.QueryRow(`SELECT id, routing_id, seq_no, process_id, COALESCE(step_code,''), COALESCE(step_name,''),
		COALESCE(is_piecework,0), COALESCE(is_inbound_checkpoint,0), COALESCE(checkpoint_bind_warehouse,0), COALESCE(auto_next,1),
		COALESCE(auto_stock_in,0), COALESCE(auto_stock_out,0), COALESCE(warehouse_id,0)
		FROM pd_routing_step WHERE id=?`, id).
		Scan(&st.ID, &st.RoutingID, &st.SeqNo, &st.ProcessID, &st.StepCode, &st.StepName, &piece, &cp, &bind, &an, &asi, &aso, &st.WarehouseID)
	if err != nil {
		return nil
	}
	st.IsPiecework = piece == 1
	st.IsInboundCheckpoint = cp == 1
	st.CheckpointBindWarehouse = bind == 1
	st.AutoNext = an == 1
	st.AutoStockIn = asi == 1
	st.AutoStockOut = aso == 1
	st.AllowReturn, st.AllowScrap = true, true
	st.DefaultExit = "next"
	return &st
}

func (s *Services) nextStep(cur *routingStep) *routingStep {
	var id int64
	err := s.DB.QueryRow(`SELECT id FROM pd_routing_step WHERE routing_id=? AND seq_no>? ORDER BY seq_no LIMIT 1`, cur.RoutingID, cur.SeqNo).Scan(&id)
	if err != nil {
		return nil
	}
	return s.loadStep(id)
}

func (s *Services) spawnNextWO(taskID int64, step *routingStep, qty float64) (int64, int64) {
	if taskID == 0 {
		// create lightweight task if missing
		docNo := fmt.Sprintf("PT%d", time.Now().UnixNano()%1e12)
		res, err := s.DB.Exec(`INSERT INTO pd_production_task(doc_no, status, routing_id, workshop_dept_id) VALUES(?,'in_progress',?,?)`, docNo, step.RoutingID, nullIf0(s.defaultWorkshopDeptID()))
		if err == nil {
			taskID, _ = res.LastInsertId()
			_, _ = s.DB.Exec(`INSERT INTO pd_production_task_item(task_id, product_id, plan_qty) VALUES(?,3,?)`, taskID, qty)
		}
	}
	woNo := fmt.Sprintf("WO%d", time.Now().UnixNano()%1e12)
	res, err := s.DB.Exec(`INSERT INTO pd_work_order(doc_no, task_id, process_id, routing_step_id, status, plan_qty) VALUES(?,?,?,?,'pending',?)`,
		woNo, taskID, step.ProcessID, step.ID, qty)
	if err != nil {
		return taskID, 0
	}
	woID, _ := res.LastInsertId()
	dpNo := fmt.Sprintf("DP%d", time.Now().UnixNano()%1e12)
	dres, _ := s.DB.Exec(`INSERT INTO pd_dispatch(doc_no, work_order_id, plan_qty, status, dispatched_at) VALUES(?,?,?,'dispatched',NOW())`,
		dpNo, woID, qty)
	dID, _ := dres.LastInsertId()
	return woID, dID
}

func (s *Services) spawnCheckpointWO(taskID int64, step *routingStep) (int64, int64) {
	return s.spawnNextWO(taskID, step, 0)
}

func (s *Services) autoStock(boxCode string, warehouseID, processID int64, qty float64, txnType string) error {
	var productID, wh, boxID int64
	_ = s.DB.QueryRow(`SELECT id, product_id, COALESCE(warehouse_id,1) FROM inv_board_code WHERE code=?`, boxCode).Scan(&boxID, &productID, &wh)
	if warehouseID > 0 {
		wh = warehouseID
	}
	if productID == 0 {
		productID = 1
	}
	if boxID <= 0 {
		return fmt.Errorf("BOX_NOT_FOUND")
	}
	dir := "out"
	if txnType == "purchase_in" || txnType == "produce_in" {
		dir = "in"
	}
	key := fmt.Sprintf("flow-stock:%d:%s", boxID, txnType)
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	// Touch the board row so consume/in stays tied to a still-valid box in the same tx as outbox.
	var st string
	if err := tx.QueryRow(`SELECT COALESCE(status,'') FROM inv_board_code WHERE id=? FOR UPDATE`, boxID).Scan(&st); err != nil {
		return err
	}
	if err := s.enqueueIntegration(tx, "stock_move", key, integration.StockMove{
		IdempotencyKey: key,
		DocNo:          fmt.Sprintf("FLOW-%d-%s", boxID, txnType),
		DocType:        txnType,
		WarehouseID:    wh,
		ProductID:      productID,
		Qty:            qty,
		Direction:      dir,
		BoardCodeID:    boxID,
		Remark:         "auto:" + boxCode,
	}); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	return s.flushOutboxKey(key)
}

func (s *Services) autoStockInNewBox(oldCode string, warehouseID, processID int64, qty float64, taskID, woID, stepID int64) (string, error) {
	old, fail := s.loadBoardByCode(oldCode)
	if fail != "" || old == nil {
		return "", fmt.Errorf("%s", fail)
	}
	if taskID > 0 {
		old.TaskID = taskID
	}
	if woID > 0 {
		old.WoID = woID
	}
	newCode, _, err := s.stockInNewBoardFrom(old, warehouseID, processID, stepID, qty)
	return newCode, err
}

func (s *Services) writeFlowEvent(sourceType string, sourceID, fromStep, toStep int64, trigger, traceID, status, errMsg, payload string) int64 {
	res, err := s.DB.Exec(`INSERT INTO pd_flow_event(source_type, source_id, from_step_id, to_step_id, trigger_action, trace_id, status, error, payload_json)
		VALUES(?,?,?,?,?,?,?,?,?)`, sourceType, sourceID, nullIf0(fromStep), nullIf0(toStep), trigger, traceID, status, errMsg, payload)
	if err != nil {
		return 0
	}
	id, _ := res.LastInsertId()
	return id
}

func nullIf0(v int64) interface{} {
	if v == 0 {
		return nil
	}
	return v
}

func (s *Services) handleFlowEvents(c *gin.Context, method, action, path string) bool {
	if strings.Contains(path, "/retry") && method == "POST" {
		id := paramID(c)
		var status, payload, trigger string
		var sourceID, fromStep int64
		err := s.DB.QueryRow(`SELECT source_id, COALESCE(from_step_id,0), trigger_action, status, COALESCE(payload_json,'{}') FROM pd_flow_event WHERE id=?`, id).
			Scan(&sourceID, &fromStep, &trigger, &status, &payload)
		if err != nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		var p map[string]interface{}
		_ = json.Unmarshal([]byte(payload), &p)
		qty, _ := asFloat(p["qty"])
		box, _ := p["board_code"].(string)
		step := s.loadStep(fromStep)
		if step == nil {
			api.FailJSON(c, "STEP_MISSING")
			return true
		}
		out := s.AfterReportWork(c, sourceID, step.ProcessID, 0, qty, box, 0, 0, fromStep)
		_, _ = s.DB.Exec(`UPDATE pd_flow_event SET status='ok', error='' WHERE id=?`, id)
		api.OK(c, gin.H{"retried": id, "result": out})
		return true
	}
	return s.handleTableCRUD(c, "production/flow-events", action)
}

func (s *Services) handleFlowRules(c *gin.Context, method, action string) bool {
	if method == "GET" || action == "list" || action == "get" {
		rid := int64(1)
		if q := c.Query("routing_id"); q != "" {
			if v, err := strconv.ParseInt(q, 10, 64); err == nil && v > 0 {
				rid = v
			}
		}
		rows, err := s.DB.Query(`SELECT id FROM pd_routing_step WHERE routing_id=? ORDER BY seq_no`, rid)
		if err != nil {
			api.FailJSON(c, "DB_ERROR")
			return true
		}
		defer rows.Close()
		list := []gin.H{}
		for rows.Next() {
			var id int64
			if rows.Scan(&id) != nil {
				continue
			}
			st := s.loadStep(id)
			if st == nil {
				continue
			}
			item := gin.H{
				"id": st.ID, "routing_id": st.RoutingID, "seq_no": st.SeqNo, "process_id": st.ProcessID, "step_code": st.StepCode, "step_name": st.StepName,
				"is_piecework": st.IsPiecework, "is_inbound_checkpoint": st.IsInboundCheckpoint, "checkpoint_bind_warehouse": st.CheckpointBindWarehouse, "auto_next": st.AutoNext,
				"auto_stock_in": st.AutoStockIn, "auto_stock_out": st.AutoStockOut, "warehouse_id": st.WarehouseID,
				"is_qc_required": st.IsQCRequired, "tool_names": st.ToolNames,
				"input_product_id": st.InputProductID, "aux_product_id": st.AuxProductID, "output_product_id": st.OutputProductID,
				"byproduct_type": st.ByproductType, "sku_change": st.SkuChange, "allow_return": st.AllowReturn, "allow_scrap": st.AllowScrap,
				"default_exit": st.DefaultExit,
			}
			item["input_product_name"] = s.productNameOf(st.InputProductID)
			item["output_product_name"] = s.productNameOf(st.OutputProductID)
			list = append(list, item)
		}
		api.OK(c, gin.H{"routing_id": rid, "steps": list})
		return true
	}
	if method == "PUT" || action == "replace" {
		body := bindBody(c)
		if steps, ok := body["steps"].([]interface{}); ok {
			for _, ln := range steps {
				m, _ := ln.(map[string]interface{})
				if m == nil {
					continue
				}
				id, _ := asInt64(m["id"])
				if id == 0 {
					continue
				}
				_, _ = s.DB.Exec(`UPDATE pd_routing_step SET is_piecework=?, is_inbound_checkpoint=?, checkpoint_bind_warehouse=?, auto_next=?, auto_stock_in=?, auto_stock_out=?, warehouse_id=? WHERE id=?`,
					boolInt(m["is_piecework"]), boolInt(m["is_inbound_checkpoint"]), boolInt(m["checkpoint_bind_warehouse"]), boolInt(m["auto_next"]),
					boolInt(m["auto_stock_in"]), boolInt(m["auto_stock_out"]), nullIf0(mustInt(m["warehouse_id"])), id)
			}
		}
		api.OK(c, gin.H{"ok": true})
		return true
	}
	return true
}

func boolInt(v interface{}) int {
	switch t := v.(type) {
	case bool:
		if t {
			return 1
		}
	case float64:
		if t != 0 {
			return 1
		}
	case string:
		if t == "1" || t == "true" {
			return 1
		}
	}
	return 0
}

func mustInt(v interface{}) int64 {
	n, _ := asInt64(v)
	return n
}
