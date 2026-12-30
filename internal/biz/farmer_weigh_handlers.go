package biz

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/integration"
	"erp/internal/middleware"
	"erp/internal/notify"
	"erp/internal/persistence/sqlutil"
)

func (s *Services) handleFarmers(c *gin.Context, method, action string) bool {
	switch {
	case action == "list":
		return s.listFarmers(c)
	case action == "create":
		return s.createFarmer(c)
	case action == "get":
		return s.getFarmer(c)
	case action == "update" || action == "replace":
		return s.updateFarmer(c)
	case action == "delete":
		return s.refuseDelete(c)
	}
	return false
}

func (s *Services) listFarmers(c *gin.Context) bool {
	pageNum, pageSize := sqlutil.Page(c)
	kw := strings.TrimSpace(c.Query("keyword"))
	mobileQ := strings.TrimSpace(c.Query("mobile"))
	nameQ := strings.TrimSpace(c.Query("name"))
	idQ := strings.TrimSpace(c.Query("id"))
	where := `WHERE COALESCE(is_deleted,0)=0`
	args := []interface{}{}
	searching := idQ != "" || mobileQ != "" || nameQ != "" || kw != ""
	if searching {
		where += ` AND status='active'`
	}
	if idQ != "" {
		where += ` AND id=?`
		args = append(args, idQ)
	}
	if mobileQ != "" {
		// 手机号：精确或后缀/前缀模糊
		where += ` AND mobile LIKE ?`
		args = append(args, "%"+mobileQ+"%")
	}
	if nameQ != "" {
		where += ` AND name LIKE ?`
		args = append(args, "%"+nameQ+"%")
	}
	if kw != "" {
		where += ` AND (name LIKE ? OR mobile LIKE ? OR code LIKE ? OR origin LIKE ?)`
		like := "%" + kw + "%"
		args = append(args, like, like, like, like)
	}
	// 1A：农户档案列表改为个人供应商视图（兼容旧 App 字段名）
	s.ensureSupplierKYCColumns()
	sw := `WHERE COALESCE(is_deleted,0)=0 AND party_kind='person'`
	sargs := []interface{}{}
	if searching {
		sw += ` AND status IN ('qualified','active','potential')`
	}
	if idQ != "" {
		sw += ` AND id=?`
		sargs = append(sargs, idQ)
	}
	if mobileQ != "" {
		sw += ` AND mobile LIKE ?`
		sargs = append(sargs, "%"+mobileQ+"%")
	}
	if nameQ != "" {
		sw += ` AND name LIKE ?`
		sargs = append(sargs, "%"+nameQ+"%")
	}
	if kw != "" {
		sw += ` AND (name LIKE ? OR COALESCE(mobile,'') LIKE ? OR code LIKE ? OR COALESCE(origin,'') LIKE ?)`
		like := "%" + kw + "%"
		sargs = append(sargs, like, like, like, like)
	}
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pur_supplier `+sw, sargs...).Scan(&total)
	sargs = append(sargs, pageSize, (pageNum-1)*pageSize)
	rows, err := s.DB.Query(`SELECT id, code, name, COALESCE(mobile,''), COALESCE(origin,''), status, COALESCE(remark,''),
		created_at, COALESCE(default_unit_price,0), COALESCE(source_farmer_id,0),
		COALESCE(id_card_no,''), COALESCE(id_card_front_url,''), COALESCE(id_card_back_url,''), COALESCE(bank_card_front_url,'')
		FROM pur_supplier `+sw+` ORDER BY id DESC LIMIT ? OFFSET ?`, sargs...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var id, srcFarmer int64
		var code, name, mobile, origin, status, remark, created, idCard, front, back, bankURL string
		var price float64
		_ = rows.Scan(&id, &code, &name, &mobile, &origin, &status, &remark, &created, &price, &srcFarmer, &idCard, &front, &back, &bankURL)
		st := status
		if st == "qualified" {
			st = "active"
		}
		list = append(list, gin.H{
			"id": id, "supplier_id": id, "farmer_id": srcFarmer, "code": code, "name": name, "mobile": mobile, "origin": origin,
			"status": st, "remark": remark, "created_at": created, "default_unit_price": price,
			"party_kind": "person", "id_card_no": idCard, "id_card_front_url": front, "id_card_back_url": back, "bank_card_front_url": bankURL,
		})
	}
	api.PageOK(c, list, total, pageNum, pageSize)
	return true
}

func (s *Services) createFarmer(c *gin.Context) bool {
	// 1A：创建农户」改为创建个人供应商」（过磅兼容入口）
	body := bindBody(c)
	body["party_kind"] = "person"
	if strOr(body["status"]) == "active" || strOr(body["status"]) == "" {
		body["status"] = "qualified"
	}
	if strOr(body["supplier_type"]) == "" {
		body["supplier_type"] = "raw"
	}
	// 简易建档（无证照）允许：现场过磅；完整 KYC 走 /purchase/suppliers
	name := strings.TrimSpace(strOr(body["name"]))
	if name == "" {
		api.FailJSON(c, "NAME_REQUIRED")
		return true
	}
	id, err := s.ensureSupplierForWeigh(name, strOr(body["mobile"]), strOr(body["origin"]))
	if err != nil || id <= 0 {
		api.FailJSON(c, "DB_ERROR")
		return true
	}
	if price, ok := asFloat(body["default_unit_price"]); ok && price > 0 {
		_, _ = s.DB.Exec(`UPDATE pur_supplier SET default_unit_price=? WHERE id=?`, price, id)
	}
	if remark := strOr(body["remark"]); remark != "" {
		_, _ = s.DB.Exec(`UPDATE pur_supplier SET remark=? WHERE id=?`, remark, id)
	}
	m := s.loadSupplier(id)
	if m != nil {
		m["farmer_id"] = m["source_farmer_id"]
		api.OK(c, m)
		return true
	}
	api.OK(c, gin.H{"id": id, "supplier_id": id})
	return true
}

// ensureFarmerForWeigh 兼容旧调用：改为创建个人供应商」。
func (s *Services) ensureFarmerForWeigh(name, mobile, origin string) (int64, error) {
	return s.ensureSupplierForWeigh(name, mobile, origin)
}

func (s *Services) getFarmer(c *gin.Context) bool {
	m := s.loadFarmer(paramID(c))
	if m["id"] == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	api.OK(c, m)
	return true
}

func (s *Services) updateFarmer(c *gin.Context) bool {
	id := paramID(c)
	body := bindBody(c)
	supplierID := s.resolveFarmerSupplierID(id)
	if supplierID > 0 {
		st := strOr(body["status"])
		if st == "active" {
			st = "qualified"
		}
		_, err := s.DB.Exec(`UPDATE pur_supplier SET name=COALESCE(NULLIF(?,''),name), mobile=COALESCE(NULLIF(?,''),mobile),
			origin=COALESCE(NULLIF(?,''),origin), status=COALESCE(NULLIF(?,''),status),
			remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=? AND COALESCE(is_deleted,0)=0`,
			strOr(body["name"]), strOr(body["mobile"]), strOr(body["origin"]), st, strOr(body["remark"]), supplierID)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		if price, ok := asFloat(body["default_unit_price"]); ok && price > 0 {
			_, _ = s.DB.Exec(`UPDATE pur_supplier SET default_unit_price=? WHERE id=?`, price, supplierID)
		}
		var srcFarmer int64
		_ = s.DB.QueryRow(`SELECT COALESCE(source_farmer_id,0) FROM pur_supplier WHERE id=?`, supplierID).Scan(&srcFarmer)
		if srcFarmer > 0 {
			_, _ = s.DB.Exec(`UPDATE pur_farmer SET name=COALESCE(NULLIF(?,''),name), mobile=COALESCE(NULLIF(?,''),mobile),
				origin=COALESCE(NULLIF(?,''),origin), trace_code=COALESCE(NULLIF(?,''),trace_code),
				trace_code_prefix=COALESCE(NULLIF(?,''),trace_code_prefix), status=COALESCE(NULLIF(?,''),status),
				remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=? AND COALESCE(is_deleted,0)=0`,
				strOr(body["name"]), strOr(body["mobile"]), strOr(body["origin"]), strOr(body["trace_code"]),
				strOr(body["trace_code_prefix"]), strOr(body["status"]), strOr(body["remark"]), srcFarmer)
		}
		api.OK(c, s.loadFarmer(supplierID))
		return true
	}
	_, err := s.DB.Exec(`UPDATE pur_farmer SET name=COALESCE(NULLIF(?,''),name), mobile=COALESCE(NULLIF(?,''),mobile),
		origin=COALESCE(NULLIF(?,''),origin), trace_code=COALESCE(NULLIF(?,''),trace_code),
		trace_code_prefix=COALESCE(NULLIF(?,''),trace_code_prefix), status=COALESCE(NULLIF(?,''),status),
		remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=? AND COALESCE(is_deleted,0)=0`,
		strOr(body["name"]), strOr(body["mobile"]), strOr(body["origin"]), strOr(body["trace_code"]),
		strOr(body["trace_code_prefix"]), strOr(body["status"]), strOr(body["remark"]), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	api.OK(c, s.loadFarmer(id))
	return true
}

func (s *Services) resolveFarmerSupplierID(id int64) int64 {
	if id <= 0 {
		return 0
	}
	if s.supplierExists(id) {
		return id
	}
	var sid int64
	_ = s.DB.QueryRow(`SELECT id FROM pur_supplier WHERE source_farmer_id=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, id).Scan(&sid)
	return sid
}

func (s *Services) loadFarmer(id int64) gin.H {
	if sid := s.resolveFarmerSupplierID(id); sid > 0 {
		m := s.loadSupplier(sid)
		if m != nil {
			st := strOr(m["status"])
			if st == "qualified" {
				st = "active"
			}
			return gin.H{
				"id": sid, "supplier_id": sid, "farmer_id": asInt64Or0(m["source_farmer_id"]),
				"code": strOr(m["code"]), "name": strOr(m["name"]), "mobile": strOr(m["mobile"]),
				"origin": strOr(m["origin"]), "trace_code": strOr(m["trace_code"]),
				"trace_code_prefix": strOr(m["trace_code_prefix"]), "status": st,
				"remark": strOr(m["remark"]), "created_at": strOr(m["created_at"]),
				"default_unit_price": asFloatOr0(m["default_unit_price"]), "party_kind": "person",
			}
		}
	}
	var code, name, mobile, origin, trace, prefix, status, remark, created string
	var price float64
	err := s.DB.QueryRow(`SELECT code, name, COALESCE(mobile,''), COALESCE(origin,''), COALESCE(trace_code,''),
		COALESCE(trace_code_prefix,''), status, COALESCE(remark,''), created_at, COALESCE(default_unit_price,0)
		FROM pur_farmer WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
		Scan(&code, &name, &mobile, &origin, &trace, &prefix, &status, &remark, &created, &price)
	if err != nil {
		err = s.DB.QueryRow(`SELECT code, name, COALESCE(mobile,''), COALESCE(origin,''), COALESCE(trace_code,''),
			COALESCE(trace_code_prefix,''), status, COALESCE(remark,''), created_at
			FROM pur_farmer WHERE id=? AND COALESCE(is_deleted,0)=0`, id).
			Scan(&code, &name, &mobile, &origin, &trace, &prefix, &status, &remark, &created)
		if err != nil {
			return gin.H{}
		}
		return gin.H{
			"id": id, "code": code, "name": name, "mobile": mobile, "origin": origin,
			"trace_code": trace, "trace_code_prefix": prefix, "status": status, "remark": remark, "created_at": created,
		}
	}
	return gin.H{
		"id": id, "code": code, "name": name, "mobile": mobile, "origin": origin,
		"trace_code": trace, "trace_code_prefix": prefix, "status": status, "remark": remark, "created_at": created,
		"default_unit_price": price,
	}
}

func (s *Services) ensureInvBoxCodeImageColumn() {
	if s == nil || s.DB == nil {
		return
	}
	_, _ = s.DB.Exec(`ALTER TABLE inv_board_code ADD COLUMN IF NOT EXISTS image_url TEXT NOT NULL DEFAULT ''`)
}

// ---------- weigh tickets ----------

func (s *Services) handleWeighTickets(c *gin.Context, method, action string) bool {
	s.ensureInvBoxCodeImageColumn()
	path := c.Request.URL.Path
	switch {
	case strings.Contains(path, "/by-trace") || action == "by-trace":
		return s.resolveWeighByTraceCode(c)
	case action == "list":
		return s.listWeighTickets(c)
	case action == "create":
		return s.createWeighTicket(c)
	case action == "get":
		id := paramID(c)
		m := s.loadWeighTicket(id)
		if m["id"] == nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		m["evidences"] = s.listEvidence("weigh_ticket", id)
		s.attachWeighProcessTrail(m, id)
		s.attachWeighVerifyMedia(m, id, strOr(m["image_url"]))
		s.attachWeighBoxProgress(m, id)
		s.attachWarehouseVerifyState(m, id)
		if claimsIsWarehouseOnly(middleware.Claims(c)) {
			m = maskWeighTicketForWarehouse(m)
			s.attachWeighBoxProgress(m, id) // mask 可能丢掉 boxes，再挂一次允许字段
			s.attachWarehouseVerifyState(m, id)
		}
		api.OK(c, m)
		return true
	case strings.Contains(path, "/warehouse-confirm") || strings.HasSuffix(action, "warehouse-confirm"):
		return s.stockInWeighTicket(c)
	case strings.Contains(path, "/box-stock-in/complete") || strings.HasSuffix(action, "box-stock-in-complete"):
		return s.completeBoxStockInWeighTicket(c)
	case strings.Contains(path, "/box-stock-in") || strings.HasSuffix(action, "box-stock-in"):
		return s.boxStockInWeighTicket(c)
	case strings.Contains(path, "/warehouse-return") || strings.HasSuffix(action, "warehouse-return"):
		return s.warehouseReturnWeighTicket(c)
	case strings.Contains(path, "/label") || strings.HasSuffix(action, "label"):
		return s.labelWeighTicket(c)
	case (strings.Contains(path, "/confirm") && !strings.Contains(path, "warehouse-confirm")) || action == "action:confirm":
		return s.confirmWeighTicket(c)
	case strings.HasSuffix(action, "qc") || (method == "POST" && strings.Contains(path, "/qc")):
		return s.qcWeighTicket(c)
	case strings.HasSuffix(action, "stock-in") || (method == "POST" && strings.Contains(path, "/stock-in")):
		return s.stockInWeighTicket(c)
	case action == "update" || action == "replace":
		return s.updateWeighTicket(c)
	case action == "delete":
		return s.refuseDelete(c)
	}
	return false
}

func (s *Services) listWeighTickets(c *gin.Context) bool {
	pageNum, pageSize := sqlutil.Page(c)
	if pageSize > 100 {
		pageSize = 100
	}
	today := time.Now()
	defFrom := today.AddDate(0, 0, -2).Format("2006-01-02")
	defTo := today.Format("2006-01-02")
	// biz_date 存 YYYY-MM-DD；兼容 date_from / biz_date_from
	dateFrom := strings.TrimSpace(c.Query("date_from"))
	if dateFrom == "" {
		dateFrom = strings.TrimSpace(c.Query("biz_date_from"))
	}
	if dateFrom == "" {
		dateFrom = defFrom
	}
	dateTo := strings.TrimSpace(c.Query("date_to"))
	if dateTo == "" {
		dateTo = strings.TrimSpace(c.Query("biz_date_to"))
	}
	if dateTo == "" {
		dateTo = defTo
	}
	fromT, errFrom := time.ParseInLocation("2006-01-02", dateFrom, time.Local)
	toT, errTo := time.ParseInLocation("2006-01-02", dateTo, time.Local)
	if errFrom != nil || errTo != nil {
		api.FailJSON(c, "DATE_RANGE_INVALID")
		return true
	}
	dateFrom = fromT.Format("2006-01-02")
	dateTo = toT.Format("2006-01-02")
	if fromT.After(toT) {
		api.FailJSON(c, "DATE_RANGE_INVALID")
		return true
	}
	if toT.Sub(fromT).Hours()/24 > 30 {
		api.FailJSON(c, "DATE_RANGE_TOO_LARGE")
		return true
	}
	settlePaidExists := `EXISTS (SELECT 1 FROM pur_farmer_settlement sx WHERE sx.weigh_ticket_id=w.id AND sx.status IN ('settle_paid','paid'))`
	where := `WHERE COALESCE(w.is_deleted,0)=0 AND w.biz_date>=? AND w.biz_date<=?`
	args := []interface{}{dateFrom, dateTo}
	if st := strings.TrimSpace(c.Query("status")); st != "" {
		where += ` AND w.status=?`
		args = append(args, st)
	}
	if kind := strings.TrimSpace(c.Query("receive_kind")); kind != "" {
		where += ` AND COALESCE(w.receive_kind,'')=?`
		args = append(args, kind)
	}
	if phase := strings.ToLower(strings.TrimSpace(c.Query("process_phase"))); phase != "" {
		switch phase {
		case "pending_bind", "pending_confirm":
			where += ` AND w.status IN ('pending_confirm','draft','qc_pass','qc_pending')`
		case "await_gate":
			where += ` AND w.status='weighed' AND COALESCE(w.receive_kind,'')<>'stockin' AND COALESCE(w.settle_mode,'after_inbound')<>'field_first'`
		case "await_field_settle":
			where += ` AND w.status='weighed' AND COALESCE(w.settle_mode,'')='field_first' AND NOT ` + settlePaidExists
		case "field_settled_await_gate":
			where += ` AND w.status='weighed' AND COALESCE(w.settle_mode,'')='field_first' AND ` + settlePaidExists
		case "await_warehouse":
			where += ` AND w.status='weighed' AND COALESCE(w.receive_kind,'')='stockin'`
		case "returned", "returned_by_warehouse":
			where += ` AND w.status='returned'`
		case "await_stockin":
			where += ` AND w.status='gate_accepted'`
		case "await_finance":
			where += ` AND w.status IN ('stocked','posted') AND COALESCE(w.receive_kind,'')='gate' AND NOT ` + settlePaidExists
		case "settled":
			where += ` AND ` + settlePaidExists
		case "stocked_done":
			where += ` AND w.status IN ('stocked','posted') AND COALESCE(w.receive_kind,'')='stockin'`
		}
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		where += ` AND (w.doc_no LIKE ? OR COALESCE(w.batch_no,'') LIKE ? OR COALESCE(w.trace_code,'') LIKE ?
			OR COALESCE(w.party_name,'') LIKE ? OR COALESCE(w.party_mobile,'') LIKE ?
			OR COALESCE(sup.name,'') LIKE ? OR COALESCE(sup.mobile,'') LIKE ? OR COALESCE(f.name,'') LIKE ? OR COALESCE(f.mobile,'') LIKE ?)`
		args = append(args, like, like, like, like, like, like, like, like, like)
	}
	join := ` FROM pur_weigh_ticket w
		LEFT JOIN pur_supplier sup ON sup.id = COALESCE(NULLIF(w.supplier_id,0), w.farmer_id)
		LEFT JOIN pur_farmer f ON f.id=w.farmer_id
		LEFT JOIN prd_product p ON p.id=w.product_id `
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1)`+join+where, args...).Scan(&total)
	qargs := append(append([]interface{}{}, args...), pageSize, (pageNum-1)*pageSize)
	nameExpr := `COALESCE(NULLIF(TRIM(sup.name),''), NULLIF(TRIM(f.name),''), NULLIF(TRIM(w.party_name),''), '')`
	s.ensureFinanceCashColumns()
	rows, err := s.DB.Query(`SELECT w.id, w.doc_no, COALESCE(w.farmer_id,0), COALESCE(w.supplier_id,0), `+nameExpr+`, w.channel, w.product_id,
		w.variety, w.gross_weight, w.deduct_rate, w.deduct_weight, w.net_weight, w.qc_result, w.status,
		COALESCE(w.trace_code,''), COALESCE(w.origin,''), w.biz_date, COALESCE(w.source_type,'self'),
		COALESCE(w.image_url,''), COALESCE(w.board_code,''), w.created_at,
		COALESCE(w.receive_kind,''), COALESCE(w.batch_no,''), COALESCE(w.unit_price,0), COALESCE(w.settle_amount,0),
		COALESCE(w.bag_qty,0), COALESCE(w.cold_store_type,''), COALESCE(w.party_name,''), COALESCE(w.party_mobile,''),
		COALESCE(w.settle_mode,'after_inbound'),
		COALESCE(p.name,''),
		COALESCE((SELECT s.status FROM pur_farmer_settlement s WHERE s.weigh_ticket_id=w.id AND COALESCE(s.status,'')!='void' ORDER BY s.id DESC LIMIT 1),''),
		COALESCE((SELECT s.id FROM pur_farmer_settlement s WHERE s.weigh_ticket_id=w.id AND COALESCE(s.status,'')!='void' ORDER BY s.id DESC LIMIT 1),0),
		COALESCE((SELECT s.doc_no FROM pur_farmer_settlement s WHERE s.weigh_ticket_id=w.id AND COALESCE(s.status,'')!='void' ORDER BY s.id DESC LIMIT 1),''),
		COALESCE((SELECT COALESCE(NULLIF(e.name,''), u.login_name, '')
			FROM wf_ticket t
			LEFT JOIN iam_user u ON u.id=t.current_assignee_user_id
			LEFT JOIN hr_employee e ON e.id=u.employee_id
			WHERE t.biz_type='weigh_ticket' AND t.biz_id=w.id AND t.status IN ('open','in_progress')
			ORDER BY t.id DESC LIMIT 1),'')
		`+join+where+` ORDER BY w.id DESC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var id, farmerID, supplierID, productID, settleID int64
		var docNo, farmerName, channel, variety, qc, status, trace, origin, bizDate, source, image, box, created string
		var kind, batch, cold, partyName, partyMobile, settleMode, productName, settleStatus, settleDoc, assigneeName string
		var gross, deductRate, deductWeight, net, unitPrice, settle, bagQty float64
		_ = rows.Scan(&id, &docNo, &farmerID, &supplierID, &farmerName, &channel, &productID, &variety, &gross, &deductRate,
			&deductWeight, &net, &qc, &status, &trace, &origin, &bizDate, &source, &image, &box, &created,
			&kind, &batch, &unitPrice, &settle, &bagQty, &cold, &partyName, &partyMobile, &settleMode, &productName,
			&settleStatus, &settleID, &settleDoc, &assigneeName)
		if supplierID == 0 {
			supplierID = farmerID
		}
		if settleMode == "" {
			settleMode = "after_inbound"
		}
		phase := weighProcessPhase(kind, status, settleStatus, settleMode)
		row := gin.H{
			"id": id, "doc_no": docNo, "farmer_id": farmerID, "supplier_id": supplierID, "farmer_name": farmerName, "channel": channel,
			"product_id": productID, "product_name": productName, "variety": variety,
			"gross_weight": gross, "deduct_rate": deductRate, "deduct_weight": deductWeight, "net_weight": net,
			"qc_result": qc, "status": status, "trace_code": trace, "origin": origin, "biz_date": bizDate,
			"source_type": source, "image_url": image, "board_code": box, "created_at": created,
			"receive_kind": kind, "batch_no": batch, "unit_price": unitPrice, "settle_amount": settle,
			"bag_qty": bagQty, "cold_store_type": cold, "party_name": partyName, "party_mobile": partyMobile,
			"settle_mode":       settleMode,
			"settlement_status": settleStatus, "settlement_id": settleID, "settlement_doc_no": settleDoc,
			"process_phase": phase, "current_assignee_name": assigneeName,
			"date_from": dateFrom, "date_to": dateTo,
		}
		if claimsIsWarehouseOnly(middleware.Claims(c)) {
			row = maskWeighTicketForWarehouse(row)
		}
		list = append(list, row)
	}
	api.PageOK(c, list, total, pageNum, pageSize)
	return true
}

// weighProcessPhase maps ticket+settlement into a UI-facing phase code.
// settleMode: after_inbound（默认）| field_first（先结后入）。
func weighProcessPhase(kind, status, settleStatus, settleMode string) string {
	st := strings.ToLower(strings.TrimSpace(status))
	kind = strings.ToLower(strings.TrimSpace(kind))
	settleStatus = strings.ToLower(strings.TrimSpace(settleStatus))
	settleMode = strings.ToLower(strings.TrimSpace(settleMode))
	if settleMode == "" {
		settleMode = "after_inbound"
	}
	paid := settleStatus == "settle_paid" || settleStatus == "paid"
	switch st {
	case "weighed":
		if kind == "stockin" {
			return "await_warehouse"
		}
		if settleMode == "field_first" {
			if paid {
				return "field_settled_await_gate"
			}
			return "await_field_settle"
		}
		return "await_gate"
	case "returned":
		return "returned_by_warehouse"
	case "gate_accepted":
		// 已付也不标终态 settled，避免掩盖「仍待分板入库」
		return "await_stockin"
	case "stocked", "posted":
		if kind == "gate" {
			if paid {
				return "settled"
			}
			return "await_finance"
		}
		return "stocked_done"
	case "pending_confirm", "draft", "qc_pass", "qc_pending":
		return "pending_bind"
	default:
		return st
	}
}

// gateWeighPhoto is one of the three required inbound photos.
type gateWeighPhoto struct {
	Key          string
	EvidenceType string
	URL          string
}

func photoMapString(m map[string]interface{}, keys ...string) string {
	for _, k := range keys {
		if u := strings.TrimSpace(strOr(m[k])); u != "" {
			return u
		}
	}
	return ""
}

func orderedImageURLs(body map[string]interface{}) []string {
	out := []string{}
	if arr, ok := body["image_urls"].([]interface{}); ok {
		for _, v := range arr {
			u := strings.TrimSpace(fmt.Sprint(v))
			if u != "" && u != "<nil>" {
				out = append(out, u)
			}
		}
	}
	if len(out) == 0 {
		if u := strings.TrimSpace(strOr(body["image_url"])); u != "" {
			out = append(out, u)
		}
	}
	return out
}

// parseGateWeighPhotos 入厂三张：材料过磅、磅显特写、近距离。
// App 传 photos 对象；管理端补单仍可只传 image_url(s)。
func parseGateWeighPhotos(body map[string]interface{}) ([]gateWeighPhoto, string) {
	byKey := map[string]string{}
	_, hasPhotosObj := body["photos"].(map[string]interface{})
	if raw, ok := body["photos"].(map[string]interface{}); ok {
		byKey["material"] = photoMapString(raw, "material", "weigh_material", "material_photo")
		byKey["scale_display"] = photoMapString(raw, "scale_display", "scale", "ocr", "ocr_scale")
		byKey["closeup"] = photoMapString(raw, "closeup", "site_photo", "near")
	}
	ordered := orderedImageURLs(body)
	fill := []string{"material", "scale_display", "closeup"}
	for i, k := range fill {
		if byKey[k] == "" && i < len(ordered) {
			byKey[k] = ordered[i]
		}
	}
	complete := byKey["material"] != "" && byKey["scale_display"] != "" && byKey["closeup"] != ""
	if complete {
		slots := []gateWeighPhoto{
			{Key: "material", EvidenceType: "weigh_material", URL: byKey["material"]},
			{Key: "scale_display", EvidenceType: "scale_display", URL: byKey["scale_display"]},
			{Key: "closeup", EvidenceType: "site_photo", URL: byKey["closeup"]},
		}
		for _, p := range slots {
			if !isValidSitePhotoURL(p.URL) {
				return nil, "EVIDENCE_INVALID:" + p.Key
			}
		}
		return slots, ""
	}
	if hasPhotosObj {
		for _, k := range fill {
			if byKey[k] == "" {
				return nil, "EVIDENCE_INCOMPLETE:" + k
			}
		}
	}
	urls := collectImageURLs(body)
	if len(urls) == 0 {
		return nil, "EVIDENCE_INCOMPLETE:site_photo"
	}
	out := make([]gateWeighPhoto, 0, len(urls))
	for _, u := range urls {
		if !isValidSitePhotoURL(u) {
			return nil, "EVIDENCE_INVALID:site_photo"
		}
		out = append(out, gateWeighPhoto{Key: "closeup", EvidenceType: "site_photo", URL: u})
	}
	return out, ""
}

func (s *Services) createWeighTicket(c *gin.Context) bool {
	s.ensureSupplierKYCColumns()
	body := bindBody(c)
	kind := strings.ToLower(strings.TrimSpace(strOr(body["receive_kind"])))
	if kind == "stockin" {
		api.FailJSON(c, "USE_WAREHOUSE_BOX_STOCKIN")
		return true
	}
	if kind != "gate" {
		api.FailJSON(c, "RECEIVE_KIND_REQUIRED")
		return true
	}
	batchNo := strings.ToUpper(strings.TrimSpace(strOr(body["batch_no"])))
	if batchNo == "" {
		api.FailJSON(c, "BATCH_NO_REQUIRED")
		return true
	}
	if ok, errCode := s.validateTraceBatchCode(batchNo, 0); !ok {
		api.FailJSON(c, errCode)
		return true
	}
	s.expireStaleTraceBatchReservations()
	var st string
	var reservedBy int64
	_ = s.DB.QueryRow(`SELECT status, COALESCE(reserved_by,0) FROM pur_trace_batch_code WHERE code=?`, batchNo).Scan(&st, &reservedBy)
	if st == "ended" {
		api.FailJSON(c, "BATCH_CODE_ENDED")
		return true
	}
	if st == "reserved" {
		var uid int64
		if cl := middleware.Claims(c); cl != nil {
			uid = cl.UserID
		}
		if reservedBy > 0 && uid > 0 && reservedBy != uid {
			api.FailJSON(c, "BATCH_CODE_RESERVED")
			return true
		}
	}
	photos, photoErr := parseGateWeighPhotos(body)
	if photoErr != "" {
		api.FailJSON(c, photoErr)
		return true
	}
	imgs := make([]string, 0, len(photos))
	imageURL := ""
	for _, p := range photos {
		imgs = append(imgs, p.URL)
		if p.Key == "closeup" || imageURL == "" {
			imageURL = p.URL
		}
	}

	arrivalID, _ := asInt64(body["arrival_id"])
	var farmerID int64
	var grade, origin, sourceType, channel, variety, bizDate string
	partyName := strOr(body["party_name"])
	partyMobile := strOr(body["party_mobile"])

	if arrivalID > 0 {
		var status, qc string
		err := s.DB.QueryRow(`SELECT farmer_id, status, COALESCE(qc_result,''), COALESCE(grade,''), COALESCE(origin,''),
			source_type, channel, COALESCE(variety,''), biz_date FROM pur_inbound_arrival WHERE id=? AND COALESCE(is_deleted,0)=0`, arrivalID).
			Scan(&farmerID, &status, &qc, &grade, &origin, &sourceType, &channel, &variety, &bizDate)
		if err != nil {
			api.FailJSON(c, "ARRIVAL_NOT_FOUND")
			return true
		}
		if status != "qc_pass" || qc != "pass" {
			api.FailJSON(c, "QC_REQUIRED")
			return true
		}
		if grade == "" {
			api.FailJSON(c, "GRADE_REQUIRED")
			return true
		}
		if farmerID > 0 {
			body["farmer_id"] = farmerID
		}
	} else {
		grade = strings.ToUpper(strOrDef(body["grade"], "A"))
		origin = strOr(body["origin"])
		sourceType = strOrDef(body["source_type"], "self")
		channel = strOrDef(body["channel"], "internal")
		variety = strOrDef(body["variety"], "鲜木薯")
		bizDate = strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
	}

	supplierID, linkedFarmerID, resErr := s.resolveWeighSupplierID(body, partyName, partyMobile, origin)
	if resErr != nil {
		msg := resErr.Error()
		if msg == "SUPPLIER_NOT_FOUND" || msg == "name required" {
			if strings.TrimSpace(partyName) == "" {
				api.FailJSON(c, "PARTY_REQUIRED")
				return true
			}
			api.FailJSON(c, "SUPPLIER_CREATE_FAILED")
			return true
		}
		api.FailJSON(c, "SUPPLIER_CREATE_FAILED")
		return true
	}
	if supplierID <= 0 {
		if strings.TrimSpace(partyName) == "" {
			api.FailJSON(c, "PARTY_REQUIRED")
			return true
		}
		api.FailJSON(c, "SUPPLIER_CREATE_FAILED")
		return true
	}
	farmerID = linkedFarmerID
	{
		var sName, sOrigin, sMobile string
		_ = s.DB.QueryRow(`SELECT name, COALESCE(origin,''), COALESCE(mobile,'') FROM pur_supplier WHERE id=? AND COALESCE(is_deleted,0)=0`, supplierID).
			Scan(&sName, &sOrigin, &sMobile)
		if origin == "" {
			origin = sOrigin
		}
		if partyName == "" {
			partyName = sName
		}
		if partyMobile == "" {
			partyMobile = sMobile
		}
	}
	// 本单有产地则记入供应商关联地址，下次下拉可选；允许无产地
	if strings.TrimSpace(origin) != "" {
		s.rememberSupplierOriginAddr(supplierID, origin)
	}
	_ = supplierID
	if channel != "external" && channel != "internal" {
		channel = "internal"
	}
	productID, _ := asInt64(body["product_id"])
	if productID <= 0 {
		productID = 1
	}
	if variety == "" {
		variety = strOrDef(body["variety"], "鲜木薯")
	}
	s.resolveWeighVariety(body, &variety, &productID)
	if productID <= 0 {
		productID = 1
	}
	// 过站中：强制同农户同产品；请求不一致则拒，空则回填首单锁定值
	if isTraceBatchInProgress(st) {
		var lockFarmer, lockSupplier, lockProduct int64
		var lockVariety string
		_ = s.DB.QueryRow(`SELECT COALESCE(farmer_id,0), COALESCE(supplier_id,0), COALESCE(product_id,0), COALESCE(variety,'')
			FROM pur_trace_batch_code WHERE code=?`, batchNo).Scan(&lockFarmer, &lockSupplier, &lockProduct, &lockVariety)
		if lockSupplier > 0 {
			if supplierID > 0 && supplierID != lockSupplier {
				api.FailJSON(c, "TRACE_SUPPLIER_LOCKED")
				return true
			}
			if partyName == "" {
				_ = s.DB.QueryRow(`SELECT COALESCE(name,'') FROM pur_supplier WHERE id=?`, lockSupplier).Scan(&partyName)
			}
		} else if lockFarmer > 0 {
			if farmerID > 0 && farmerID != lockFarmer {
				api.FailJSON(c, "TRACE_FARMER_LOCKED")
				return true
			}
			farmerID = lockFarmer
			if partyName == "" {
				_ = s.DB.QueryRow(`SELECT COALESCE(name,'') FROM pur_farmer WHERE id=?`, lockFarmer).Scan(&partyName)
			}
		}
		if lockProduct > 0 {
			if bodyPID, ok := asInt64(body["product_id"]); ok && bodyPID > 0 && bodyPID != lockProduct {
				api.FailJSON(c, "TRACE_PRODUCT_LOCKED")
				return true
			}
			productID = lockProduct
		}
		if lockVariety != "" {
			if bodyVar := strings.TrimSpace(strOr(body["variety"])); bodyVar != "" && !strings.EqualFold(bodyVar, lockVariety) {
				api.FailJSON(c, "TRACE_PRODUCT_LOCKED")
				return true
			}
			variety = lockVariety
		}
	}
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	EnsureWeighConsistencySchema(s.DB)
	idemKey := strings.TrimSpace(strOr(body["idempotency_key"]))
	if exist := s.findOpenWeighByIdempotency(idemKey); exist > 0 {
		api.OK(c, s.loadWeighTicket(exist))
		return true
	}
	if exist := s.findOpenWeighDuplicate(bizDate, supplierID, batchNo, kind); exist > 0 {
		api.OK(c, s.loadWeighTicket(exist))
		return true
	}

	var gross, deductRate, deductWeight, net, unitPrice, settle, bagQty float64
	var coldStore string
	var warehouseID int64
	freight, loading, weighFee, passRate, reject, plate, recvAddr := feeFieldsFromBody(body)

	if kind == "gate" {
		if bizDate == "" {
			api.FailJSON(c, "BIZ_DATE_REQUIRED")
			return true
		}
		gross, _ = asFloat(body["gross_weight"])
		if gross <= 0 {
			api.FailJSON(c, "GROSS_WEIGHT_REQUIRED")
			return true
		}
		deductRate, hasRate := asFloat(body["deduct_rate"])
		deductWeight, hasDeduct := asFloat(body["deduct_weight"])
		overrideNet, hasOverride := asFloat(body["net_weight"])
		deductRate, deductWeight, net = calcGateNetWeight(gross, deductRate, deductWeight, reject, overrideNet, hasRate && deductRate > 0, hasDeduct && deductWeight > 0, hasOverride && overrideNet > 0)
		unitPrice, _ = asFloat(body["unit_price"])
		_, settle = settleAmount(net, unitPrice, freight, loading, weighFee)
		if sa, ok := asFloat(body["settle_amount"]); ok && sa > 0 {
			settle = sa
		}
		// 鲜木薯→保鲜库；半成品→半成品库；成品→成品库（可显式传 cold_store_type）
		coldStore = strings.ToLower(strOr(body["cold_store_type"]))
		if coldStore == "" {
			coldStore = inferColdStoreFromVariety(variety)
		}
		warehouseID = ColdStoreWarehouse(coldStore)
		if wid, ok := asInt64(body["warehouse_id"]); ok && wid > 0 {
			warehouseID = wid
		}
	} else {
		net, _ = asFloat(body["net_weight"])
		if net <= 0 {
			if g, ok := asFloat(body["gross_weight"]); ok && g > 0 {
				net = g
				gross = g
			}
		} else {
			gross = net
		}
		if net <= 0 {
			api.FailJSON(c, "NET_WEIGHT_REQUIRED")
			return true
		}
		bagQty, _ = asFloat(body["bag_qty"])
		coldStore = strings.ToLower(strOr(body["cold_store_type"]))
		if coldStore != "fresh" && coldStore != "semi" && coldStore != "fg" {
			api.FailJSON(c, "COLD_STORE_TYPE_REQUIRED")
			return true
		}
		warehouseID = ColdStoreWarehouse(coldStore)
		if wid, ok := asInt64(body["warehouse_id"]); ok && wid > 0 {
			warehouseID = wid
		}
	}

	ocrDraft := "{}"
	if body["ocr_draft"] != nil {
		b, _ := json.Marshal(body["ocr_draft"])
		ocrDraft = string(b)
	} else if draftJSON := strOr(body["ocr_draft_json"]); draftJSON != "" {
		ocrDraft = draftJSON
	}
	template := strOrDef(body["ticket_template"], channel)
	docNo := fmt.Sprintf("WT%d", time.Now().UnixNano())
	qcResult := ""
	status := "draft"
	if arrivalID > 0 || kind == "gate" || kind == "stockin" {
		// 现场入厂/入库：批号池码即溯源码，建单后立即绑定生效（无「待出码」中间态）
		qcResult = "pass"
		status = "pending_confirm" // 插入后立刻 bind；失败则整单回滚语义由后续删除保证
	}
	settleMode := strings.ToLower(strings.TrimSpace(strOr(body["settle_mode"])))
	if settleMode == "field_first" {
		if kind != "gate" {
			api.FailJSON(c, "SETTLE_MODE_GATE_ONLY")
			return true
		}
	} else {
		settleMode = "after_inbound"
	}
	s.ensureFinanceCashColumns()
	res, err := s.DB.Exec(`INSERT INTO pur_weigh_ticket(doc_no, farmer_id, supplier_id, channel, ticket_template, product_id, variety,
		gross_weight, deduct_rate, deduct_weight, net_weight, qc_result, status, trace_code, origin, biz_date,
		source_type, image_url, remark, arrival_id, grade, ocr_draft_json, batch_no,
		plate_no, receive_address, pass_rate, reject_weight, freight_fee, loading_fee, weigh_fee,
		receive_kind, unit_price, settle_amount, bag_qty, cold_store_type, party_name, party_mobile, warehouse_id, settle_mode)
		VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		docNo, nullIf0(farmerID), nullIf0(supplierID), channel, template, productID, variety, gross, deductRate, deductWeight, net,
		qcResult, status, "",
		origin, bizDate, sourceType, imageURL, strOr(body["remark"]), nullIf0(arrivalID), grade, ocrDraft, batchNo,
		plate, recvAddr, passRate, reject, freight, loading, weighFee,
		kind, unitPrice, settle, bagQty, coldStore, partyName, partyMobile, nullIf0(warehouseID), settleMode)
	if err != nil {
		// fallback without supplier_id / settle_mode column
		res, err = s.DB.Exec(`INSERT INTO pur_weigh_ticket(doc_no, farmer_id, channel, ticket_template, product_id, variety,
			gross_weight, deduct_rate, deduct_weight, net_weight, qc_result, status, trace_code, origin, biz_date,
			source_type, image_url, remark, arrival_id, grade, ocr_draft_json, batch_no,
			plate_no, receive_address, pass_rate, reject_weight, freight_fee, loading_fee, weigh_fee,
			receive_kind, unit_price, settle_amount, bag_qty, cold_store_type, party_name, party_mobile, warehouse_id)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
			docNo, nullIf0(farmerID), channel, template, productID, variety, gross, deductRate, deductWeight, net,
			qcResult, status, "",
			origin, bizDate, sourceType, imageURL, strOr(body["remark"]), nullIf0(arrivalID), grade, ocrDraft, batchNo,
			plate, recvAddr, passRate, reject, freight, loading, weighFee,
			kind, unitPrice, settle, bagQty, coldStore, partyName, partyMobile, nullIf0(warehouseID))
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		if settleMode == "field_first" {
			_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET settle_mode=? WHERE id=(SELECT id FROM pur_weigh_ticket WHERE doc_no=? ORDER BY id DESC LIMIT 1)`, settleMode, docNo)
		}
	}
	id, _ := res.LastInsertId()
	if id > 0 && idemKey != "" {
		_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET idempotency_key=? WHERE id=?`, idemKey, id)
	}
	// Gate occupies batch pool; stockin reuses the gate-bound code (no second occupy).
	if kind == "gate" {
		var occupyUID int64
		if cl := middleware.Claims(c); cl != nil {
			occupyUID = cl.UserID
		}
		if err := s.occupyTraceBatchCode(batchNo, id, occupyUID, supplierID, farmerID, productID, variety); err != nil {
			s.abortWeighCreate(id)
			api.FailJSON(c, err.Error())
			return true
		}
	}
	for _, p := range photos {
		_, _ = s.addEvidence(c, "weigh_ticket", id, p.EvidenceType, p.URL, gin.H{"slot": p.Key})
	}
	s.writeAuditCtx(c, "weigh_ticket", id, "create", "weigh_draft", nil, gin.H{"net_weight": net, "receive_kind": kind, "batch_no": batchNo})

	// 同步协作工单，便于采购员在「我发起的」看到刚提交的单
	channelLabel := "厂内秤"
	if channel == "external" {
		channelLabel = "外磅单"
	}
	coldLabel := coldStore
	switch coldStore {
	case "fresh":
		coldLabel = "保鲜库"
	case "semi":
		coldLabel = "半成品库"
	case "fg":
		coldLabel = "成品库"
	}
	ticketPayload := map[string]interface{}{
		"batch_no": batchNo, "party_name": partyName, "party_mobile": partyMobile, "origin": origin,
		"variety": variety, "channel": channelLabel, "gross_weight": gross, "deduct_rate": deductRate * 100,
		"reject_weight": reject, "unit_price": unitPrice, "plate_no": plate, "receive_address": recvAddr,
		"freight_fee": freight, "loading_fee": loading, "weigh_fee": weighFee, "grade": grade,
		"net_weight": net, "bag_qty": bagQty, "cold_store_type": coldLabel, "remark": strOr(body["remark"]),
		"doc_no": docNo, "receive_kind": kind, "image_url": imageURL, "image_urls": imgs, "verify_images": imgs,
	}
	photoByKey := gin.H{}
	for _, p := range photos {
		photoByKey[p.Key] = p.URL
	}
	if strOr(photoByKey["material"]) != "" && strOr(photoByKey["scale_display"]) != "" {
		ticketPayload["photos"] = photoByKey
	}
	nextRole, _ := s.nextRoleAfterAction(kind, "submit", strOr(body["next_role"]), strOr(body["next_node_id"]))
	nextAssignee, _ := asInt64(body["next_assignee_user_id"])
	cl := middleware.Claims(c)
	if cl != nil && nextAssignee > 0 && nextAssignee == cl.UserID {
		s.abortWeighCreate(id)
		api.FailJSON(c, "SELF_ASSIGN_FORBIDDEN")
		return true
	}
	ticketID := s.spawnWeighCollabTicketWithRole(c, kind, id, docNo, ticketPayload, nextRole, nextAssignee)
	if ticketID <= 0 {
		s.abortWeighCreate(id)
		// spawn 失败多数是无可用下一处理人（含仅剩自己）
		api.FailJSON(c, "NO_ASSIGNEE_AVAILABLE")
		return true
	}

	out := s.loadWeighTicket(id)
	out["ticket_id"] = ticketID
	out["ticket"] = s.loadTicket(ticketID)

	// 扫码批号即溯源码：建单同请求绑定农户/本单并推仓管（activate 默认开启；显式 false 可仅建草稿）
	activate := true
	if v, ok := body["activate"]; ok {
		activate = asBool(v)
	}
	if activate {
		if code := s.ensureWeighIssued(c, id, body); code != "" {
			if ticketID > 0 {
				_, _ = s.DB.Exec(`UPDATE wf_ticket SET status='cancelled', updated_at=NOW() WHERE id=?`, ticketID)
			}
			s.abortWeighCreate(id)
			api.FailJSON(c, code)
			return true
		}
		out = s.loadWeighTicket(id)
		out["ticket_id"] = ticketID
		out["ticket"] = s.loadTicket(ticketID)
		out["label"] = s.buildLabel(out)
		s.notifyWeighConfirmed(c, id, out)
		// 先结后入：出码成功后立刻生成待结清结算单
		if settleMode == "field_first" {
			sid, bd, errMsg := s.ensureGateSettlement(id, out, nil)
			if errMsg != "" {
				api.FailJSON(c, errMsg)
				return true
			}
			if sid > 0 {
				out["settlement_id"] = sid
				out["settle_breakdown"] = bd
				out["settlement_status"] = "settle_pending"
				if bd != nil {
					if dn := strOr(bd["doc_no"]); dn != "" {
						out["settlement_doc_no"] = dn
					}
					if amt := asFloatOr0(bd["amount"]); amt > 0 {
						out["settlement_amount"] = amt
					}
				}
				s.patchWeighTicketPayload(id, map[string]interface{}{
					"settlement_id": sid, "settle_breakdown": bd, "settle_mode": settleMode,
				})
				s.attachWeighProcessTrail(out, id)
			}
		}
	}

	api.OK(c, out)
	return true
}

func (s *Services) notifyWeighConfirmed(c *gin.Context, id int64, out gin.H) {
	if s.Notify == nil {
		return
	}
	// 退回后再推：清掉旧待办，避免 dedupe 挡住新任务
	_, _ = s.DB.Exec(`DELETE FROM wf_task WHERE biz_type='weigh_ticket' AND biz_id=? AND (
		event_key IN ('purchase.weigh_confirmed','purchase.weigh_returned')
		OR (event_key='purchase.await_stockin' AND to_role='warehouse')
	)`, id)
	s.Notify.NotifyNext(c, notify.Event{
		Key: "purchase.weigh_confirmed", BizType: "weigh_ticket", BizID: id,
		DocNo: strOr(out["doc_no"]), TraceCode: strOr(out["trace_code"]),
		FromRole: "purchase", ToRoles: []string{"warehouse"}, CreateTask: true,
		Payload: gin.H{
			"net_weight": out["net_weight"], "batch_no": out["batch_no"], "biz_date": out["biz_date"],
			"variety": out["variety"], "product_name": out["product_name"], "plate_no": out["plate_no"],
			"reject_weight": out["reject_weight"], "gross_weight": out["gross_weight"],
			"deduct_weight": out["deduct_weight"], "trace_code": out["trace_code"],
			"cold_store_type": out["cold_store_type"], "receive_kind": out["receive_kind"],
			"status": "weighed", "weigh_ticket_id": id,
			"image_url": out["image_url"], "verify_images": func() []string {
				urls, _ := s.collectWeighVerifyMedia(id, strOr(out["image_url"]))
				return urls
			}(),
		},
	})
}

// notifyWarehouseAwaitStockin 入厂接收后按溯源码合并仓管「待入库」待办。
func (s *Services) notifyWarehouseAwaitStockin(c *gin.Context, id int64, m gin.H) {
	s.upsertWarehouseAwaitStockin(c, id, m)
}

func (s *Services) updateWeighTicket(c *gin.Context) bool {
	id := paramID(c)
	var status, curBatch string
	if err := s.DB.QueryRow(`SELECT status, COALESCE(batch_no,'') FROM pur_weigh_ticket WHERE id=?`, id).Scan(&status, &curBatch); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status != "draft" && status != "returned" {
		api.FailJSON(c, "ONLY_DRAFT_EDITABLE")
		return true
	}
	body := bindBody(c)
	if bn := strings.ToUpper(strings.TrimSpace(strOr(body["batch_no"]))); bn != "" && bn != strings.ToUpper(curBatch) {
		api.FailJSON(c, "BATCH_NO_LOCKED")
		return true
	}
	gross, _ := asFloat(body["gross_weight"])
	deductRate, _ := asFloat(body["deduct_rate"])
	deductWeight, _ := asFloat(body["deduct_weight"])
	if deductRate > 1 {
		deductRate = deductRate / 100
	}
	rejectW := asFloatOr0(body["reject_weight"])
	if deductRate > 0 && gross > 0 {
		deductWeight = gross * deductRate
	}
	net := gross - deductWeight - rejectW
	if n, ok := asFloat(body["net_weight"]); ok && n > 0 {
		net = n
	}
	unitPrice := asFloatOr0(body["unit_price"])
	freight, loading, weighFee, passRate, reject, plate, recvAddr := feeFieldsFromBody(body)
	_, settle := settleAmount(net, unitPrice, freight, loading, weighFee)
	if sa, ok := asFloat(body["settle_amount"]); ok && sa > 0 {
		settle = sa
	}
	bagQty := asFloatOr0(body["bag_qty"])
	cold := strOr(body["cold_store_type"])
	imgs := collectImageURLs(body)
	imageURL := strOr(body["image_url"])
	if len(imgs) > 0 {
		for _, u := range imgs {
			if !isValidSitePhotoURL(u) {
				api.FailJSON(c, "EVIDENCE_INVALID:site_photo")
				return true
			}
		}
		imageURL = imgs[0]
	}
	_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET gross_weight=COALESCE(NULLIF(?,0),gross_weight),
		deduct_rate=?, deduct_weight=?, net_weight=?, variety=COALESCE(NULLIF(?,''),variety),
		image_url=COALESCE(NULLIF(?,''),image_url), remark=COALESCE(NULLIF(?,''),remark),
		plate_no=COALESCE(NULLIF(?,''),plate_no), receive_address=COALESCE(NULLIF(?,''),receive_address),
		pass_rate=COALESCE(NULLIF(?,0),pass_rate), reject_weight=COALESCE(NULLIF(?,0),reject_weight),
		freight_fee=COALESCE(NULLIF(?,0),freight_fee), loading_fee=COALESCE(NULLIF(?,0),loading_fee),
		weigh_fee=COALESCE(NULLIF(?,0),weigh_fee),
		unit_price=COALESCE(NULLIF(?,0),unit_price), settle_amount=COALESCE(NULLIF(?,0),settle_amount),
		bag_qty=COALESCE(NULLIF(?,0),bag_qty), cold_store_type=COALESCE(NULLIF(?,''),cold_store_type),
		party_name=COALESCE(NULLIF(?,''),party_name), party_mobile=COALESCE(NULLIF(?,''),party_mobile),
		origin=COALESCE(NULLIF(?,''),origin),
		updated_at=NOW() WHERE id=?`,
		gross, deductRate, deductWeight, net, strOr(body["variety"]), imageURL, strOr(body["remark"]),
		plate, recvAddr, passRate, reject, freight, loading, weighFee,
		unitPrice, settle, bagQty, cold, strOr(body["party_name"]), strOr(body["party_mobile"]),
		strOr(body["origin"]), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	if len(imgs) > 0 {
		_, _ = s.DB.Exec(`UPDATE biz_evidence SET voided_at=NOW() WHERE biz_type='weigh_ticket' AND biz_id=? AND evidence_type='site_photo' AND COALESCE(voided_at,'')=''`, id)
		for _, u := range imgs {
			_, _ = s.addEvidence(c, "weigh_ticket", id, "site_photo", u, nil)
		}
	}
	api.OK(c, s.loadWeighTicket(id))
	return true
}

func (s *Services) qcWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "qc", "purchase", "质检", "质检员") {
		return true
	}
	id := paramID(c)
	body := bindBody(c)
	result := strings.ToLower(strOrDef(body["qc_result"], strOr(body["result"])))
	if result != "pass" && result != "fail" && result != "合格" && result != "不合格" {
		api.FailJSON(c, "QC_RESULT_REQUIRED")
		return true
	}
	if result == "合格" {
		result = "pass"
	}
	if result == "不合格" {
		result = "fail"
	}
	var status string
	if err := s.DB.QueryRow(`SELECT status FROM pur_weigh_ticket WHERE id=? AND COALESCE(is_deleted,0)=0`, id).Scan(&status); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	st := strings.ToLower(strings.TrimSpace(status))
	if st != "draft" && st != "qc_pending" && st != "pending_confirm" {
		api.FailJSON(c, "INVALID_STATUS")
		return true
	}

	cl := middleware.Claims(c)
	var tid, assignee int64
	_ = s.DB.QueryRow(`SELECT id, COALESCE(current_assignee_user_id,0) FROM wf_ticket
		WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, id).
		Scan(&tid, &assignee)
	if tid > 0 && cl != nil && !claimsIsSysAdmin(cl.Roles, cl.Permissions) {
		if assignee != cl.UserID {
			api.FailJSON(c, "PERM_DENIED")
			return true
		}
	}

	var nextUID int64
	var catID int64
	if tid > 0 {
		_ = s.DB.QueryRow(`SELECT COALESCE(category_id,0) FROM wf_ticket WHERE id=?`, tid).Scan(&catID)
	}
	if result == "pass" {
		grade := strings.ToUpper(strOr(body["grade"]))
		if grade == "" {
			api.FailJSON(c, "GRADE_REQUIRED")
			return true
		}
		if tid > 0 {
			var errCode string
			nextUID, errCode = s.resolveNextHandoffUser(catID, body)
			if errCode != "" {
				api.FailJSON(c, errCode)
				return true
			}
		}
		_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET grade=?, qc_result='pass', status='qc_pass',
			remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=?`, grade, strOr(body["remark"]), id)
	} else {
		_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET qc_result='fail', status='qc_fail',
			remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=?`, strOr(body["remark"]), id)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		if tid > 0 {
			fromUID := int64(0)
			if cl != nil {
				fromUID = cl.UserID
			}
			_, _ = s.DB.Exec(`UPDATE wf_ticket SET status='rejected', closed_at=NOW(), updated_at=NOW(), current_assignee_user_id=NULL WHERE id=?`, tid)
			s.appendTicketLog(tid, "qc_fail", fromUID, 0, strOr(body["remark"]))
		}
		out := s.loadWeighTicket(id)
		out["stocked_in"] = false
		s.writeAuditCtx(c, "weigh_ticket", id, "qc", "fail", nil, out)
		api.OK(c, out)
		return true
	}

	out := s.loadWeighTicket(id)
	out["stocked_in"] = false
	s.writeAuditCtx(c, "weigh_ticket", id, "qc", "pass", nil, out)
	if tid > 0 && nextUID > 0 {
		fromUID := int64(0)
		if cl != nil {
			fromUID = cl.UserID
		}
		_, _ = s.DB.Exec(`UPDATE wf_ticket SET current_assignee_user_id=?, status='in_progress', updated_at=NOW() WHERE id=?`, nextUID, tid)
		s.appendTicketLog(tid, "qc_pass", fromUID, nextUID, strOrDef(body["comment"], "qc_pass"))
		s.notifyTicketAssignee(c, tid, "workflow.ticket.assigned", strOr(out["doc_no"])+" 质检合格", nextUID, fromUID)
	}
	api.OK(c, out)
	return true
}

// applyVerifiedWeighStockIn 仓管核对相符后：入厂仅接收（无板码）；入库分板建板。already=true 表示幂等返回。
func (s *Services) applyVerifiedWeighStockIn(c *gin.Context, id int64, body map[string]interface{}) (out gin.H, errCode string, already bool) {
	verified := asBool(body["verified"]) || asBool(body["match_confirmed"])
	if !verified {
		return nil, "VERIFY_REQUIRED", false
	}
	s.ensureFinanceCashColumns()
	var status, qc, trace, receiveKind, settleMode string
	if err := s.DB.QueryRow(`SELECT status, COALESCE(qc_result,''), COALESCE(trace_code,''), COALESCE(receive_kind,''), COALESCE(settle_mode,'after_inbound') FROM pur_weigh_ticket WHERE id=?`, id).
		Scan(&status, &qc, &trace, &receiveKind, &settleMode); err != nil {
		return nil, "NOT_FOUND", false
	}
	kind := strings.ToLower(strings.TrimSpace(receiveKind))
	if kind != "stockin" {
		kind = "gate"
	}
	if status == "stocked" || (kind == "gate" && status == "gate_accepted") {
		return s.loadWeighTicket(id), "", true
	}
	if kind == "gate" && strings.EqualFold(settleMode, "field_first") {
		var settleSt string
		_ = s.DB.QueryRow(`SELECT COALESCE(status,'') FROM pur_farmer_settlement WHERE weigh_ticket_id=? AND COALESCE(status,'')!='void' ORDER BY id DESC LIMIT 1`, id).Scan(&settleSt)
		settleSt = strings.ToLower(settleSt)
		if settleSt != "settle_paid" && settleSt != "paid" {
			return nil, "FIELD_SETTLE_REQUIRED", false
		}
	}
	// 采购→仓管闭环：工单可能仍停在 pending_confirm，仓管确认时自动出码再入库
	if status != "weighed" || trace == "" {
		if code := s.ensureWeighIssued(c, id, body); code != "" {
			return nil, code, false
		}
		if err := s.DB.QueryRow(`SELECT status, COALESCE(qc_result,''), COALESCE(trace_code,''), COALESCE(receive_kind,'') FROM pur_weigh_ticket WHERE id=?`, id).
			Scan(&status, &qc, &trace, &receiveKind); err != nil {
			return nil, "NOT_FOUND", false
		}
		kind = strings.ToLower(strings.TrimSpace(receiveKind))
		if kind != "stockin" {
			kind = "gate"
		}
	}
	if status != "weighed" {
		return nil, "WEIGH_CONFIRM_REQUIRED", false
	}
	if qc != "pass" && qc != "" {
		return nil, "QC_PASS_REQUIRED", false
	}
	if trace == "" {
		return nil, "TRACE_CODE_REQUIRED", false
	}

	var inboundLoss float64
	var m gin.H
	auditAction := "stock_in"
	if kind == "gate" {
		auditAction = "gate_accept"
		m = s.loadWeighTicket(id)
		tx, err := s.DB.Begin()
		if err != nil {
			return nil, "DB_ERROR", false
		}
		if _, err = tx.Exec(`UPDATE pur_weigh_ticket SET status='gate_accepted', purchase_completed_at=NOW(), updated_at=NOW() WHERE id=?`, id); err != nil {
			_ = tx.Rollback()
			return nil, "DB_ERROR:" + err.Error(), false
		}
		_, _ = tx.Exec(`UPDATE pur_inbound_arrival SET status='gate_accepted', updated_at=NOW() WHERE id=(SELECT arrival_id FROM pur_weigh_ticket WHERE id=?)`, id)
		if s.farmerSettlePoint() == "gate" {
			if rec, ok := s.farmerReceiptFrom(id, m, nil); ok {
				if err = s.enqueueIntegration(tx, "farmer_receipt", rec.IdempotencyKey, rec); err != nil {
					_ = tx.Rollback()
					return nil, "SETTLEMENT_ERROR:" + err.Error(), false
				}
			}
		}
		if err = tx.Commit(); err != nil {
			return nil, "DB_ERROR:" + err.Error(), false
		}
	} else {
		ok, msg, loss := s.doWeighStockIn(id, body)
		if !ok {
			return nil, msg, false
		}
		inboundLoss = loss
		_, _ = s.DB.Exec(`UPDATE pur_weigh_ticket SET purchase_completed_at=NOW() WHERE id=?`, id)
		_, _ = s.DB.Exec(`UPDATE pur_inbound_arrival SET status='stocked', updated_at=NOW() WHERE id=(SELECT arrival_id FROM pur_weigh_ticket WHERE id=?)`, id)
	}

	m = s.loadWeighTicket(id)
	var settleID int64
	var breakdown gin.H
	settlePoint := s.farmerSettlePoint()
	if kind == "gate" && settlePoint == "gate" {
		sid, bd, errMsg := s.ensureGateSettlement(id, m, nil)
		if errMsg != "" {
			return nil, errMsg, false
		}
		settleID = sid
		breakdown = bd
		s.patchWeighTicketPayload(id, map[string]interface{}{
			"settlement_id": settleID, "settle_breakdown": breakdown,
		})
	}
	s.writeAuditCtx(c, "weigh_ticket", id, "warehouse_confirm", auditAction, nil, m)
	if cl := middleware.Claims(c); cl != nil {
		var tid int64
		_ = s.DB.QueryRow(`SELECT id FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, id).Scan(&tid)
		if tid > 0 {
			s.appendTicketLog(tid, "warehouse_confirm", cl.UserID, 0, auditAction)
		}
	}
	if kind == "gate" {
		s.closeInboundCollabOnGateAccept(c, id)
	} else if !asBool(body["skip_flow_advance"]) {
		if code := s.handoffWeighOpenTicket(c, id, "warehouse_confirm", body); code != "" {
			// 已入库但交办失败：仍返回成功库存结果，交办错误由调用方预检；此处仅尝试静默兼容旧客户端
			s.advanceWeighTicketAssignee(c, id, "warehouse_confirm", strOr(body["next_role"]), strOr(body["next_node_id"]))
		}
	}
	if s.Notify != nil {
		s.Notify.CompleteTask("weigh_ticket", id, "purchase.weigh_confirmed")
		if kind == "gate" {
			s.notifyWarehouseAwaitStockin(c, id, m)
			s.Notify.NotifyNext(c, notify.Event{
				Key: "purchase.gate_accepted", BizType: "weigh_ticket", BizID: id,
				DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
				FromRole: "warehouse", ToRoles: []string{"purchase"}, CreateTask: false,
				Title: "已入厂·待入库", Body: "仓管已确认入厂 " + strOr(m["doc_no"]) + "，待分板入库",
				Payload: gin.H{"trace_code": m["trace_code"], "status": "gate_accepted"},
			})
			// 入厂完成：始终知会财务（农户/重量/单价线索）；结算单按 settle_point 另行推送
			s.Notify.NotifyNext(c, notify.Event{
				Key: "purchase.gate_accepted", BizType: "weigh_ticket", BizID: id,
				DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
				FromRole: "warehouse", ToRoles: []string{"finance"}, CreateTask: settleID <= 0,
				Title: "入厂完成",
				Body: fmt.Sprintf("%s 农户 %s 净重 %.2f 单价 %v",
					m["doc_no"], strOr(m["farmer_name"]), asFloatOr0(m["net_weight"]), m["unit_price"]),
				Payload: gin.H{
					"farmer_id": m["farmer_id"], "farmer_name": m["farmer_name"],
					"net_weight": m["net_weight"], "unit_price": m["unit_price"],
					"trace_code": m["trace_code"], "doc_no": m["doc_no"],
					"settlement_id": settleID, "settle_breakdown": breakdown,
				},
			})
			if settleID > 0 {
				payload := gin.H{
					"net_weight": m["net_weight"], "doc_no": m["doc_no"], "trace_code": m["trace_code"],
					"farmer_id": m["farmer_id"], "farmer_name": m["farmer_name"], "unit_price": m["unit_price"],
					"settlement_id": settleID, "settle_breakdown": breakdown,
				}
				s.Notify.NotifyNext(c, notify.Event{
					Key: "purchase.gate_accepted", BizType: "weigh_ticket", BizID: id,
					DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
					FromRole: "warehouse", ToRoles: []string{"finance"}, CreateTask: true,
					Title: "待财务结算", Body: fmt.Sprintf("%s 入厂净重 %v 应付 %v", m["doc_no"], m["net_weight"], breakdown["amount"]),
					Payload: payload,
				})
			}
		} else {
			payload := gin.H{
				"board_code": m["board_code"], "net_weight": m["net_weight"], "doc_no": m["doc_no"],
				"inbound_loss_kg": inboundLoss,
			}
			s.Notify.NotifyNext(c, notify.Event{
				Key: "purchase.stocked", BizType: "weigh_ticket", BizID: id,
				DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
				FromRole: "warehouse", ToRoles: []string{"purchase"}, CreateTask: false,
				Title: "入库完成", Body: "仓管已确认入库 " + strOr(m["doc_no"]),
				Payload: payload,
			})
		}
	}
	out = s.loadWeighTicket(id)
	if settleID > 0 {
		out["settlement_id"] = settleID
		out["settle_breakdown"] = breakdown
	}
	if inboundLoss > 0 {
		out["inbound_loss_kg"] = inboundLoss
	}
	return out, "", false
}

func (s *Services) stockInWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "warehouse") {
		return true
	}
	if !s.requireMobileClient(c) {
		return true
	}
	id := paramID(c)
	s.takeOverWeighTicketForWarehouse(c, id)
	var curStatus string
	_ = s.DB.QueryRow(`SELECT COALESCE(status,'') FROM pur_weigh_ticket WHERE id=?`, id).Scan(&curStatus)
	st := strings.ToLower(strings.TrimSpace(curStatus))
	if st != "gate_accepted" && st != "stocked" {
		if !s.requireOpenTicketAssignee(c, "weigh_ticket", id) {
			return true
		}
	}
	body := bindBody(c)
	out, errCode, _ := s.applyVerifiedWeighStockIn(c, id, body)
	if errCode != "" {
		api.FailJSON(c, errCode)
		return true
	}
	api.OK(c, out)
	return true
}

// boxStockInWeighTicket 仓管扫溯源后对已入厂批次分批分板入库（不完结）。
func (s *Services) boxStockInWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "warehouse") {
		return true
	}
	if !s.requireMobileClient(c) {
		return true
	}
	id := paramID(c)
	s.takeOverWeighTicketForWarehouse(c, id)
	body := bindBody(c)

	var status, trace string
	if err := s.DB.QueryRow(`SELECT status, COALESCE(trace_code,'') FROM pur_weigh_ticket WHERE id=?`, id).
		Scan(&status, &trace); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status == "stocked" {
		out := s.loadWeighTicket(id)
		s.attachWeighBoxProgress(out, id)
		api.OK(c, out)
		return true
	}
	if status != "gate_accepted" {
		api.FailJSON(c, "GATE_ACCEPT_REQUIRED")
		return true
	}
	if strings.TrimSpace(trace) == "" {
		api.FailJSON(c, "TRACE_CODE_REQUIRED")
		return true
	}

	ok, msg, batchSum, boxCodes := s.doWeighStockInBatch(c, id, body, true)
	if !ok {
		api.FailJSON(c, msg)
		return true
	}

	m := s.loadWeighTicket(id)
	s.writeAuditCtx(c, "weigh_ticket", id, "box_stock_in", "box_stockin_batch", nil, m)
	if cl := middleware.Claims(c); cl != nil {
		var tid int64
		_ = s.DB.QueryRow(`SELECT id FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, id).Scan(&tid)
		if tid > 0 {
			s.appendTicketLog(tid, "box_stock_in", cl.UserID, 0, fmt.Sprintf("batch boxes=%d sum=%.2f", len(boxCodes), batchSum))
		}
	}

	out := s.loadWeighTicket(id)
	s.attachWeighBoxProgress(out, id)
	out["batch_box_codes"] = boxCodes
	out["batch_sum_kg"] = batchSum
	out["completed"] = false
	api.OK(c, out)
	return true
}

// completeBoxStockInWeighTicket 完成本批分板：记仓前损耗、标 stocked、推结算。
func (s *Services) completeBoxStockInWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "warehouse") {
		return true
	}
	if !s.requireMobileClient(c) {
		return true
	}
	id := paramID(c)
	s.takeOverWeighTicketForWarehouse(c, id)
	body := bindBody(c)

	var status, trace string
	if err := s.DB.QueryRow(`SELECT status, COALESCE(trace_code,'') FROM pur_weigh_ticket WHERE id=?`, id).
		Scan(&status, &trace); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status == "stocked" {
		out := s.loadWeighTicket(id)
		s.attachWeighBoxProgress(out, id)
		api.OK(c, out)
		return true
	}
	if status != "gate_accepted" {
		api.FailJSON(c, "GATE_ACCEPT_REQUIRED")
		return true
	}

	// 允许完成前再交最后一批箱子
	if raw, ok := body["boxes"].([]interface{}); ok && len(raw) > 0 {
		ok2, msg, _, _ := s.doWeighStockInBatch(c, id, body, true)
		if !ok2 {
			api.FailJSON(c, msg)
			return true
		}
	}

	lot := s.loadOpenTraceLot(trace)
	lotIDs := lot.TicketIDs
	if !lot.contains(id) {
		lotIDs = append(lotIDs, id)
	}
	if len(lotIDs) == 0 {
		lotIDs = []int64{id}
	}
	lotNet := lot.Net

	inboundLoss, errMsg := s.finalizeWeighBoxStockIn(id)
	if errMsg != "" {
		api.FailJSON(c, errMsg)
		return true
	}

	m := s.loadWeighTicket(id)
	ticketNet := lotNet
	if ticketNet <= 0 {
		ticketNet = asFloatOr0(m["net_weight"])
	}
	_, boxedSum := s.weighBoxedProgress(trace)
	boxSum := boxedSum
	lossRate := 0.0
	if ticketNet > 0 && inboundLoss > 0 {
		lossRate = inboundLoss / ticketNet
	}

	var settleID int64
	var breakdown gin.H
	if s.farmerSettlePoint() == "box_stockin" {
		for _, tid := range lotIDs {
			tm := s.loadWeighTicket(tid)
			var override *float64
			if len(lotIDs) == 1 {
				override = &boxSum
			}
			sid, bd, errMsg := s.ensureGateSettlement(tid, tm, override)
			if errMsg != "" {
				api.FailJSON(c, errMsg)
				return true
			}
			if tid == id {
				settleID = sid
				breakdown = bd
			}
			s.patchWeighTicketPayload(tid, map[string]interface{}{
				"inbound_loss_kg": inboundLoss, "inbound_loss_rate": lossRate, "box_sum_kg": boxSum,
				"settlement_id": sid, "settle_breakdown": bd,
			})
			if sid > 0 && s.Notify != nil {
				s.Notify.NotifyNext(c, notify.Event{
					Key: "purchase.stocked", BizType: "weigh_ticket", BizID: tid,
					DocNo: strOr(tm["doc_no"]), TraceCode: trace,
					FromRole: "warehouse", ToRoles: []string{"finance"}, CreateTask: true,
					Title: "待财务结算", Body: fmt.Sprintf("%s 分板净重 %.2f 应付 %v · 农户 %s",
						tm["doc_no"], asFloatOr0(tm["net_weight"]), bd["amount"], strOr(tm["farmer_name"])),
					Payload: gin.H{
						"settlement_id": sid, "settle_breakdown": bd, "box_sum_kg": boxSum,
						"farmer_id": tm["farmer_id"], "farmer_name": tm["farmer_name"],
						"net_weight": tm["net_weight"], "unit_price": tm["unit_price"],
						"trace_code": trace,
					},
				})
			}
		}
	} else {
		s.patchWeighTicketPayload(id, map[string]interface{}{
			"inbound_loss_kg": inboundLoss, "inbound_loss_rate": lossRate, "box_sum_kg": boxSum,
		})
	}
	s.writeAuditCtx(c, "weigh_ticket", id, "box_stock_in", "box_stockin_complete", nil, m)
	if cl := middleware.Claims(c); cl != nil {
		var tid int64
		_ = s.DB.QueryRow(`SELECT id FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, id).Scan(&tid)
		if tid > 0 {
			s.appendTicketLog(tid, "box_stock_in", cl.UserID, 0, "box_stockin_complete")
		}
	}

	s.completeAwaitStockinByTrace(trace, lotIDs)
	if s.Notify != nil {
		s.Notify.NotifyNext(c, notify.Event{
			Key: "purchase.stocked", BizType: "weigh_ticket", BizID: id,
			DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
			FromRole: "warehouse", ToRoles: []string{"purchase"}, CreateTask: false,
			Title: "分板入库完成", Body: fmt.Sprintf("%s 板合计 %.2f 仓前损耗 %.2f", m["doc_no"], boxSum, inboundLoss),
			Payload: gin.H{
				"board_code": m["board_code"], "inbound_loss_kg": inboundLoss, "inbound_loss_rate": lossRate,
				"box_sum_kg": boxSum, "ticket_count": len(lotIDs),
			},
		})
		// 入库完成：无论 settle_point，均推送财务可结算线索（农户/重量/单价）
		if settleID <= 0 {
			s.Notify.NotifyNext(c, notify.Event{
				Key: "purchase.stocked", BizType: "weigh_ticket", BizID: id,
				DocNo: strOr(m["doc_no"]), TraceCode: trace,
				FromRole: "warehouse", ToRoles: []string{"finance"}, CreateTask: true,
				Title: "入库完成·待结算",
				Body: fmt.Sprintf("%s 农户 %s 合单净重 %.2f 分板 %.2f",
					m["doc_no"], strOr(m["farmer_name"]), ticketNet, boxSum),
				Payload: gin.H{
					"farmer_id": m["farmer_id"], "farmer_name": m["farmer_name"],
					"net_weight": ticketNet, "unit_price": m["unit_price"],
					"box_sum_kg": boxSum, "inbound_loss_kg": inboundLoss,
					"trace_code": trace, "ticket_count": len(lotIDs),
				},
			})
		}
	}

	out := s.loadWeighTicket(id)
	s.attachWeighBoxProgress(out, id)
	out["inbound_loss_kg"] = inboundLoss
	out["inbound_loss_rate"] = lossRate
	out["box_sum_kg"] = boxSum
	out["completed"] = true
	if settleID > 0 {
		out["settlement_id"] = settleID
		out["settle_breakdown"] = breakdown
	}
	api.OK(c, out)
	return true
}

// takeOverWeighTicketForWarehouse assigns open weigh collab ticket to current warehouse user.
func (s *Services) takeOverWeighTicketForWarehouse(c *gin.Context, weighID int64) {
	cl := middleware.Claims(c)
	if cl == nil || weighID <= 0 {
		return
	}
	var tid, assignee int64
	_ = s.DB.QueryRow(`SELECT id, COALESCE(current_assignee_user_id,0) FROM wf_ticket
		WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, weighID).
		Scan(&tid, &assignee)
	if tid <= 0 || assignee == cl.UserID {
		return
	}
	_, _ = s.DB.Exec(`UPDATE wf_ticket SET current_assignee_user_id=?, status='in_progress', updated_at=NOW() WHERE id=?`, cl.UserID, tid)
	s.appendTicketLog(tid, "assign", assignee, cl.UserID, "warehouse_takeover")
}

// warehouseReturnWeighTicket 仓管核对信息不符时退回采购（可指定采购员）。
func (s *Services) warehouseReturnWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "warehouse") {
		return true
	}
	if !s.requireMobileClient(c) {
		return true
	}
	id := paramID(c)
	body := bindBody(c)
	reason := strings.TrimSpace(strOr(body["reason"]))
	if reason == "" {
		api.FailJSON(c, "REASON_REQUIRED")
		return true
	}
	m := s.loadWeighTicket(id)
	if m["id"] == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	status := strings.ToLower(strOr(m["status"]))
	if status != "weighed" {
		api.FailJSON(c, "INVALID_STATUS")
		return true
	}
	toUID, _ := asInt64(body["to_user_id"])
	if toUID <= 0 {
		var applicant, confirmedBy int64
		_ = s.DB.QueryRow(`SELECT COALESCE(applicant_user_id,0) FROM wf_ticket
			WHERE biz_type='weigh_ticket' AND biz_id=? ORDER BY id DESC LIMIT 1`, id).Scan(&applicant)
		_ = s.DB.QueryRow(`SELECT COALESCE(confirmed_by,0) FROM pur_weigh_ticket WHERE id=?`, id).Scan(&confirmedBy)
		toUID = applicant
		if toUID <= 0 {
			toUID = confirmedBy
		}
	}
	if toUID <= 0 {
		api.FailJSON(c, "PURCHASE_USER_REQUIRED")
		return true
	}
	if !s.userHasRoleCode(toUID, "purchase") && !s.userHasRoleCode(toUID, "采购") && !s.userHasRoleCode(toUID, "采购员") {
		api.FailJSON(c, "TARGET_NOT_PURCHASE")
		return true
	}
	before := m
	_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET status='returned', remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=?`,
		reason, id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	var tid int64
	_ = s.DB.QueryRow(`SELECT id FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, id).Scan(&tid)
	var fromUID int64
	if cl := middleware.Claims(c); cl != nil {
		fromUID = cl.UserID
	}
	if tid > 0 {
		_, _ = s.DB.Exec(`UPDATE wf_ticket SET current_assignee_user_id=?, status='in_progress', updated_at=NOW() WHERE id=?`, toUID, tid)
		s.appendTicketLog(tid, "warehouse_return", fromUID, toUID, reason)
		s.notifyTicketAssignee(c, tid, "workflow.ticket.assigned", strOr(m["doc_no"])+" 仓管退回", toUID, fromUID)
	}
	if s.Notify != nil {
		s.Notify.CompleteTask("weigh_ticket", id, "purchase.weigh_confirmed")
		s.Notify.CompleteTask("weigh_ticket", id, "purchase.await_stockin")
		s.Notify.NotifyNext(c, notify.Event{
			Key: "purchase.weigh_returned", BizType: "weigh_ticket", BizID: id,
			DocNo: strOr(m["doc_no"]), TraceCode: strOr(m["trace_code"]),
			FromRole: "warehouse", ToRoles: []string{"purchase"}, CreateTask: true,
			Title: "仓管退回过磅单",
			Body:  fmt.Sprintf("%s：%s", m["doc_no"], reason),
			Payload: gin.H{
				"reason": reason, "receive_kind": m["receive_kind"], "doc_no": m["doc_no"],
				"trace_code": m["trace_code"], "batch_no": m["batch_no"], "to_user_id": toUID,
				"notify_user_ids": []int64{toUID},
			},
		})
		_, _ = s.DB.Exec(`UPDATE wf_task SET assignee_user_id=? WHERE biz_type='weigh_ticket' AND biz_id=? AND event_key='purchase.weigh_returned' AND status='pending'`,
			toUID, id)
	}
	out := s.loadWeighTicket(id)
	s.writeAuditCtx(c, "weigh_ticket", id, "warehouse_return", reason, before, out)
	api.OK(c, out)
	return true
}

// ensureWeighIssued 将过磅单推进到 weighed，并以批号作为溯源码与农户/本单唯一绑定；已 weighed/stocked 则幂等成功。
func (s *Services) ensureWeighIssued(c *gin.Context, id int64, body map[string]interface{}) string {
	m := s.loadWeighTicket(id)
	if m["id"] == nil {
		return "NOT_FOUND"
	}
	status := strOr(m["status"])
	if status == "weighed" || status == "stocked" || status == "gate_accepted" {
		if strOr(m["trace_code"]) != "" || status == "stocked" || status == "gate_accepted" {
			return ""
		}
	}
	// 仓管退回后采购修正再推：已有溯源绑定则直接恢复 weighed
	if status == "returned" && strOr(m["trace_code"]) != "" {
		_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET status='weighed', updated_at=NOW() WHERE id=?`, id)
		if err != nil {
			return "DB_ERROR:" + err.Error()
		}
		s.writeAuditCtx(c, "weigh_ticket", id, "repush_after_return", "returned_to_weighed", m, s.loadWeighTicket(id))
		return ""
	}
	kind := strings.ToLower(strOr(m["receive_kind"]))
	if status != "draft" && status != "pending_confirm" && status != "qc_pass" && status != "returned" {
		return "WEIGH_CONFIRM_REQUIRED"
	}
	if status == "draft" && kind != "gate" && kind != "stockin" {
		return "QC_PASS_REQUIRED"
	}
	if err := s.requireEvidence("weigh_ticket", id, "site_photo"); err != nil {
		return err.Error()
	}
	gross, _ := asFloat(m["gross_weight"])
	deductRate, _ := asFloat(m["deduct_rate"])
	deductWeight, _ := asFloat(m["deduct_weight"])
	net, _ := asFloat(m["net_weight"])
	if body != nil {
		if g, ok := asFloat(body["gross_weight"]); ok && g > 0 {
			gross = g
		}
		if d, ok := asFloat(body["deduct_rate"]); ok {
			deductRate = d
			if deductRate > 1 {
				deductRate = deductRate / 100
			}
			deductWeight = gross * deductRate
			net = gross - deductWeight
		}
		if n, ok := asFloat(body["net_weight"]); ok && n > 0 {
			net = n
		}
	}
	grade := strOr(m["grade"])
	if body != nil {
		grade = strOrDef(body["grade"], grade)
	}
	if grade == "" {
		grade = "A"
	}
	bizDate := strOr(m["biz_date"])
	batch := strings.ToUpper(strings.TrimSpace(strOr(m["batch_no"])))
	if batch == "" {
		return "BATCH_NO_REQUIRED"
	}
	// 扫码批号即溯源码（不再另签发 T1- 复合码）
	trace := batch
	farmerID, _ := asInt64(m["farmer_id"])
	arrivalID, _ := asInt64(m["arrival_id"])
	in := TraceIssueInput{
		BizDate: bizDate, BatchNo: batch, FarmerID: farmerID, Grade: grade,
		Channel: strOr(m["channel"]), SourceType: strOr(m["source_type"]), NetKg: net, ArrivalID: arrivalID,
	}
	secret := TraceHMACSecret(s.TraceHMACSecret)
	canonical := in.Canonical()
	sig := SignCanonical(secret, canonical)
	var uid int64
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
	}
	snap := nowSnap(map[string]interface{}{
		"gross_weight": gross, "deduct_rate": deductRate, "deduct_weight": deductWeight, "net_weight": net,
		"grade": grade, "trace_code": trace, "batch_no": batch, "farmer_id": farmerID, "bind": "batch_as_trace",
	})
	_, err := s.DB.Exec(`UPDATE pur_weigh_ticket SET gross_weight=?, deduct_rate=?, deduct_weight=?, net_weight=?, grade=?,
		trace_code=?, batch_no=?, status='weighed', confirmed_by=?, confirmed_at=NOW(), confirmed_snapshot_json=?,
		updated_at=NOW() WHERE id=?`,
		gross, deductRate, deductWeight, net, grade, trace, batch, uid, snap, id)
	if err != nil {
		return "DB_ERROR:" + err.Error()
	}
	// 每张过磅单一条 lot（一码可多单；结算仍按单）
	var lotID int64
	_ = s.DB.QueryRow(`SELECT id FROM pur_trace_lot WHERE weigh_ticket_id=? ORDER BY id LIMIT 1`, id).Scan(&lotID)
	if lotID <= 0 {
		_, err = s.DB.Exec(`INSERT INTO pur_trace_lot(trace_code, biz_date, batch_no, farmer_id, grade, arrival_id, weigh_ticket_id, channel, source_type, net_weight, payload_canonical, signature, status)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,?,'open')`,
			trace, normalizeBizDate(bizDate), batch, farmerID, grade, nullIf0(arrivalID), id, strOr(m["channel"]), strOr(m["source_type"]), net, canonical, sig)
		if err != nil {
			return "DB_ERROR:" + err.Error()
		}
	}
	if arrivalID > 0 {
		_, _ = s.DB.Exec(`UPDATE pur_inbound_arrival SET status='weighed', updated_at=NOW() WHERE id=?`, arrivalID)
	}
	s.writeAuditCtx(c, "weigh_ticket", id, "bind_batch_trace", "batch_as_trace", m, s.loadWeighTicket(id))
	return ""
}

func (s *Services) confirmWeighTicket(c *gin.Context) bool {
	if !s.requireAnyRole(c, "purchase") {
		return true
	}
	id := paramID(c)
	body := bindBody(c)
	wasReturned := false
	{
		var st string
		_ = s.DB.QueryRow(`SELECT status FROM pur_weigh_ticket WHERE id=?`, id).Scan(&st)
		wasReturned = strings.EqualFold(st, "returned")
	}
	if code := s.ensureWeighIssued(c, id, body); code != "" {
		api.FailJSON(c, code)
		return true
	}
	out := s.loadWeighTicket(id)
	out["label"] = s.buildLabel(out)
	// 退回后再推：改派仓管并重新发待办
	if wasReturned {
		s.advanceWeighTicketAssignee(c, id, "submit", "warehouse", "")
	}
	s.notifyWeighConfirmed(c, id, out)
	api.OK(c, out)
	return true
}

func (s *Services) labelWeighTicket(c *gin.Context) bool {
	m := s.loadWeighTicket(paramID(c))
	if m["id"] == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if strOr(m["trace_code"]) == "" {
		api.FailJSON(c, "TRACE_CODE_REQUIRED")
		return true
	}
	api.OK(c, s.buildLabel(m))
	return true
}

func (s *Services) buildLabel(m gin.H) gin.H {
	code := strOr(m["trace_code"])
	return gin.H{
		"trace_code":  code,
		"qr_content":  code,
		"farmer_name": m["farmer_name"],
		"origin":      m["origin"],
		"grade":       m["grade"],
		"net_weight":  m["net_weight"],
		"biz_date":    m["biz_date"],
		"batch_no":    m["batch_no"],
		"print_lines": []string{
			fmt.Sprintf("溯源码 %s", code),
			fmt.Sprintf("农户 %v  等级 %v", m["farmer_name"], m["grade"]),
			fmt.Sprintf("净重 %.2f kg  日期 %v", asFloatDef(m["net_weight"]), m["biz_date"]),
			fmt.Sprintf("批次 %v  产地 %v", m["batch_no"], m["origin"]),
		},
	}
}

func asFloatDef(v interface{}) float64 {
	f, _ := asFloat(v)
	return f
}

type inboundBoxLine struct {
	Weight    float64
	ImageURLs []string
}

func parseInboundBoxLines(body map[string]interface{}, requirePhotos bool) ([]inboundBoxLine, string) {
	if body == nil {
		return nil, "BOXES_REQUIRED"
	}
	raw, ok := body["boxes"].([]interface{})
	if !ok || len(raw) == 0 {
		return nil, "BOXES_REQUIRED"
	}
	lines := make([]inboundBoxLine, 0, len(raw))
	for _, item := range raw {
		m, _ := item.(map[string]interface{})
		if m == nil {
			return nil, "BOX_WEIGHT_REQUIRED"
		}
		w, ok := asFloat(m["weight"])
		if !ok || w <= 0 {
			return nil, "BOX_WEIGHT_REQUIRED"
		}
		urls := []string{}
		collectURL := func(v interface{}) {
			switch t := v.(type) {
			case string:
				u := strings.TrimSpace(t)
				if u != "" {
					urls = append(urls, u)
				}
			case []interface{}:
				for _, e := range t {
					if s, ok := e.(string); ok {
						u := strings.TrimSpace(s)
						if u != "" {
							urls = append(urls, u)
						}
					}
				}
			}
		}
		collectURL(m["image_urls"])
		collectURL(m["image_url"])
		if requirePhotos && len(urls) == 0 {
			return nil, "BOX_PHOTO_REQUIRED"
		}
		lines = append(lines, inboundBoxLine{Weight: w, ImageURLs: urls})
	}
	return lines, ""
}

// deprecated shim for callers expecting weights only
func parseInboundBoxWeights(body map[string]interface{}) ([]float64, string) {
	lines, errMsg := parseInboundBoxLines(body, false)
	if errMsg != "" {
		return nil, errMsg
	}
	weights := make([]float64, len(lines))
	for i, ln := range lines {
		weights[i] = ln.Weight
	}
	return weights, ""
}

func weighBoxOverweight(ticketNet, boxSum float64) bool {
	if ticketNet <= 0 || boxSum <= ticketNet {
		return false
	}
	diff := boxSum - ticketNet
	tol := ticketNet * 0.03
	if tol < 5 {
		tol = 5
	}
	return diff > tol
}

func (s *Services) weighBoxedProgress(trace string) (count int, sum float64) {
	trace = strings.TrimSpace(trace)
	if trace == "" {
		return 0, 0
	}
	_ = s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(weight),0) FROM inv_board_code
		WHERE COALESCE(is_deleted,0)=0 AND UPPER(COALESCE(trace_code,''))=UPPER(?)`, trace).Scan(&count, &sum)
	return count, sum
}

func (s *Services) listWeighBoxes(trace string) []gin.H {
	trace = strings.TrimSpace(trace)
	out := []gin.H{}
	if trace == "" {
		return out
	}
	rows, err := s.DB.Query(`SELECT id, code, COALESCE(weight,0), COALESCE(image_url,''), COALESCE(status,''), COALESCE(created_at,'')
		FROM inv_board_code WHERE COALESCE(is_deleted,0)=0 AND UPPER(COALESCE(trace_code,''))=UPPER(?)
		ORDER BY id`, trace)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var code, img, st, created string
		var w float64
		_ = rows.Scan(&id, &code, &w, &img, &st, &created)
		imgs := []string{}
		if img != "" {
			imgs = append(imgs, img)
		}
		for _, e := range s.listEvidence("board_code", id) {
			if u := strOr(e["file_url"]); u != "" {
				dup := false
				for _, x := range imgs {
					if x == u {
						dup = true
						break
					}
				}
				if !dup {
					imgs = append(imgs, u)
				}
			}
		}
		out = append(out, gin.H{
			"id": id, "code": code, "weight": w, "image_url": img, "image_urls": imgs,
			"status": st, "created_at": created,
		})
	}
	return out
}

func (s *Services) attachWeighBoxProgress(out gin.H, id int64) {
	if out == nil {
		return
	}
	trace := strings.TrimSpace(strOr(out["trace_code"]))
	st := strings.ToLower(strOr(out["status"]))
	lot := s.loadOpenTraceLot(trace)
	net := asFloatOr0(out["net_weight"])
	cnt, sum := s.weighBoxedProgress(trace)
	if (st == "gate_accepted" || st == "stocked") && lot.Count > 0 {
		net = lot.Net
		cnt, sum = s.weighBoxedProgressForLot(trace, lot.Since)
	} else if st == "gate_accepted" && lot.Count == 0 && id > 0 {
		cnt, sum = s.weighBoxedProgress(trace)
	}
	remain := net - sum
	if remain < 0 {
		remain = 0
	}
	out["boxed_qty"] = cnt
	out["boxed_weight"] = sum
	out["remaining_weight"] = remain
	out["boxes"] = s.listWeighBoxes(trace)
	if lot.Count > 0 {
		out["trace_net_weight"] = lot.Net
		out["trace_ticket_count"] = lot.Count
		out["lot_ticket_ids"] = lot.TicketIDs
	} else if trace != "" {
		out["trace_net_weight"] = asFloatOr0(out["net_weight"])
		out["trace_ticket_count"] = 1
	}
}

func (s *Services) inboundLossMove(weighID, warehouseID, productID int64, loss float64, bizDate string) (integration.StockMove, bool) {
	if loss <= 0 || productID <= 0 {
		return integration.StockMove{}, false
	}
	if warehouseID <= 0 {
		warehouseID = 1
	}
	if bizDate == "" {
		bizDate = time.Now().Format("2006-01-02")
	}
	return integration.StockMove{
		IdempotencyKey: fmt.Sprintf("weigh-loss:%d", weighID),
		DocNo:          fmt.Sprintf("WLOSS-%d", weighID),
		DocType:        "inbound_loss",
		BizDate:        bizDate,
		WarehouseID:    warehouseID,
		ProductID:      productID,
		Qty:            loss,
		Direction:      "out",
		BatchNo:        bizDate,
		Remark:         fmt.Sprintf("weigh ticket #%d inbound_loss", weighID),
	}, true
}

func (s *Services) writeInboundLossTxn(weighID, warehouseID, productID int64, loss float64, bizDate string) error {
	m, ok := s.inboundLossMove(weighID, warehouseID, productID, loss, bizDate)
	if !ok {
		return nil
	}
	_, err := s.PostStockMove(m)
	return err
}

func (s *Services) allocInboundBoxCode(trace string, seq int) string {
	trace = strings.TrimSpace(trace)
	base := fmt.Sprintf("BD-%s-%02d", trace, seq)
	if len(base) > 64 {
		base = fmt.Sprintf("BD%d-%02d", time.Now().UnixNano()%1e10, seq)
	}
	code := base
	for i := 0; i < 20; i++ {
		var n int
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM inv_board_code WHERE code=? AND COALESCE(is_deleted,0)=0`, code).Scan(&n)
		if n == 0 {
			return code
		}
		code = fmt.Sprintf("%s-%d", base, i+1)
	}
	return fmt.Sprintf("BD%d", time.Now().UnixNano()%1e12)
}

// doWeighStockIn 一次性分板并完结（旧 stockin 路径）；requirePhotos=false。
func (s *Services) doWeighStockIn(id int64, body map[string]interface{}) (bool, string, float64) {
	m := s.loadWeighTicket(id)
	if m["id"] == nil {
		return false, "NOT_FOUND", 0
	}
	if strOr(m["status"]) == "stocked" {
		return true, "", 0
	}
	ok, msg, batchSum, _ := s.doWeighStockInBatch(nil, id, body, false)
	if !ok {
		return false, msg, 0
	}
	loss, errMsg := s.finalizeWeighBoxStockIn(id)
	if errMsg != "" {
		return false, errMsg, 0
	}
	_ = batchSum
	return true, "", loss
}

// doWeighStockInBatch 增量创建板并入库过账，不标记 stocked、不记仓前损耗。
func (s *Services) doWeighStockInBatch(c *gin.Context, id int64, body map[string]interface{}, requirePhotos bool) (ok bool, errCode string, batchSum float64, boxCodes []string) {
	m := s.loadWeighTicket(id)
	if m["id"] == nil {
		return false, "NOT_FOUND", 0, nil
	}
	st := strOr(m["status"])
	if st == "stocked" {
		return false, "ALREADY_STOCKED", 0, nil
	}
	lines, errMsg := parseInboundBoxLines(body, requirePhotos)
	if errMsg != "" {
		return false, errMsg, 0, nil
	}
	productID, _ := asInt64(body["product_id"])
	if productID <= 0 {
		productID, _ = asInt64(m["product_id"])
	}
	if productID <= 0 {
		return false, "PRODUCT_REQUIRED", 0, nil
	}
	procID, stepID, stepWH, errMsg := s.resolveInboundEntryStep(productID)
	if errMsg != "" {
		return false, errMsg, 0, nil
	}
	for _, ln := range lines {
		batchSum += ln.Weight
	}
	trace := strings.TrimSpace(strOr(m["trace_code"]))
	if trace == "" {
		return false, "TRACE_CODE_REQUIRED", 0, nil
	}
	lot := s.loadOpenTraceLot(trace)
	existCnt, existSum := s.weighBoxedProgressForLot(trace, lot.Since)
	ticketNet := lot.Net
	if ticketNet <= 0 {
		ticketNet, _ = asFloat(m["net_weight"])
	}
	if weighBoxOverweight(ticketNet, existSum+batchSum) {
		return false, "WEIGHT_MISMATCH", 0, nil
	}

	farmerID, _ := asInt64(m["farmer_id"])
	origin := strOr(m["origin"])
	bizDate := strOr(m["biz_date"])
	sourceType := strOrDef(m["source_type"], "self")
	wh := stepWH
	if wh <= 0 {
		wh = 1
		if wid := asInt64Or0(m["warehouse_id"]); wid > 0 {
			wh = wid
		} else if cw := ColdStoreWarehouse(strOr(m["cold_store_type"])); cw > 0 {
			wh = cw
		} else {
			vname := strings.ToLower(strOr(m["variety"]) + " " + strOr(m["product_name"]))
			if strings.Contains(vname, "半成品") || strings.Contains(vname, "semi") || sourceType == "outsource" {
				wh = 2
			}
		}
	}

	tx, err := s.DB.Begin()
	if err != nil {
		return false, "DB_ERROR:" + err.Error(), 0, nil
	}
	defer func() { _ = tx.Rollback() }()

	type createdBox struct {
		id     int64
		code   string
		weight float64
		imgs   []string
	}
	created := make([]createdBox, 0, len(lines))
	boxCodes = make([]string, 0, len(lines))
	for i, ln := range lines {
		code := s.allocInboundBoxCode(trace, existCnt+i+1)
		img0 := ""
		if len(ln.ImageURLs) > 0 {
			img0 = ln.ImageURLs[0]
		}
		res, err := tx.Exec(`INSERT INTO inv_board_code(code, product_id, warehouse_id, batch_no, qty, weight, farmer_id, trace_code, origin, receive_date, source_type, status, current_process_id, current_step_id, image_url)
			VALUES(?,?,?,?,?,?,?,?,?,?,?,'open',?,?,?)`,
			code, productID, wh, bizDate, ln.Weight, ln.Weight, farmerID, trace, origin, bizDate, sourceType, procID, stepID, img0)
		if err != nil {
			code = fmt.Sprintf("BD%d", time.Now().UnixNano()%1e12)
			res, err = tx.Exec(`INSERT INTO inv_board_code(code, product_id, warehouse_id, batch_no, qty, weight, farmer_id, trace_code, origin, receive_date, source_type, status, current_process_id, current_step_id, image_url)
				VALUES(?,?,?,?,?,?,?,?,?,?,?,'open',?,?,?)`,
				code, productID, wh, bizDate, ln.Weight, ln.Weight, farmerID, trace, origin, bizDate, sourceType, procID, stepID, img0)
			if err != nil {
				return false, "BOX_CREATE_ERROR:" + err.Error(), 0, nil
			}
		}
		boxID, _ := res.LastInsertId()
		created = append(created, createdBox{id: boxID, code: code, weight: ln.Weight, imgs: ln.ImageURLs})
		boxCodes = append(boxCodes, code)
	}
	firstBox := ""
	var firstBoxID int64
	if len(created) > 0 {
		firstBox = created[0].code
		firstBoxID = created[0].id
	}

	docType := "purchase_in"
	if sourceType == "outsource" {
		docType = "outsource_in"
	}
	key := fmt.Sprintf("weigh-in:%d:%d", id, firstBoxID)
	txnNo := fmt.Sprintf("WIN-%d-%d", id, firstBoxID)
	if err := s.enqueueIntegration(tx, "stock_move", key, integration.StockMove{
		IdempotencyKey: key,
		DocNo:          txnNo,
		DocType:        docType,
		BizDate:        bizDate,
		WarehouseID:    wh,
		ProductID:      productID,
		Qty:            batchSum,
		Direction:      "in",
		BatchNo:        bizDate,
		Remark:         fmt.Sprintf("weigh ticket #%d farmer=%d boxes=%d batch", id, farmerID, len(lines)),
	}); err != nil {
		return false, "STOCK_TXN_ERROR:" + err.Error(), 0, nil
	}
	if _, err := tx.Exec(`UPDATE pur_weigh_ticket SET product_id=?, board_code=COALESCE(NULLIF(board_code,''),?), warehouse_id=?, updated_at=NOW() WHERE id=?`,
		productID, firstBox, wh, id); err != nil {
		return false, "DB_ERROR:" + err.Error(), 0, nil
	}
	if err := tx.Commit(); err != nil {
		return false, "DB_ERROR:" + err.Error(), 0, nil
	}
	if err := s.flushOutboxKey(key); err != nil {
		return false, "STOCK_TXN_ERROR:" + err.Error(), 0, nil
	}
	for _, b := range created {
		for _, u := range b.imgs {
			_, _ = s.addEvidence(c, "board_code", b.id, "box_reweigh", u, map[string]interface{}{
				"weigh_ticket_id": id, "board_code": b.code, "weight": b.weight,
			})
			_, _ = s.addEvidence(c, "weigh_ticket", id, "box_reweigh", u, map[string]interface{}{
				"box_id": b.id, "board_code": b.code, "weight": b.weight,
			})
		}
	}
	return true, "", batchSum, boxCodes
}

// finalizeWeighBoxStockIn 完成本批分板：记仓前损耗并标记同溯源码下全部待入库过磅单 stocked。
func (s *Services) finalizeWeighBoxStockIn(id int64) (inboundLoss float64, errCode string) {
	m := s.loadWeighTicket(id)
	if m["id"] == nil {
		return 0, "NOT_FOUND"
	}
	if strOr(m["status"]) == "stocked" {
		return 0, ""
	}
	trace := strings.TrimSpace(strOr(m["trace_code"]))
	lot := s.loadOpenTraceLot(trace)
	ids := lot.TicketIDs
	if !lot.contains(id) {
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		ids = []int64{id}
	}
	ticketNet := lot.Net
	if ticketNet <= 0 {
		ticketNet = asFloatOr0(m["net_weight"])
	}
	_, boxedSum := s.weighBoxedProgressForLot(trace, lot.Since)
	if boxedSum <= 0 {
		return 0, "BOXES_REQUIRED"
	}
	if weighBoxOverweight(ticketNet, boxedSum) {
		return 0, "WEIGHT_MISMATCH"
	}
	if ticketNet > boxedSum {
		inboundLoss = ticketNet - boxedSum
	}
	productID := asInt64Or0(m["product_id"])
	wh := asInt64Or0(m["warehouse_id"])
	if wh <= 0 {
		wh = 1
	}
	bizDate := strOr(m["biz_date"])
	firstBox := strOr(m["board_code"])
	if firstBox == "" {
		_ = s.DB.QueryRow(`SELECT code FROM inv_board_code WHERE COALESCE(is_deleted,0)=0 AND UPPER(COALESCE(trace_code,''))=UPPER(?) ORDER BY id LIMIT 1`, trace).Scan(&firstBox)
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return 0, "DB_ERROR:" + err.Error()
	}
	defer func() { _ = tx.Rollback() }()
	lossKey := ""
	if move, ok := s.inboundLossMove(id, wh, productID, inboundLoss, bizDate); ok {
		lossKey = move.IdempotencyKey
		if err := s.enqueueIntegration(tx, "stock_move", move.IdempotencyKey, move); err != nil {
			return 0, "INBOUND_LOSS_ERROR:" + err.Error()
		}
	}
	for _, tid := range ids {
		if _, err := tx.Exec(`UPDATE pur_weigh_ticket SET status='stocked', board_code=COALESCE(NULLIF(?,''),board_code), updated_at=NOW() WHERE id=? AND LOWER(COALESCE(status,''))='gate_accepted'`,
			firstBox, tid); err != nil {
			return 0, "DB_ERROR:" + err.Error()
		}
		_, _ = tx.Exec(`UPDATE pur_trace_lot SET status='stocked' WHERE weigh_ticket_id=?`, tid)
		_, _ = tx.Exec(`UPDATE pur_inbound_arrival SET status='stocked', updated_at=NOW() WHERE id=(SELECT arrival_id FROM pur_weigh_ticket WHERE id=?)`, tid)
	}
	if err := tx.Commit(); err != nil {
		return 0, "DB_ERROR:" + err.Error()
	}
	if lossKey != "" {
		if err := s.flushOutboxKey(lossKey); err != nil {
			return 0, "INBOUND_LOSS_ERROR:" + err.Error()
		}
	}
	// 入库完成后锁定溯源码，禁止再追加入厂
	if trace != "" {
		_, _ = s.endTraceBatchCodeInternal(trace, 0)
	}
	return inboundLoss, ""
}

func (s *Services) loadWeighTicket(id int64) gin.H {
	var farmerID, supplierID, productID, warehouseID, arrivalID int64
	var docNo, channel, template, variety, qc, status, trace, origin, bizDate, source, image, box, remark, created, grade, batch string
	var plate, recvAddr, kind, cold, partyName, partyMobile, productName string
	var gross, deductRate, deductWeight, net, passRate, reject, freight, loading, weighFee, unitPrice, settle, bagQty float64
	var farmerName string
	// farmer_id 常为 NULL（仅绑 supplier）；须 COALESCE，否则 Scan 失败 → 误报 NOT_FOUND
	err := s.DB.QueryRow(`SELECT w.doc_no, COALESCE(w.farmer_id,0), COALESCE(w.supplier_id,0),
		COALESCE(NULLIF(TRIM(sup.name),''), NULLIF(TRIM(f.name),''), NULLIF(TRIM(w.party_name),''), ''),
		w.channel, COALESCE(w.ticket_template,''), w.product_id, w.variety,
		w.gross_weight, w.deduct_rate, w.deduct_weight, w.net_weight, COALESCE(w.qc_result,''), w.status,
		COALESCE(w.trace_code,''), COALESCE(w.origin,''), w.biz_date, COALESCE(w.source_type,'self'),
		COALESCE(w.image_url,''), COALESCE(w.board_code,''), COALESCE(w.warehouse_id,0), COALESCE(w.remark,''), w.created_at,
		COALESCE(w.arrival_id,0), COALESCE(w.grade,''), COALESCE(w.batch_no,''),
		COALESCE(w.plate_no,''), COALESCE(w.receive_address,''), COALESCE(w.pass_rate,0), COALESCE(w.reject_weight,0),
		COALESCE(w.freight_fee,0), COALESCE(w.loading_fee,0), COALESCE(w.weigh_fee,0),
		COALESCE(w.receive_kind,''), COALESCE(w.unit_price,0), COALESCE(w.settle_amount,0), COALESCE(w.bag_qty,0),
		COALESCE(w.cold_store_type,''), COALESCE(w.party_name,''), COALESCE(w.party_mobile,''), COALESCE(p.name,'')
		FROM pur_weigh_ticket w
		LEFT JOIN pur_supplier sup ON sup.id = COALESCE(NULLIF(w.supplier_id,0), w.farmer_id)
		LEFT JOIN pur_farmer f ON f.id=w.farmer_id
		LEFT JOIN prd_product p ON p.id=w.product_id
		WHERE w.id=?`, id).
		Scan(&docNo, &farmerID, &supplierID, &farmerName, &channel, &template, &productID, &variety, &gross, &deductRate, &deductWeight, &net,
			&qc, &status, &trace, &origin, &bizDate, &source, &image, &box, &warehouseID, &remark, &created,
			&arrivalID, &grade, &batch, &plate, &recvAddr, &passRate, &reject, &freight, &loading, &weighFee,
			&kind, &unitPrice, &settle, &bagQty, &cold, &partyName, &partyMobile, &productName)
	if err != nil {
		return gin.H{}
	}
	out := gin.H{
		"id": id, "doc_no": docNo, "farmer_id": farmerID, "supplier_id": supplierID, "farmer_name": farmerName, "channel": channel,
		"ticket_template": template, "product_id": productID, "product_name": productName, "variety": variety,
		"gross_weight": gross, "deduct_rate": deductRate, "deduct_weight": deductWeight, "net_weight": net,
		"qc_result": qc, "status": status, "trace_code": trace, "origin": origin, "biz_date": bizDate,
		"source_type": source, "image_url": image, "board_code": box, "warehouse_id": warehouseID,
		"remark": remark, "created_at": created, "arrival_id": arrivalID, "grade": grade, "batch_no": batch,
		"receive_kind": kind, "unit_price": unitPrice, "settle_amount": settle, "bag_qty": bagQty,
		"cold_store_type": cold, "party_name": partyName, "party_mobile": partyMobile,
		"evidences": s.listEvidence("weigh_ticket", id),
	}
	for k, v := range feeMap(freight, loading, weighFee, passRate, reject, plate, recvAddr) {
		out[k] = v
	}
	s.ensureFinanceCashColumns()
	var settleMode, ocrDraft string
	_ = s.DB.QueryRow(`SELECT COALESCE(settle_mode,'after_inbound'), COALESCE(supplier_id,0), COALESCE(ocr_draft_json,'') FROM pur_weigh_ticket WHERE id=?`, id).
		Scan(&settleMode, &supplierID, &ocrDraft)
	if ocrDraft != "" {
		out["ocr_draft_json"] = ocrDraft
		var draft map[string]interface{}
		if json.Unmarshal([]byte(ocrDraft), &draft) == nil {
			out["ocr_draft"] = draft
		}
	}
	if settleMode == "" {
		settleMode = "after_inbound"
	}
	out["settle_mode"] = settleMode
	if supplierID > 0 {
		out["supplier_id"] = supplierID
	}
	return out
}

// attachWeighProcessTrail 附带协同工单处理流水（谁在何时做了哪一步），供 App 单据展开查看。
func (s *Services) attachWeighProcessTrail(m gin.H, weighID int64) {
	rows, err := s.DB.Query(`SELECT id, COALESCE(doc_no,''), COALESCE(status,''), COALESCE(applicant_user_id,0),
		COALESCE(current_assignee_user_id,0), COALESCE(created_at,'')
		FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? ORDER BY id`, weighID)
	if err != nil {
		m["process_logs"] = []gin.H{}
		return
	}
	defer rows.Close()
	logs := []gin.H{}
	var latestTicketID int64
	for rows.Next() {
		var tid, applicant, assignee int64
		var docNo, status, created string
		if err := rows.Scan(&tid, &docNo, &status, &applicant, &assignee, &created); err != nil {
			continue
		}
		latestTicketID = tid
		m["wf_ticket_id"] = tid
		m["wf_ticket_status"] = status
		m["applicant_user_id"] = applicant
		m["applicant_name"] = s.userDisplayName(applicant)
		m["current_assignee_user_id"] = assignee
		m["current_assignee_name"] = s.userDisplayName(assignee)
		// 建单节点（log 里可能无 create 时补一条）
		logs = append(logs, gin.H{
			"id": 0, "action": "create", "action_label": "建单提交",
			"from_user_id": applicant, "to_user_id": assignee,
			"from_name": s.userDisplayName(applicant), "to_name": s.userDisplayName(assignee),
			"comment": docNo, "created_at": created, "ticket_id": tid,
		})
		for _, e := range s.listTicketLogs(tid) {
			act := strOr(e["action"])
			if act == "create" {
				// 已有建单 log 则去掉上面补的那条（保留真实 log）
				if len(logs) > 0 {
					if prev, ok := logs[len(logs)-1]["action"].(string); ok && prev == "create" && logs[len(logs)-1]["id"] == 0 {
						logs = logs[:len(logs)-1]
					}
				}
			}
			e["action_label"] = weighProcessActionLabel(act)
			e["ticket_id"] = tid
			logs = append(logs, e)
		}
	}
	if latestTicketID > 0 {
		m["wf_ticket_id"] = latestTicketID
	}
	var settleStatus, settleDoc string
	var settleAmt float64
	_ = s.DB.QueryRow(`SELECT COALESCE(status,''), COALESCE(doc_no,''), COALESCE(amount,0)
		FROM pur_farmer_settlement WHERE weigh_ticket_id=? AND COALESCE(status,'')!='void' ORDER BY id DESC LIMIT 1`, weighID).
		Scan(&settleStatus, &settleDoc, &settleAmt)
	if settleStatus != "" {
		m["settlement_status"] = settleStatus
		m["settlement_doc_no"] = settleDoc
		m["settlement_amount"] = settleAmt
	}
	m["process_phase"] = weighProcessPhase(strOr(m["receive_kind"]), strOr(m["status"]), settleStatus, strOr(m["settle_mode"]))
	m["process_logs"] = logs
	m["currency"] = "CNY"
	m["currency_label"] = "元人民币"
	// 下一步待办人（开着的工单当前处理人；已完结则标明）
	wfSt := strings.ToLower(strOr(m["wf_ticket_status"]))
	assigneeName := strings.TrimSpace(strOr(m["current_assignee_name"]))
	switch {
	case wfSt == "done" || wfSt == "rejected" || wfSt == "cancelled":
		m["next_handler_name"] = ""
		m["next_handler_hint"] = "流程已完结"
	case settleStatus == "settle_paid" || settleStatus == "paid":
		m["next_handler_name"] = ""
		m["next_handler_hint"] = "已付款结清"
	case assigneeName != "":
		m["next_handler_name"] = assigneeName
		m["next_handler_hint"] = "待 " + assigneeName + " 处理"
	default:
		m["next_handler_name"] = ""
		m["next_handler_hint"] = "待指派下一处理人"
	}
}

func weighProcessActionLabel(action string) string {
	switch strings.ToLower(strings.TrimSpace(action)) {
	case "create":
		return "建单提交"
	case "assign":
		return "指派/认领"
	case "approve", "pass":
		return "审批通过"
	case "reject":
		return "驳回"
	case "comment":
		return "备注"
	case "warehouse_confirm", "stock_in":
		return "仓管确认入库"
	case "warehouse_return":
		return "仓管退回采购"
	case "settle_pay", "settle_paid":
		return "财务付款关单"
	case "confirm":
		return "确认出码"
	default:
		if strings.HasPrefix(action, "flow:") {
			return "流程流转"
		}
		if action == "" {
			return "处理"
		}
		return action
	}
}

func boolOr(v interface{}, def bool) bool {
	if v == nil {
		return def
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "1" || strings.EqualFold(t, "true") || t == "yes"
	case float64:
		return t != 0
	}
	return def
}

func settlementPartyJoinSQL() string {
	return ` FROM pur_farmer_settlement s
		LEFT JOIN pur_supplier sup ON sup.id = COALESCE(NULLIF(s.supplier_id,0), s.farmer_id)
		LEFT JOIN pur_farmer f ON f.id = s.farmer_id
		LEFT JOIN pur_weigh_ticket wt ON wt.id = s.weigh_ticket_id `
}

func settlementPartyNameExpr() string {
	return `COALESCE(NULLIF(TRIM(sup.name),''), NULLIF(TRIM(f.name),''), NULLIF(TRIM(wt.party_name),''), '')`
}

func (s *Services) handleFarmerSettlements(c *gin.Context, method, action string) bool {
	s.ensureFinanceCashColumns()
	path := c.Request.URL.Path
	if strings.Contains(path, "/field-pay") || strings.HasSuffix(action, "field-pay") {
		return s.fieldPayFarmerSettlement(c)
	}
	if (strings.Contains(path, "/pay") || strings.HasSuffix(action, "pay")) && !strings.Contains(path, "field-pay") {
		return s.payFarmerSettlement(c)
	}
	if strings.Contains(path, "/summary") || action == "summary" {
		return s.summaryFarmerSettlements(c)
	}
	if action == "delete" {
		return s.refuseDelete(c)
	}
	if action == "update" || action == "replace" || method == "PUT" || method == "PATCH" {
		return s.updateFarmerSettlement(c)
	}
	if action == "get" {
		id := paramID(c)
		m := s.loadSettlement(id)
		if m == nil {
			api.FailJSON(c, "NOT_FOUND")
			return true
		}
		api.OK(c, m)
		return true
	}
	if action == "list" || method == "GET" {
		return s.listFarmerSettlements(c)
	}
	if action == "create" || method == "POST" {
		body := bindBody(c)
		wtID, _ := asInt64(body["weigh_ticket_id"])
		unitPrice, _ := asFloat(body["unit_price"])
		var farmerID int64
		var net float64
		var bizDate string
		if wtID > 0 {
			var existID int64
			_ = s.DB.QueryRow(`SELECT id FROM pur_farmer_settlement WHERE weigh_ticket_id=? AND COALESCE(status,'')<>'void' ORDER BY id DESC LIMIT 1`, wtID).Scan(&existID)
			if existID > 0 {
				api.OK(c, s.loadSettlement(existID))
				return true
			}
			_ = s.DB.QueryRow(`SELECT farmer_id, net_weight, biz_date FROM pur_weigh_ticket WHERE id=?`, wtID).Scan(&farmerID, &net, &bizDate)
		}
		if farmerID == 0 {
			farmerID, _ = asInt64(body["farmer_id"])
			net, _ = asFloat(body["net_weight"])
			bizDate = strOrDef(body["biz_date"], time.Now().Format("2006-01-02"))
		}
		freight, loading, weighFee, _, _, _, _ := feeFieldsFromBody(body)
		goods, total := settleAmount(net, unitPrice, freight, loading, weighFee)
		docNo := fmt.Sprintf("FS%s", time.Now().Format("20060102150405"))
		res, err := s.DB.Exec(`INSERT INTO pur_farmer_settlement(doc_no, farmer_id, weigh_ticket_id, biz_date, net_weight, unit_price, amount, status, remark,
			freight_fee, loading_fee, weigh_fee, goods_amount)
			VALUES(?,?,?,?,?,?,?,'settle_pending',?,?,?,?,?)`, docNo, farmerID, nullIf0(wtID), bizDate, net, unitPrice, total, strOr(body["remark"]),
			freight, loading, weighFee, goods)
		if err != nil {
			api.FailJSON(c, "DB_ERROR:"+err.Error())
			return true
		}
		id, _ := res.LastInsertId()
		api.OK(c, gin.H{"id": id, "doc_no": docNo, "amount": total, "status": "settle_pending"})
		return true
	}
	return false
}

func (s *Services) listFarmerSettlements(c *gin.Context) bool {
	pageNum, pageSize := sqlutil.Page(c)
	where := ` WHERE 1=1`
	args := []interface{}{}
	if st := strings.TrimSpace(c.Query("status")); st != "" {
		if st == "settle_pending" || st == "pending" || st == "open" {
			where += ` AND s.status IN ('settle_pending','open')`
		} else {
			where += ` AND s.status=?`
			args = append(args, st)
		}
	}
	if from := strings.TrimSpace(c.Query("biz_date_from")); from != "" {
		where += ` AND s.biz_date>=?`
		args = append(args, from)
	}
	if to := strings.TrimSpace(c.Query("biz_date_to")); to != "" {
		where += ` AND s.biz_date<=?`
		args = append(args, to)
	}
	if q := strings.TrimSpace(c.Query("q")); q != "" {
		like := "%" + q + "%"
		where += ` AND (s.doc_no LIKE ? OR ` + settlementPartyNameExpr() + ` LIKE ? OR COALESCE(sup.mobile,'') LIKE ? OR COALESCE(f.mobile,'') LIKE ? OR COALESCE(wt.party_mobile,'') LIKE ? OR COALESCE(wt.doc_no,'') LIKE ?)`
		args = append(args, like, like, like, like, like, like)
	}
	join := settlementPartyJoinSQL()
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1)`+join+where, args...).Scan(&total)
	qargs := append(append([]interface{}{}, args...), pageSize, (pageNum-1)*pageSize)
	rows, err := s.DB.Query(`SELECT s.id, s.doc_no, s.farmer_id, COALESCE(s.supplier_id,0), `+settlementPartyNameExpr()+`,
		s.weigh_ticket_id, COALESCE(wt.doc_no,''), s.biz_date,
		s.net_weight, s.unit_price, s.amount, s.status, COALESCE(s.remark,''), s.created_at,
		COALESCE(s.transfer_no,''), COALESCE(s.paid_at,''), COALESCE(s.pay_evidence_url,''),
		COALESCE(s.freight_fee,0), COALESCE(s.loading_fee,0), COALESCE(s.weigh_fee,0), COALESCE(s.goods_amount,0),
		COALESCE(s.fund_account_id,0), COALESCE(s.pay_channel,''), COALESCE(s.pay_source,''),
		COALESCE(wt.settle_mode,'after_inbound')
		`+join+where+` ORDER BY s.id DESC LIMIT ? OFFSET ?`, qargs...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var id, farmerID, supplierID, wtID, fundID int64
		var docNo, fname, weighDoc, bizDate, status, remark, created, transfer, paidAt, payURL, payChannel, paySource, settleMode string
		var net, price, amount, freight, loading, weighFee, goods float64
		_ = rows.Scan(&id, &docNo, &farmerID, &supplierID, &fname, &wtID, &weighDoc, &bizDate, &net, &price, &amount, &status, &remark, &created,
			&transfer, &paidAt, &payURL, &freight, &loading, &weighFee, &goods, &fundID, &payChannel, &paySource, &settleMode)
		list = append(list, gin.H{
			"id": id, "doc_no": docNo, "farmer_id": farmerID, "supplier_id": supplierID, "farmer_name": fname,
			"weigh_ticket_id": wtID, "weigh_doc_no": weighDoc,
			"biz_date": bizDate, "net_weight": net, "unit_price": price, "amount": amount, "status": status,
			"remark": remark, "created_at": created, "transfer_no": transfer, "paid_at": paidAt, "pay_evidence_url": payURL,
			"freight_fee": freight, "loading_fee": loading, "weigh_fee": weighFee, "goods_amount": goods,
			"fund_account_id": fundID, "pay_channel": payChannel, "pay_source": paySource, "settle_mode": settleMode,
		})
	}
	api.PageOK(c, list, total, pageNum, pageSize)
	return true
}

func (s *Services) updateFarmerSettlement(c *gin.Context) bool {
	id := paramID(c)
	var status string
	var net, curPrice, curFreight, curLoading, curWeigh float64
	err := s.DB.QueryRow(`SELECT status, net_weight, unit_price, COALESCE(freight_fee,0), COALESCE(loading_fee,0), COALESCE(weigh_fee,0)
		FROM pur_farmer_settlement WHERE id=?`, id).Scan(&status, &net, &curPrice, &curFreight, &curLoading, &curWeigh)
	if err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status == "settle_paid" {
		api.FailJSON(c, "ALREADY_PAID")
		return true
	}
	body := bindBody(c)
	price := curPrice
	if v, ok := asFloat(body["unit_price"]); ok {
		price = v
	}
	freight := curFreight
	if v, ok := asFloat(body["freight_fee"]); ok {
		freight = v
	}
	loading := curLoading
	if v, ok := asFloat(body["loading_fee"]); ok {
		loading = v
	}
	weighFee := curWeigh
	if v, ok := asFloat(body["weigh_fee"]); ok {
		weighFee = v
	}
	goods, total := settleAmount(net, price, freight, loading, weighFee)
	remark := strOr(body["remark"])
	_, err = s.DB.Exec(`UPDATE pur_farmer_settlement SET unit_price=?, freight_fee=?, loading_fee=?, weigh_fee=?,
		goods_amount=?, amount=?, remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=?`,
		price, freight, loading, weighFee, goods, total, remark, id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	api.OK(c, s.loadSettlement(id))
	return true
}

// fieldPayFarmerSettlement 现场登记结清（现金/微信转账凭证），无资金账户扣款。
func (s *Services) fieldPayFarmerSettlement(c *gin.Context) bool {
	if !s.requireAnyRole(c, "purchase", "finance", "admin", "sys_admin") {
		return true
	}
	s.ensureFinanceCashColumns()
	id := paramID(c)
	body := bindBody(c)
	channel := strings.ToLower(strings.TrimSpace(strOr(body["pay_channel"])))
	if channel != "cash" && channel != "wechat_transfer" {
		api.FailJSON(c, "PAY_CHANNEL_REQUIRED")
		return true
	}
	payURL := strOrDef(body["pay_evidence_url"], strOr(body["image_url"]))
	if payURL == "" {
		api.FailJSON(c, "EVIDENCE_INCOMPLETE:pay_receipt")
		return true
	}
	transferNo := strings.TrimSpace(strOr(body["transfer_no"]))
	if channel == "wechat_transfer" && transferNo == "" {
		// 微信转账建议填单号，但不强制；无单号用 channel 占位便于审计
		transferNo = "wechat"
	}
	if channel == "cash" && transferNo == "" {
		transferNo = "cash"
	}
	var status string
	var wtID int64
	var expectAmt float64
	if err := s.DB.QueryRow(`SELECT status, COALESCE(weigh_ticket_id,0), COALESCE(amount,0) FROM pur_farmer_settlement WHERE id=?`, id).
		Scan(&status, &wtID, &expectAmt); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if status == "settle_paid" || status == "paid" {
		api.FailJSON(c, "ALREADY_PAID")
		return true
	}
	if wtID > 0 {
		var settleMode string
		_ = s.DB.QueryRow(`SELECT COALESCE(settle_mode,'after_inbound') FROM pur_weigh_ticket WHERE id=?`, wtID).Scan(&settleMode)
		if !strings.EqualFold(settleMode, "field_first") {
			api.FailJSON(c, "SETTLE_MODE_NOT_FIELD_FIRST")
			return true
		}
	}
	if amt, ok := asFloat(body["amount"]); ok {
		diff := amt - expectAmt
		if diff < 0 {
			diff = -diff
		}
		if diff > 0.009 {
			api.FailJSON(c, "AMOUNT_MISMATCH")
			return true
		}
	}
	_, _ = s.addEvidence(c, "farmer_settlement", id, "pay_receipt", payURL, gin.H{
		"transfer_no": transferNo, "pay_channel": channel, "pay_source": "field_app",
	})
	_, err := s.DB.Exec(`UPDATE pur_farmer_settlement SET status='settle_paid', transfer_no=?, paid_at=NOW(), pay_evidence_url=?,
		pay_channel=?, pay_source='field_app', remark=COALESCE(NULLIF(?,''),remark), updated_at=NOW() WHERE id=?`,
		transferNo, payURL, channel, strOr(body["remark"]), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	s.writeAuditCtx(c, "farmer_settlement", id, "field_pay", channel, nil, gin.H{
		"transfer_no": transferNo, "pay_channel": channel, "pay_source": "field_app",
	})
	if wtID > 0 {
		s.patchWeighTicketPayload(wtID, map[string]interface{}{
			"settlement_id": id, "settlement_status": "settle_paid", "pay_source": "field_app",
		})
	}
	api.OK(c, s.loadSettlement(id))
	return true
}

func (s *Services) payFarmerSettlement(c *gin.Context) bool {
	if !s.requireAnyRole(c, "finance") {
		return true
	}
	id := paramID(c)
	body := bindBody(c)
	transferNo := strOr(body["transfer_no"])
	payURL := strOrDef(body["pay_evidence_url"], strOr(body["image_url"]))
	if transferNo == "" {
		api.FailJSON(c, "TRANSFER_NO_REQUIRED")
		return true
	}
	if payURL == "" {
		api.FailJSON(c, "EVIDENCE_INCOMPLETE:pay_receipt")
		return true
	}
	var status string
	var wtID int64
	if err := s.DB.QueryRow(`SELECT status, COALESCE(weigh_ticket_id,0) FROM pur_farmer_settlement WHERE id=?`, id).Scan(&status, &wtID); err != nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if wtID > 0 {
		var tid int64
		_ = s.DB.QueryRow(`SELECT id FROM wf_ticket WHERE biz_type='weigh_ticket' AND biz_id=? AND status IN ('open','in_progress') ORDER BY id DESC LIMIT 1`, wtID).Scan(&tid)
		if tid > 0 && !s.requireOpenTicketAssignee(c, "weigh_ticket", wtID) {
			return true
		}
	}
	if status == "settle_paid" {
		api.FailJSON(c, "ALREADY_PAID")
		return true
	}
	s.ensureFinanceCashColumns()
	if err := s.postFarmerSettlementCash(id, bindFundAccountID(body), transferNo); err != nil {
		if failToJSON(c, err) {
			return true
		}
	}
	_, _ = s.addEvidence(c, "farmer_settlement", id, "pay_receipt", payURL, gin.H{"transfer_no": transferNo})
	_, err := s.DB.Exec(`UPDATE pur_farmer_settlement SET status='settle_paid', transfer_no=?, paid_at=NOW(), pay_evidence_url=?,
		pay_channel=COALESCE(NULLIF(?,''),pay_channel), pay_source='admin_finance',
		unit_price=COALESCE(NULLIF(?,0),unit_price), amount=COALESCE(NULLIF(?,0),amount), remark=COALESCE(NULLIF(?,''),remark)
		WHERE id=?`, transferNo, payURL, strOrDef(body["pay_channel"], "bank_transfer"),
		asFloatOr0(body["unit_price"]), asFloatOr0(body["amount"]), strOr(body["remark"]), id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	s.writeAuditCtx(c, "farmer_settlement", id, "pay", transferNo, nil, gin.H{"transfer_no": transferNo})
	cl := middleware.Claims(c)
	fromUID := int64(0)
	if cl != nil {
		fromUID = cl.UserID
	}
	var ticketID int64
	m := s.loadSettlement(id)
	if wtID > 0 {
		ticketID = s.closeWeighTicketByBiz(wtID, fromUID, "settle_paid:"+transferNo)
	}
	if s.Notify != nil {
		s.Notify.CompleteTask("farmer_settlement", id)
		if wtID > 0 {
			s.Notify.CompleteTask("weigh_ticket", wtID, "purchase.stocked")
		}
		s.Notify.NotifyNext(c, notify.Event{
			Key: "purchase.settle_paid", BizType: "farmer_settlement", BizID: id,
			DocNo: strOr(m["doc_no"]), TraceCode: "",
			FromRole: "finance", ToRoles: []string{"purchase"}, CreateTask: false,
			Payload: gin.H{"transfer_no": transferNo, "amount": m["amount"], "ticket_id": ticketID},
		})
	}
	api.OK(c, gin.H{"id": id, "status": "settle_paid", "transfer_no": transferNo, "ticket_id": ticketID})
	return true
}

func (s *Services) summaryFarmerSettlements(c *gin.Context) bool {
	bizDate := strings.TrimSpace(c.Query("biz_date"))
	dateFrom := strings.TrimSpace(c.Query("biz_date_from"))
	dateTo := strings.TrimSpace(c.Query("biz_date_to"))
	where := ` WHERE 1=1`
	args := []interface{}{}
	if bizDate != "" {
		where += ` AND s.biz_date=?`
		args = append(args, bizDate)
	}
	if dateFrom != "" {
		where += ` AND s.biz_date>=?`
		args = append(args, dateFrom)
	}
	if dateTo != "" {
		where += ` AND s.biz_date<=?`
		args = append(args, dateTo)
	}
	join := settlementPartyJoinSQL()
	var pendingCount, paidCount int64
	var pendingAmount, paidAmount float64
	_ = s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(s.amount),0)`+join+where+` AND s.status IN ('settle_pending','open')`, args...).
		Scan(&pendingCount, &pendingAmount)
	_ = s.DB.QueryRow(`SELECT COUNT(1), COALESCE(SUM(s.amount),0)`+join+where+` AND s.status='settle_paid'`, args...).
		Scan(&paidCount, &paidAmount)

	q := `SELECT s.farmer_id, ` + settlementPartyNameExpr() + `, SUM(s.net_weight), SUM(s.amount), COUNT(1)` + join + where +
		` GROUP BY s.farmer_id, ` + settlementPartyNameExpr()
	rows, err := s.DB.Query(q, args...)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var fid, cnt int64
		var name string
		var net, amt float64
		_ = rows.Scan(&fid, &name, &net, &amt, &cnt)
		list = append(list, gin.H{"farmer_id": fid, "farmer_name": name, "net_weight": net, "amount": amt, "count": cnt})
	}
	api.OK(c, gin.H{
		"list":          list,
		"pending_count": pendingCount, "pending_amount": pendingAmount,
		"paid_count": paidCount, "paid_amount": paidAmount,
	})
	return true
}

func asFloatOr0(v interface{}) float64 {
	f, _ := asFloat(v)
	return f
}

func (s *Services) handleTraceLot(c *gin.Context) bool {
	code := c.Param("code")
	if code == "" {
		code = c.Param("trace_code")
	}
	if code == "" {
		api.FailJSON(c, "CODE_REQUIRED")
		return true
	}
	return s.traceTimeline(c, code)
}

func (s *Services) verifyTraceLot(c *gin.Context) bool {
	body := bindBody(c)
	code := strOr(body["trace_code"])
	canonical := strOr(body["payload_canonical"])
	sig := strOr(body["signature"])
	if code != "" {
		var storedCanon, storedSig string
		err := s.DB.QueryRow(`SELECT payload_canonical, signature FROM pur_trace_lot WHERE trace_code=?`, code).Scan(&storedCanon, &storedSig)
		if err == nil {
			canonical = storedCanon
			sig = storedSig
		} else if ok, s2 := ParseTraceSig(code); ok {
			sig = s2
		}
	}
	secrets := []string{TraceHMACSecret(s.TraceHMACSecret)}
	valid := canonical != "" && sig != "" && VerifyCanonical(secrets, canonical, sig)
	api.OK(c, gin.H{
		"valid": valid, "trace_code": code, "payload_canonical": canonical, "signature": sig,
		"legacy": !strings.HasPrefix(code, "T1-"),
	})
	return true
}

func (s *Services) traceTimeline(c *gin.Context, code string) bool {
	events := []gin.H{}
	var lot gin.H
	var lotID, farmerID, wtID, arrivalID int64
	var trace, bizDate, batch, grade, canon, sig, lotStatus string
	var net float64
	err := s.DB.QueryRow(`SELECT id, trace_code, biz_date, batch_no, farmer_id, COALESCE(grade,''), COALESCE(arrival_id,0), COALESCE(weigh_ticket_id,0),
		net_weight, payload_canonical, signature, status FROM pur_trace_lot WHERE trace_code=?`, code).
		Scan(&lotID, &trace, &bizDate, &batch, &farmerID, &grade, &arrivalID, &wtID, &net, &canon, &sig, &lotStatus)
	if err == nil {
		lot = gin.H{"id": lotID, "trace_code": trace, "biz_date": bizDate, "batch_no": batch, "farmer_id": farmerID,
			"grade": grade, "arrival_id": arrivalID, "weigh_ticket_id": wtID, "net_weight": net,
			"payload_canonical": canon, "signature": sig, "status": lotStatus,
			"signature_valid": VerifyCanonical([]string{TraceHMACSecret(s.TraceHMACSecret)}, canon, sig)}
		events = append(events, gin.H{"step": "trace_lot", "at": bizDate, "data": lot})
	}
	if arrivalID > 0 {
		events = append(events, gin.H{"step": "arrival", "data": s.loadArrival(arrivalID), "evidences": s.listEvidence("inbound_arrival", arrivalID)})
	}
	var weighData gin.H
	weighIDs := []int64{}
	if wtID > 0 {
		weighIDs = append(weighIDs, wtID)
	}
	if code != "" {
		rows, qerr := s.DB.Query(`SELECT id FROM pur_weigh_ticket
			WHERE COALESCE(is_deleted,0)=0 AND (UPPER(COALESCE(trace_code,''))=UPPER(?) OR UPPER(COALESCE(batch_no,''))=UPPER(?) OR UPPER(COALESCE(doc_no,''))=UPPER(?))
			ORDER BY id`, code, code, code)
		if qerr == nil {
			defer rows.Close()
			seen := map[int64]bool{}
			for _, id := range weighIDs {
				seen[id] = true
			}
			for rows.Next() {
				var wid int64
				if err := rows.Scan(&wid); err != nil || wid <= 0 || seen[wid] {
					continue
				}
				seen[wid] = true
				weighIDs = append(weighIDs, wid)
			}
		}
	}
	if len(weighIDs) == 0 {
		var wid int64
		_ = s.DB.QueryRow(`SELECT id FROM pur_weigh_ticket WHERE trace_code=? LIMIT 1`, code).Scan(&wid)
		if wid > 0 {
			weighIDs = []int64{wid}
			wtID = wid
		}
	}
	var lotNet float64
	for i, wid := range weighIDs {
		wd := s.loadWeighTicket(wid)
		if i == 0 {
			weighData = wd
			if wtID <= 0 {
				wtID = wid
			}
		}
		lotNet += asFloatOr0(wd["net_weight"])
		events = append(events, gin.H{"step": "weigh", "data": wd, "evidences": s.listEvidence("weigh_ticket", wid)})
	}
	// 该溯源码下已分板列表（含复磅图）
	boxTrace := strings.TrimSpace(code)
	if weighData != nil {
		if t := strOr(weighData["trace_code"]); t != "" {
			boxTrace = t
		}
	}
	boxedQty, boxedWeight := 0, 0.0
	if boxTrace != "" {
		boxes := s.listWeighBoxes(boxTrace)
		boxedQty, boxedWeight = s.weighBoxedProgress(boxTrace)
		events = append(events, gin.H{"step": "boxes", "boxes": boxes, "boxed_qty": boxedQty, "boxed_weight": boxedWeight})
	}
	// box（按码精确命中时仍保留单箱/家族步骤）
	var boxID int64
	var boxCode string
	_ = s.DB.QueryRow(`SELECT id, code FROM inv_board_code WHERE code=? OR trace_code=? LIMIT 1`, code, code).Scan(&boxID, &boxCode)
	if boxID > 0 {
		events = append(events, gin.H{"step": "box", "box_id": boxID, "board_code": boxCode})
		family := s.collectBoxFamily(boxCode)
		events = append(events, gin.H{"step": "box_family", "related_boxes": family})
	}
	if len(weighIDs) > 0 {
		for _, wid := range weighIDs {
			srows, qerr := s.DB.Query(`SELECT id, doc_no, amount, status, COALESCE(transfer_no,''), COALESCE(paid_at,'') FROM pur_farmer_settlement WHERE weigh_ticket_id=?`, wid)
			if qerr != nil || srows == nil {
				continue
			}
			for srows.Next() {
				var sid int64
				var docNo, st, tn, paid string
				var amt float64
				_ = srows.Scan(&sid, &docNo, &amt, &st, &tn, &paid)
				events = append(events, gin.H{"step": "farmer_settlement", "id": sid, "doc_no": docNo, "amount": amt, "status": st, "transfer_no": tn, "paid_at": paid,
					"evidences": s.listEvidence("farmer_settlement", sid)})
			}
			_ = srows.Close()
		}
	}
	// audits
	auditRows, _ := s.DB.Query(`SELECT action, reason, created_at, COALESCE(actor_user_id,0) FROM biz_audit_log
		WHERE (biz_type='weigh_ticket' AND biz_id=?) OR (biz_type='inbound_arrival' AND biz_id=?) OR (biz_type='farmer_settlement' AND biz_id IN (SELECT id FROM pur_farmer_settlement WHERE weigh_ticket_id=?))
		ORDER BY id`, wtID, arrivalID, wtID)
	if auditRows != nil {
		defer auditRows.Close()
		for auditRows.Next() {
			var action, reason, at string
			var uid int64
			_ = auditRows.Scan(&action, &reason, &at, &uid)
			events = append(events, gin.H{"step": "audit", "action": action, "reason": reason, "at": at, "actor_user_id": uid})
		}
	}
	if lot != nil {
		lot["boxed_qty"] = boxedQty
		lot["boxed_weight"] = boxedWeight
		if lotNet > 0 {
			lot["net_weight"] = lotNet
		}
		if len(weighIDs) > 0 {
			lot["ticket_count"] = len(weighIDs)
		}
	}
	boxTraceUpper := strings.ToUpper(strings.TrimSpace(boxTrace))
	var boxCompletion gin.H
	for _, row := range s.summarizeTraceBoxProgress() {
		if strings.ToUpper(strOr(row["trace_code"])) == boxTraceUpper {
			boxCompletion = row
			break
		}
	}
	api.OK(c, gin.H{
		"trace_code": code, "lot": lot, "boxed_qty": boxedQty, "boxed_weight": boxedWeight,
		"ticket_count": len(weighIDs), "box_completion": boxCompletion, "timeline": events,
	})
	return true
}
