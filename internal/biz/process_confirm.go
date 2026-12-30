package biz

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/integration"
	"erp/internal/middleware"
	"erp/internal/notify"
)

func (s *Services) loadReportWork(id int64) gin.H {
	var dispatchID, woID, processID, workerID int64
	var docNo, status, reported, scan, snap, qc, confirmedAt string
	var qty, weight, inW, outW, loss, util float64
	var confirmedBy, opUserID, opEmpID int64
	err := s.DB.QueryRow(`SELECT doc_no, COALESCE(dispatch_id,0), COALESCE(work_order_id,0), process_id, worker_id,
		qty, COALESCE(weight,0), COALESCE(input_weight,0), COALESCE(output_weight,0), COALESCE(loss,0), COALESCE(utilization,0),
		status, COALESCE(reported_at,''), COALESCE(scan_code,''), COALESCE(confirmed_by,0), COALESCE(confirmed_at,''),
		COALESCE(confirmed_snapshot_json,''), COALESCE(process_qc_result,''),
		COALESCE(operator_user_id,0), COALESCE(operator_employee_id,0)
		FROM pd_report_work WHERE id=?`, id).
		Scan(&docNo, &dispatchID, &woID, &processID, &workerID, &qty, &weight, &inW, &outW, &loss, &util,
			&status, &reported, &scan, &confirmedBy, &confirmedAt, &snap, &qc, &opUserID, &opEmpID)
	if err != nil {
		return nil
	}
	var workerName, opName string
	_ = s.DB.QueryRow(`SELECT COALESCE(name,'') FROM hr_employee WHERE id=?`, workerID).Scan(&workerName)
	if opEmpID > 0 {
		_ = s.DB.QueryRow(`SELECT COALESCE(name,'') FROM hr_employee WHERE id=?`, opEmpID).Scan(&opName)
	} else if opUserID > 0 {
		_ = s.DB.QueryRow(`SELECT COALESCE(e.name,u.login_name,'') FROM iam_user u
			LEFT JOIN hr_employee e ON e.id=u.employee_id WHERE u.id=?`, opUserID).Scan(&opName)
	}
	return gin.H{
		"id": id, "doc_no": docNo, "dispatch_id": dispatchID, "work_order_id": woID, "process_id": processID,
		"worker_id": workerID, "worker_name": workerName, "qty": qty, "weight": weight, "input_weight": inW, "output_weight": outW,
		"loss": loss, "utilization": util, "status": status, "reported_at": reported, "scan_code": scan,
		"confirmed_by": confirmedBy, "confirmed_at": confirmedAt, "confirmed_snapshot_json": snap,
		"process_qc_result": qc, "operator_user_id": opUserID, "operator_employee_id": opEmpID, "operator_name": opName,
		"pass_for_other": opEmpID > 0 && workerID != opEmpID,
		"evidences":      s.listEvidence("report_work", id),
	}
}

// applyReportWorkConfirm 将待确认报工过账；失败返回错误码（不写 HTTP）。
func (s *Services) applyReportWorkConfirm(c *gin.Context, id int64, body map[string]interface{}) (gin.H, string) {
	m := s.loadReportWork(id)
	if m == nil {
		return nil, "NOT_FOUND"
	}
	if strOr(m["status"]) == "posted" || strOr(m["confirmed_at"]) != "" {
		return nil, "ALREADY_CONFIRMED"
	}
	if strOr(m["status"]) == "void" {
		return nil, "VOIDED"
	}

	inW, _ := asFloat(m["input_weight"])
	outW, _ := asFloat(m["output_weight"])
	if v, ok := asFloat(body["input_weight"]); ok && v > 0 {
		inW = v
	}
	if v, ok := asFloat(body["output_weight"]); ok && v > 0 {
		outW = v
	}
	loss := inW - outW
	if loss < 0 {
		loss = 0
	}
	util := 0.0
	if inW > 0 {
		util = outW / inW
	}

	qc := strings.ToLower(strOrDef(body["process_qc_result"], strOr(m["process_qc_result"])))
	if qc == "" {
		qc = "pass"
	}
	if qc == "合格" {
		qc = "pass"
	}
	if qc == "不合格" {
		qc = "fail"
	}
	if qc != "pass" {
		return nil, "PROCESS_QC_FAIL"
	}
	if img := strOrDef(body["qc_image_url"], strOr(body["image_url"])); img != "" {
		_, _ = s.addEvidence(c, "report_work", id, "process_qc_photo", img, nil)
	}

	var uid int64
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
	}
	snap := nowSnap(map[string]interface{}{
		"input_weight": inW, "output_weight": outW, "loss": loss, "utilization": util, "process_qc_result": qc,
		"bag_qty": asFloatOr0(body["bag_qty"]), "scrap_type": strOr(body["scrap_type"]),
	})
	bagQty := asFloatOr0(body["bag_qty"])
	tx, err := s.DB.Begin()
	if err != nil {
		return nil, "DB_ERROR:" + err.Error()
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE pd_report_work SET input_weight=?, output_weight=?, qty=?, weight=?, qty_net=?, loss=?, utilization=?,
		process_qc_result=?, confirmed_by=?, confirmed_at=NOW(), confirmed_snapshot_json=?, status='posted', bag_qty=? WHERE id=?`,
		inW, outW, outW, outW, outW, loss, util, qc, uid, snap, bagQty, id); err != nil {
		return nil, "DB_ERROR:" + err.Error()
	}
	lossKey := ""
	if loss > 0 {
		pid, _ := asInt64(m["process_id"])
		scrapType := strOrDef(body["scrap_type"], "process_loss")
		scrapPID := int64(1)
		if st := s.stationForTraceProcess("", pid, 0); st.InputProductID > 0 {
			scrapPID = st.InputProductID
			if scrapType == "process_loss" && st.ByproductType != "" {
				scrapType = st.ByproductType
			}
		}
		_, _ = tx.Exec(`INSERT INTO pd_scrap_record(doc_no, process_id, product_id, qty, weight, disposition, status, scrap_type)
			VALUES(?,?,?,?,?, 'process_loss','recorded',?)`,
			fmt.Sprintf("SCR-%d-%d", id, time.Now().UnixNano()%1e6), pid, scrapPID, loss, loss, scrapType)
		box := s.resolveProcessLossBox(m)
		if box != "" {
			move, ok := s.processLossMove(id, box, loss)
			if ok {
				lossKey = move.IdempotencyKey
				if err := s.enqueueIntegration(tx, "stock_move", lossKey, move); err != nil {
					return nil, "STOCK_OUT_FAILED:" + err.Error()
				}
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, "DB_ERROR:" + err.Error()
	}
	if lossKey != "" {
		if err := s.flushOutboxKey(lossKey); err != nil {
			return nil, "STOCK_OUT_FAILED:" + err.Error()
		}
	}

	processID, _ := asInt64(m["process_id"])
	workerID, _ := asInt64(m["worker_id"])
	woID, _ := asInt64(m["work_order_id"])
	box := strOr(m["scan_code"])
	var taskID, stepID int64
	if woID > 0 {
		_ = s.DB.QueryRow(`SELECT COALESCE(task_id,0), COALESCE(routing_step_id,0) FROM pd_work_order WHERE id=?`, woID).Scan(&taskID, &stepID)
	}
	if stepID == 0 && box != "" {
		_ = s.DB.QueryRow(`SELECT COALESCE(current_step_id,0), COALESCE(task_id,0) FROM inv_board_code WHERE code=?`, box).Scan(&stepID, &taskID)
	}
	flow := s.AfterReportWork(c, id, processID, workerID, outW, box, taskID, woID, stepID, inW, loss, util)
	s.writeAuditCtx(c, "report_work", id, "confirm", "worker_confirm", m, s.loadReportWork(id))
	out := s.loadReportWork(id)
	for k, v := range flow {
		out[k] = v
	}
	if s.Notify != nil {
		s.Notify.NotifyNext(c, notify.Event{
			Key: "production.report_confirmed", BizType: "report_work", BizID: id,
			DocNo: strOr(out["doc_no"]), TraceCode: box,
			FromRole: "piece", ToRoles: []string{"foreman"}, CreateTask: true,
			Payload: gin.H{"scan_code": box, "loss": out["loss"], "output_weight": out["output_weight"], "next": flow["next"]},
		})
	}
	return out, ""
}

// confirmReportWork 工人确认报工/定损/工序 QC 后过账工序环。
func (s *Services) confirmReportWork(c *gin.Context) bool {
	if !s.requireAnyRole(c, "piece", "fixed", "foreman", "line_worker") {
		return true
	}
	id := paramID(c)
	body := bindBody(c)
	out, failCode := s.applyReportWorkConfirm(c, id, body)
	if failCode != "" {
		api.FailJSON(c, failCode)
		return true
	}
	api.OK(c, out)
	return true
}

// voidReportWorkDraft 作废未确认过站草稿（与「领出未用完退库」分开，不计件、无库存回冲）。
func (s *Services) voidReportWorkDraft(c *gin.Context) bool {
	if !s.requireAnyRole(c, "piece", "fixed", "foreman", "line_worker", "admin") {
		return true
	}
	id := paramID(c)
	m := s.loadReportWork(id)
	if m == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	st := strOr(m["status"])
	if st != "confirm_pending" && st != "draft" && st != "submitted" {
		api.FailJSON(c, "ONLY_DRAFT_VOIDABLE")
		return true
	}
	if strOr(m["confirmed_at"]) != "" || st == "posted" {
		api.FailJSON(c, "ALREADY_CONFIRMED")
		return true
	}
	body := bindBody(c)
	_, err := s.DB.Exec(`UPDATE pd_report_work SET status='void' WHERE id=? AND status IN ('confirm_pending','draft','submitted')`, id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	s.writeAuditCtx(c, "report_work", id, "void", strOrDef(body["remark"], "void_draft"), m, s.loadReportWork(id))
	api.OK(c, gin.H{"id": id, "status": "void"})
	return true
}

func (s *Services) resolveProcessLossBox(m gin.H) string {
	box := strings.TrimSpace(strOr(m["scan_code"]))
	if box != "" {
		return box
	}
	trace := strings.TrimSpace(strOr(m["trace_code"]))
	if trace == "" {
		woID := asInt64Or0(m["work_order_id"])
		if woID == 0 {
			did := asInt64Or0(m["dispatch_id"])
			if did > 0 {
				_ = s.DB.QueryRow(`SELECT COALESCE(work_order_id,0) FROM pd_dispatch WHERE id=?`, did).Scan(&woID)
			}
		}
		if woID > 0 {
			_ = s.DB.QueryRow(`SELECT COALESCE(code,''), COALESCE(trace_code,'') FROM inv_board_code WHERE work_order_id=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, woID).
				Scan(&box, &trace)
			if box != "" {
				return box
			}
		}
		if trace == "" && woID > 0 {
			_ = s.DB.QueryRow(`SELECT COALESCE(trace_code,'') FROM pd_process_issue WHERE process_id=? AND COALESCE(trace_code,'')<>'' ORDER BY id DESC LIMIT 1`, asInt64Or0(m["process_id"])).Scan(&trace)
		}
	}
	if trace != "" {
		_ = s.DB.QueryRow(`SELECT code FROM inv_board_code WHERE UPPER(COALESCE(trace_code,''))=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, strings.ToUpper(trace)).Scan(&box)
		if box != "" {
			return box
		}
		return trace
	}
	return ""
}

func (s *Services) processLossMove(reportID int64, boxCode string, loss float64) (integration.StockMove, bool) {
	if loss <= 0 || strings.TrimSpace(boxCode) == "" {
		return integration.StockMove{}, false
	}
	var productID, wh int64
	_ = s.DB.QueryRow(`SELECT product_id, COALESCE(warehouse_id,1) FROM inv_board_code WHERE code=?`, boxCode).Scan(&productID, &wh)
	if productID == 0 {
		_ = s.DB.QueryRow(`SELECT product_id, COALESCE(warehouse_id,1) FROM inv_board_code WHERE UPPER(COALESCE(trace_code,''))=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`,
			strings.ToUpper(boxCode)).Scan(&productID, &wh)
	}
	if productID == 0 {
		productID = 1
	}
	if wh == 0 {
		wh = 1
	}
	return integration.StockMove{
		IdempotencyKey: fmt.Sprintf("process-loss:%d", reportID),
		DocNo:          fmt.Sprintf("PLOSS-%d", reportID),
		DocType:        "process_loss",
		WarehouseID:    wh,
		ProductID:      productID,
		Qty:            loss,
		Direction:      "out",
		Remark:         "loss:" + boxCode,
	}, true
}

func (s *Services) writeProcessLossTxn(reportID int64, boxCode string, loss float64) error {
	m, ok := s.processLossMove(reportID, boxCode, loss)
	if !ok {
		return nil
	}
	_, err := s.PostStockMove(m)
	return err
}

// payLaborSummary 已下线：MES 只锁定量产/计件事实，发薪统一走 ERP 工资单（按日或按月）。
func (s *Services) payLaborSummary(c *gin.Context) bool {
	api.FailJSON(c, "FEATURE_REMOVED:mes_labor_pay;use_erp_payroll_sheets")
	return true
}
