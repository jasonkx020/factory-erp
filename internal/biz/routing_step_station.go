package biz

import (
	"database/sql"
	"encoding/json"
	"strings"

	"github.com/gin-gonic/gin"
)

// EnsureRoutingStepStationColumns adds station I/O columns on existing DBs (init_schema may be off).
func EnsureRoutingStepStationColumns(db *sql.DB) {
	if db == nil {
		return
	}
	stmts := []string{
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS tool_names TEXT`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS input_product_id INTEGER`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS aux_product_id INTEGER`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS output_product_id INTEGER`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS byproduct_type TEXT`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS sku_change INTEGER NOT NULL DEFAULT 0`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_return INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS allow_scrap INTEGER NOT NULL DEFAULT 1`,
		`ALTER TABLE pd_routing_step ADD COLUMN IF NOT EXISTS default_exit TEXT NOT NULL DEFAULT 'next'`,
	}
	for _, q := range stmts {
		_, _ = db.Exec(q)
	}
}

type routingStation struct {
	StepID, ProcessID, RoutingID                                 int64
	InputProductID, AuxProductID, OutputProductID, WarehouseID   int64
	ToolNames, ByproductType, DefaultExit, StepName, ProcessName string
	SkuChange, AllowReturn, AllowScrap, QCRequired, AutoStockIn  bool
}

func (st routingStation) skuChanged() bool {
	return st.SkuChange && st.OutputProductID > 0 && st.OutputProductID != st.InputProductID
}

func (s *Services) loadStationByStepID(stepID int64) routingStation {
	var st routingStation
	if stepID <= 0 {
		st.AllowReturn, st.AllowScrap = true, true
		st.DefaultExit = "next"
		return st
	}
	var sku, ret, scrap, qc, asi int
	err := s.DB.QueryRow(`SELECT rs.id, COALESCE(rs.routing_id,0), COALESCE(rs.process_id,0), COALESCE(rs.step_name,''), COALESCE(p.name,''),
		COALESCE(rs.tool_names,''), COALESCE(rs.input_product_id,0), COALESCE(rs.aux_product_id,0), COALESCE(rs.output_product_id,0),
		COALESCE(rs.byproduct_type,''), COALESCE(rs.sku_change,0), COALESCE(rs.allow_return,1), COALESCE(rs.allow_scrap,1),
		COALESCE(rs.is_qc_required,0), COALESCE(rs.auto_stock_in,0), COALESCE(rs.warehouse_id,0), COALESCE(rs.default_exit,'next')
		FROM pd_routing_step rs LEFT JOIN pd_process p ON p.id=rs.process_id WHERE rs.id=?`, stepID).
		Scan(&st.StepID, &st.RoutingID, &st.ProcessID, &st.StepName, &st.ProcessName,
			&st.ToolNames, &st.InputProductID, &st.AuxProductID, &st.OutputProductID,
			&st.ByproductType, &sku, &ret, &scrap, &qc, &asi, &st.WarehouseID, &st.DefaultExit)
	if err != nil {
		st.AllowReturn, st.AllowScrap = true, true
		st.DefaultExit = "next"
		return st
	}
	st.SkuChange = sku == 1
	st.AllowReturn = ret != 0
	st.AllowScrap = scrap != 0
	st.QCRequired = qc == 1
	st.AutoStockIn = asi == 1
	if st.OutputProductID <= 0 {
		st.OutputProductID = st.InputProductID
	}
	if strings.TrimSpace(st.DefaultExit) == "" {
		if st.AutoStockIn {
			st.DefaultExit = "warehouse"
		} else {
			st.DefaultExit = "next"
		}
	}
	return st
}

func (s *Services) resolveTraceRoutingID(trace string, productID int64) int64 {
	trace = strings.ToUpper(strings.TrimSpace(trace))
	if trace != "" {
		var rid int64
		_ = s.DB.QueryRow(`SELECT COALESCE(rs.routing_id,0) FROM inv_board_code b
			JOIN pd_routing_step rs ON rs.id=b.current_step_id
			WHERE COALESCE(b.is_deleted,0)=0 AND UPPER(COALESCE(b.trace_code,''))=UPPER(?) AND COALESCE(b.current_step_id,0)>0
			ORDER BY b.id DESC LIMIT 1`, trace).Scan(&rid)
		if rid > 0 {
			return rid
		}
		_ = s.DB.QueryRow(`SELECT COALESCE(rs.routing_id,0) FROM pd_process_issue i
			JOIN pd_routing_step rs ON rs.id=i.step_id
			WHERE UPPER(COALESCE(i.trace_code,''))=UPPER(?) AND COALESCE(i.step_id,0)>0
			ORDER BY i.id DESC LIMIT 1`, trace).Scan(&rid)
		if rid > 0 {
			return rid
		}
	}
	return s.resolveRoutingID(0, productID)
}

func (s *Services) stationForTraceProcess(trace string, processID, stepID int64) routingStation {
	if stepID > 0 {
		st := s.loadStationByStepID(stepID)
		if st.StepID > 0 {
			return st
		}
	}
	productID := s.resolveTraceProductID(trace)
	routingID := s.resolveTraceRoutingID(trace, productID)
	if routingID <= 0 || processID <= 0 {
		return s.loadStationByStepID(0)
	}
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM pd_routing_step WHERE routing_id=? AND process_id=? ORDER BY seq_no LIMIT 1`, routingID, processID).Scan(&id)
	return s.loadStationByStepID(id)
}

func (s *Services) productNameOf(id int64) string {
	name, _, _ := s.productMeta(id)
	return name
}

func (s *Services) warehouseNameOf(id int64) string {
	if id <= 0 {
		return ""
	}
	var name string
	_ = s.DB.QueryRow(`SELECT COALESCE(name,'') FROM inv_warehouse WHERE id=?`, id).Scan(&name)
	return name
}

func (s *Services) stationJSON(st routingStation) gin.H {
	inID, outID := st.InputProductID, st.OutputProductID
	if outID <= 0 {
		outID = inID
	}
	exit := st.DefaultExit
	if exit == "" {
		exit = "next"
	}
	return gin.H{
		"step_id": st.StepID, "process_id": st.ProcessID, "routing_id": st.RoutingID,
		"step_name": st.StepName, "process_name": st.ProcessName,
		"tool_names":       st.ToolNames,
		"input_product_id": inID, "input_product_name": s.productNameOf(inID),
		"aux_product_id": st.AuxProductID, "aux_product_name": s.productNameOf(st.AuxProductID),
		"output_product_id": outID, "output_product_name": s.productNameOf(outID),
		"byproduct_type": st.ByproductType,
		"sku_change":     st.skuChanged(),
		"allow_return":   st.AllowReturn, "allow_scrap": st.AllowScrap,
		"is_qc_required": st.QCRequired,
		"default_exit":   exit,
		"auto_stock_in":  st.AutoStockIn,
		"warehouse_id":   st.WarehouseID, "warehouse_name": s.warehouseNameOf(st.WarehouseID),
		"return_warehouse_id": s.returnWarehouseForProduct(inID),
	}
}

func (s *Services) attachStation(dst gin.H, trace string, processID, stepID int64) {
	if dst == nil {
		return
	}
	st := s.stationForTraceProcess(trace, processID, stepID)
	for k, v := range s.stationJSON(st) {
		dst[k] = v
	}
	dst["station"] = s.stationJSON(st)
}

func (s *Services) assertIssueInputProduct(trace string, processID, stepID, boardProductID int64) string {
	st := s.stationForTraceProcess(trace, processID, stepID)
	if st.InputProductID <= 0 {
		return ""
	}
	pid := boardProductID
	if pid <= 0 {
		pid = s.resolveTraceProductID(trace)
	}
	if pid > 0 && pid != st.InputProductID {
		return "INPUT_PRODUCT_MISMATCH"
	}
	return ""
}

func (s *Services) returnWarehouseForProduct(productID int64) int64 {
	if productID <= 0 {
		return 1
	}
	var ptype string
	_ = s.DB.QueryRow(`SELECT COALESCE(product_type,'') FROM prd_product WHERE id=?`, productID).Scan(&ptype)
	whType := "raw"
	switch strings.ToLower(strings.TrimSpace(ptype)) {
	case "semi", "half":
		whType = "semi"
	case "finished", "fg":
		whType = "finished"
	}
	var id int64
	_ = s.DB.QueryRow(`SELECT id FROM inv_warehouse WHERE warehouse_type=? AND COALESCE(is_deleted,0)=0 AND status='active' ORDER BY id LIMIT 1`, whType).Scan(&id)
	if id <= 0 {
		return 1
	}
	return id
}

func (s *Services) applySkuChangeAfterStockIn(trace string, processID, stepID, newBoardID int64) {
	st := s.stationForTraceProcess(trace, processID, stepID)
	if !st.skuChanged() {
		return
	}
	outPID := st.OutputProductID
	inPID := st.InputProductID
	if newBoardID > 0 {
		_, _ = s.DB.Exec(`UPDATE inv_board_code SET product_id=?, updated_at=NOW() WHERE id=?`, outPID, newBoardID)
	}
	if inPID > 0 {
		_, _ = s.DB.Exec(`UPDATE inv_board_code SET product_id=?, updated_at=NOW()
			WHERE COALESCE(is_deleted,0)=0 AND UPPER(COALESCE(trace_code,''))=UPPER(?) AND product_id=?`,
			outPID, strings.ToUpper(strings.TrimSpace(trace)), inPID)
	}
}

func productIDByCode(db *sql.DB, code string) int64 {
	var id int64
	_ = db.QueryRow(`SELECT id FROM prd_product WHERE code=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, code).Scan(&id)
	return id
}

func warehouseIDByType(db *sql.DB, whType string) int64 {
	var id int64
	_ = db.QueryRow(`SELECT id FROM inv_warehouse WHERE warehouse_type=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, whType).Scan(&id)
	return id
}

type cassavaStationSeed struct {
	code, tools, byproduct, exit, inCode, outCode string
	sku, qc                                       bool
}

func seedCassavaStationIO(db *sql.DB) {
	if db == nil {
		return
	}
	rawID := productIDByCode(db, "RM-CASSAVA")
	semiID := productIDByCode(db, "SF-COREOUT")
	fgID := productIDByCode(db, "FG-DICED")
	if rawID <= 0 {
		rawID = 1
	}
	if semiID <= 0 {
		semiID = 2
	}
	if fgID <= 0 {
		fgID = 3
	}
	rawWH := warehouseIDByType(db, "raw")
	semiWH := warehouseIDByType(db, "semi")
	fgWH := warehouseIDByType(db, "finished")
	if rawWH <= 0 {
		rawWH = 1
	}
	if semiWH <= 0 {
		semiWH = 2
	}
	if fgWH <= 0 {
		fgWH = 3
	}
	full := []cassavaStationSeed{
		{"S1", "叉车、托盘、箱码打印", "", "warehouse", "RM-CASSAVA", "RM-CASSAVA", false, false},
		{"S2", "清洗池/滚筒清洗线、沥水架、台秤", "泥沙杂质", "next", "RM-CASSAVA", "RM-CASSAVA", false, false},
		{"S3", "去皮刀/去皮机、料筐、台秤", "peel_scrap", "next", "RM-CASSAVA", "RM-CASSAVA", false, false},
		{"S4", "台秤、质检台", "", "next", "RM-CASSAVA", "RM-CASSAVA", false, true},
		{"S5", "切断机、输送带、防护装置", "", "next", "RM-CASSAVA", "RM-CASSAVA", false, false},
		{"S6", "去芯台、刀具、分料筐", "core_scrap", "next", "RM-CASSAVA", "RM-CASSAVA", false, false},
		{"S7", "台秤、质检台", "", "next", "RM-CASSAVA", "RM-CASSAVA", false, true},
		{"S8", "叉车", "", "warehouse", "RM-CASSAVA", "SF-COREOUT", true, false},
		{"S9", "切丁机、半成品出库复核秤", "", "next", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S10", "叉车", "", "warehouse", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S11", "筛网、装袋台、封口、袋标", "筛下料", "next", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S12", "冷库叉车", "", "warehouse", "SF-COREOUT", "FG-DICED", true, false},
	}
	rawLine := full
	semiLine := []cassavaStationSeed{
		{"S1", "叉车", "", "warehouse", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S2", "切丁机、半成品出库复核秤", "", "next", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S3", "叉车", "", "warehouse", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S4", "筛网、装袋台、封口、袋标", "筛下料", "next", "SF-COREOUT", "SF-COREOUT", false, false},
		{"S5", "冷库叉车", "", "warehouse", "SF-COREOUT", "FG-DICED", true, false},
	}
	apply := func(routingCode string, seeds []cassavaStationSeed) {
		var rid int64
		_ = db.QueryRow(`SELECT id FROM pd_routing WHERE code=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, routingCode).Scan(&rid)
		if rid <= 0 {
			return
		}
		for _, sd := range seeds {
			inID, outID := rawID, rawID
			switch sd.inCode {
			case "SF-COREOUT":
				inID = semiID
			case "FG-DICED":
				inID = fgID
			}
			switch sd.outCode {
			case "SF-COREOUT":
				outID = semiID
			case "FG-DICED":
				outID = fgID
			default:
				outID = inID
			}
			sku := 0
			if sd.sku {
				sku = 1
			}
			qc := 0
			if sd.qc {
				qc = 1
			}
			_, _ = db.Exec(`UPDATE pd_routing_step SET tool_names=?, byproduct_type=?, input_product_id=?, output_product_id=?,
				sku_change=?, is_qc_required=?, allow_return=1, allow_scrap=1, default_exit=?
				WHERE routing_id=? AND step_code=? AND COALESCE(input_product_id,0)=0`,
				sd.tools, sd.byproduct, inID, outID, sku, qc, sd.exit, rid, sd.code)
		}
	}
	apply("RT-CASSAVA", full)
	apply("RT-CASSAVA-RAW", rawLine)
	apply("RT-CASSAVA-SEMI", semiLine)
	_ = rawWH
	_ = semiWH
	_ = fgWH
}

func enrichProductionGraphsStationFromRouting(db *sql.DB) {
	if db == nil {
		return
	}
	rows, err := db.Query(`SELECT id, COALESCE(routing_id,0), COALESCE(graph_json,'') FROM pd_flow_graph
		WHERE kind='production' AND COALESCE(is_deleted,0)=0`)
	if err != nil {
		return
	}
	defer rows.Close()
	type g struct {
		id, rid int64
		json    string
	}
	list := []g{}
	for rows.Next() {
		var item g
		if rows.Scan(&item.id, &item.rid, &item.json) != nil {
			continue
		}
		list = append(list, item)
	}
	for _, item := range list {
		if item.rid <= 0 || strings.Contains(item.json, `"input_product_id"`) {
			continue
		}
		next := mergeStationIntoGraphJSON(db, item.rid, item.json)
		if next == "" || next == item.json {
			continue
		}
		_, _ = db.Exec(`UPDATE pd_flow_graph SET graph_json=?, updated_at=NOW() WHERE id=?`, next, item.id)
		_, _ = db.Exec(`UPDATE pd_routing SET graph_json=? WHERE id=?`, next, item.rid)
	}
}

func mergeStationIntoGraphJSON(db *sql.DB, routingID int64, gjson string) string {
	var doc map[string]interface{}
	if json.Unmarshal([]byte(gjson), &doc) != nil {
		return gjson
	}
	nodes, _ := doc["nodes"].([]interface{})
	if len(nodes) == 0 {
		return gjson
	}
	type st struct {
		code, tools, byproduct, exit string
		inPID, auxPID, outPID        int64
		qc, sku, ret, scrap          int
	}
	byCode := map[string]st{}
	srows, err := db.Query(`SELECT COALESCE(step_code,''), COALESCE(tool_names,''), COALESCE(byproduct_type,''), COALESCE(default_exit,'next'),
		COALESCE(input_product_id,0), COALESCE(aux_product_id,0), COALESCE(output_product_id,0),
		COALESCE(is_qc_required,0), COALESCE(sku_change,0), COALESCE(allow_return,1), COALESCE(allow_scrap,1)
		FROM pd_routing_step WHERE routing_id=?`, routingID)
	if err != nil {
		return gjson
	}
	defer srows.Close()
	for srows.Next() {
		var r st
		if srows.Scan(&r.code, &r.tools, &r.byproduct, &r.exit, &r.inPID, &r.auxPID, &r.outPID, &r.qc, &r.sku, &r.ret, &r.scrap) != nil {
			continue
		}
		if r.code != "" {
			byCode[r.code] = r
		}
	}
	changed := false
	for _, n := range nodes {
		nm, _ := n.(map[string]interface{})
		if nm == nil {
			continue
		}
		data, _ := nm["data"].(map[string]interface{})
		if data == nil {
			continue
		}
		code, _ := data["step_code"].(string)
		st, ok := byCode[code]
		if !ok {
			continue
		}
		data["tool_names"] = st.tools
		data["byproduct_type"] = st.byproduct
		data["input_product_id"] = st.inPID
		data["aux_product_id"] = st.auxPID
		data["output_product_id"] = st.outPID
		data["is_qc_required"] = st.qc == 1
		data["sku_change"] = st.sku == 1
		data["allow_return"] = st.ret != 0
		data["allow_scrap"] = st.scrap != 0
		data["default_exit"] = st.exit
		nm["data"] = data
		changed = true
	}
	if !changed {
		return gjson
	}
	b, err := json.Marshal(doc)
	if err != nil {
		return gjson
	}
	return string(b)
}
