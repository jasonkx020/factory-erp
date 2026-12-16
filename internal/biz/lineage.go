package biz

import (
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

// Lineage hard rules: no orphan writes; every qty must trace to a parent; mid-leave must clear material.

// assertIssueClearForWorkDone enforces mid-leave / 确认结束前物料闭环：
// issue − returned − completed ≈ 0，且不得仍有 return_pending。
// 这样日结工资（issue−returned）在闭环后等于 completed，员工无法带走料却按全额领计件。
func assertIssueClearForWorkDone(bizStatus string, issueKg, returnedKg, completedKg float64) string {
	st := strings.ToLower(strings.TrimSpace(bizStatus))
	if st == "return_pending" {
		return "RETURN_PENDING"
	}
	if st == "issue_pending_warehouse" {
		return "ISSUE_NOT_APPROVED"
	}
	if rem := issueRemain(issueKg, returnedKg, completedKg); rem > kgEps {
		return "ISSUE_REMAIN_MUST_CLEAR"
	}
	return ""
}

// assertBoardIssueLineage requires board + trace before creating a board-scoped issue.
func assertBoardIssueLineage(board *boardState) string {
	if board == nil {
		return "BOARD_REQUIRED"
	}
	if board.ID <= 0 || strings.TrimSpace(board.Code) == "" {
		return "BOARD_REQUIRED"
	}
	if strings.TrimSpace(board.Trace) == "" {
		return "TRACE_CODE_REQUIRED"
	}
	if board.Status == "finished" || board.Status == "destroyed" {
		return "BOARD_FINISHED"
	}
	return ""
}

// assertShipLineage requires warehouse + product + positive qty for sales_out via PostStockMove.
func assertShipLineage(warehouseID, productID int64, qty float64) string {
	if warehouseID <= 0 {
		return "WAREHOUSE_REQUIRED"
	}
	if productID <= 0 {
		return "PRODUCT_REQUIRED"
	}
	if qty <= kgEps {
		return "INVALID_QTY"
	}
	return ""
}

// handleLineageQuery GET /production/lineage?trace_code=&board_code=
// Aggregates upstream/self/downstream for 上下可查.
func (s *Services) handleLineageQuery(c *gin.Context) bool {
	trace := strings.ToUpper(strings.TrimSpace(c.Query("trace_code")))
	boardCode := strings.TrimSpace(c.Query("board_code"))
	if boardCode == "" {
		boardCode = strings.TrimSpace(c.Query("code"))
	}
	if trace == "" && boardCode == "" {
		api.FailJSON(c, "TRACE_OR_BOARD_REQUIRED")
		return true
	}

	upstream := []gin.H{}
	downstream := []gin.H{}
	self := gin.H{}

	if boardCode != "" {
		var id, productID, wh, processID, stepID int64
		var code, tr, status string
		var weight float64
		err := s.DB.QueryRow(`SELECT id, code, COALESCE(trace_code,''), COALESCE(product_id,0), COALESCE(warehouse_id,0),
			COALESCE(current_process_id,0), COALESCE(current_step_id,0), COALESCE(weight,0), COALESCE(status,'')
			FROM inv_board_code WHERE code=? AND COALESCE(is_deleted,0)=0`, boardCode).
			Scan(&id, &code, &tr, &productID, &wh, &processID, &stepID, &weight, &status)
		if err == nil {
			if trace == "" {
				trace = strings.ToUpper(tr)
			}
			self = gin.H{
				"type": "board", "id": id, "board_code": code, "trace_code": tr,
				"product_id": productID, "warehouse_id": wh, "process_id": processID,
				"step_id": stepID, "weight": weight, "status": status,
			}
			var parentID int64
			_ = s.DB.QueryRow(`SELECT COALESCE(parent_board_id,0) FROM inv_board_code WHERE id=?`, id).Scan(&parentID)
			if parentID > 0 {
				var pc, pt string
				_ = s.DB.QueryRow(`SELECT code, COALESCE(trace_code,'') FROM inv_board_code WHERE id=?`, parentID).Scan(&pc, &pt)
				upstream = append(upstream, gin.H{
					"type": "parent_board", "id": parentID, "board_code": pc, "trace_code": pt,
				})
			}
		}
	}

	if trace != "" {
		var wid, farmerID, supplierID int64
		var docNo, status, tc string
		var net float64
		err := s.DB.QueryRow(`SELECT id, doc_no, COALESCE(status,''), COALESCE(trace_code,''),
			COALESCE(net_weight,0), COALESCE(farmer_id,0), COALESCE(supplier_id,0)
			FROM pur_weigh_ticket WHERE UPPER(COALESCE(trace_code,''))=UPPER(?) AND COALESCE(is_deleted,0)=0
			ORDER BY id DESC LIMIT 1`, trace).
			Scan(&wid, &docNo, &status, &tc, &net, &farmerID, &supplierID)
		if err == nil {
			upstream = append(upstream, gin.H{
				"type": "weigh_ticket", "id": wid, "doc_no": docNo, "status": status,
				"trace_code": tc, "net_weight": net, "farmer_id": farmerID, "supplier_id": supplierID,
			})
			if len(self) == 0 {
				self = gin.H{"type": "trace", "trace_code": trace, "weigh_ticket_id": wid}
			}
		}

		rows, qerr := s.DB.Query(`SELECT id, code, COALESCE(status,''), COALESCE(weight,0), COALESCE(current_process_id,0)
			FROM inv_board_code WHERE UPPER(COALESCE(trace_code,''))=UPPER(?) AND COALESCE(is_deleted,0)=0 ORDER BY id`, trace)
		if qerr == nil {
			defer rows.Close()
			for rows.Next() {
				var bid, proc int64
				var code, st string
				var w float64
				if rows.Scan(&bid, &code, &st, &w, &proc) != nil {
					continue
				}
				downstream = append(downstream, gin.H{
					"type": "board", "id": bid, "board_code": code, "status": st, "weight": w, "process_id": proc,
				})
			}
		}
	}

	out := gin.H{
		"trace_code": trace,
		"board_code": boardCode,
		"upstream":   upstream,
		"self":       self,
		"downstream": downstream,
		"events":     []gin.H{},
		"issues":     []gin.H{},
	}

	// Issues (material custody — anti-cheat evidence)
	{
		q := `SELECT id, COALESCE(board_code,''), COALESCE(trace_code,''), process_id, worker_id,
			issue_kg, returned_kg, completed_kg, COALESCE(wage_settled_kg,0), COALESCE(biz_status,''), COALESCE(status,'')
			FROM pd_process_issue WHERE 1=1`
		args := []interface{}{}
		if boardCode != "" {
			q += ` AND board_code=?`
			args = append(args, boardCode)
		} else if trace != "" {
			q += ` AND UPPER(COALESCE(trace_code,''))=UPPER(?)`
			args = append(args, trace)
		}
		q += ` ORDER BY id DESC LIMIT 100`
		rows, err := s.DB.Query(q, args...)
		if err == nil {
			defer rows.Close()
			issues := []gin.H{}
			for rows.Next() {
				var id, processID, workerID int64
				var bc, tc, biz, st string
				var issue, ret, done, settled float64
				if rows.Scan(&id, &bc, &tc, &processID, &workerID, &issue, &ret, &done, &settled, &biz, &st) != nil {
					continue
				}
				rem := issueRemain(issue, ret, done)
				issues = append(issues, gin.H{
					"id": id, "board_code": bc, "trace_code": tc, "process_id": processID, "worker_id": workerID,
					"issue_kg": issue, "returned_kg": ret, "completed_kg": done, "wage_settled_kg": settled,
					"remain_kg": rem, "biz_status": biz, "status": st,
					"wage_base_kg": roundKg(issue - ret - settled),
					"clear_ok":    rem <= kgEps && biz != "return_pending",
				})
			}
			out["issues"] = issues
		}
	}

	// Station flow events
	{
		q := `SELECT id, COALESCE(event_type,''), COALESCE(board_code,''), COALESCE(trace_code,''),
			COALESCE(process_id,0), COALESCE(worker_id,0), COALESCE(kg,0), COALESCE(ref_type,''), COALESCE(ref_id,0), created_at
			FROM pd_station_flow_log WHERE 1=1`
		args := []interface{}{}
		if boardCode != "" {
			q += ` AND board_code=?`
			args = append(args, boardCode)
		} else if trace != "" {
			q += ` AND UPPER(COALESCE(trace_code,''))=UPPER(?)`
			args = append(args, trace)
		}
		q += ` ORDER BY id DESC LIMIT 200`
		rows, err := s.DB.Query(q, args...)
		if err == nil {
			defer rows.Close()
			evs := []gin.H{}
			for rows.Next() {
				var id, processID, workerID, refID int64
				var et, bc, tc, refType, created string
				var kg float64
				if rows.Scan(&id, &et, &bc, &tc, &processID, &workerID, &kg, &refType, &refID, &created) != nil {
					continue
				}
				evs = append(evs, gin.H{
					"id": id, "event_type": et, "board_code": bc, "trace_code": tc,
					"process_id": processID, "worker_id": workerID, "kg": kg,
					"ref_type": refType, "ref_id": refID, "created_at": created,
				})
			}
			out["events"] = evs
		}
	}

	// 经营卡摘要：每格均可回追到 upstream/issues/events
	var netWeight, boardWeight, issueKg, returnedKg, completedKg, wageBase float64
	var boardN, openRemainN int
	for _, b := range downstream {
		boardN++
		boardWeight += asFloatOr0(b["weight"])
	}
	if issues, ok := out["issues"].([]gin.H); ok {
		for _, is := range issues {
			issueKg += asFloatOr0(is["issue_kg"])
			returnedKg += asFloatOr0(is["returned_kg"])
			completedKg += asFloatOr0(is["completed_kg"])
			wageBase += asFloatOr0(is["wage_base_kg"])
			if !asBoolish(is["clear_ok"]) {
				openRemainN++
			}
		}
	}
	for _, u := range upstream {
		if strOr(u["type"]) == "weigh_ticket" {
			netWeight += asFloatOr0(u["net_weight"])
		}
	}
	out["summary"] = gin.H{
		"net_weight":           roundKg(netWeight),
		"board_count":          boardN,
		"board_weight":         roundKg(boardWeight),
		"issue_kg":             roundKg(issueKg),
		"returned_kg":          roundKg(returnedKg),
		"completed_kg":         roundKg(completedKg),
		"wage_base_kg":         roundKg(wageBase),
		"uncleared_issue_count": openRemainN,
		"loss_vs_net":          roundKg(netWeight - boardWeight),
	}

	api.OK(c, out)
	return true
}

func asBoolish(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	default:
		return false
	}
}
