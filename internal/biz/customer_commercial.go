package biz

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
	"erp/internal/persistence/sqlutil"
)

func (s *Services) ensureCustomerCommercialColumns() {
	alters := []string{
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS party_kind TEXT NOT NULL DEFAULT 'enterprise'`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS uscc TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS legal_person TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS register_address TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS invoice_title TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS tax_no TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS bank_name TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS bank_account TEXT`,
		`ALTER TABLE crm_customer ADD COLUMN IF NOT EXISTS license_copy_url TEXT`,
	}
	for _, q := range alters {
		_, _ = s.DB.Exec(q)
	}
	_, _ = s.DB.Exec(`CREATE TABLE IF NOT EXISTS crm_customer_ship_addr (
		id BIGSERIAL PRIMARY KEY,
		customer_id BIGINT NOT NULL,
		address TEXT NOT NULL,
		contact_name TEXT,
		mobile TEXT,
		is_default INTEGER NOT NULL DEFAULT 0,
		use_count INTEGER NOT NULL DEFAULT 0,
		last_used_at TEXT,
		created_at TEXT NOT NULL DEFAULT NOW(),
		updated_at TEXT NOT NULL DEFAULT NOW(),
		UNIQUE(customer_id, address)
	)`)
	_, _ = s.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_crm_customer_ship_addr_cid ON crm_customer_ship_addr(customer_id)`)
	_, _ = s.DB.Exec(`CREATE TABLE IF NOT EXISTS crm_customer_change_log (
		id BIGSERIAL PRIMARY KEY,
		customer_id BIGINT NOT NULL,
		action TEXT NOT NULL,
		actor_user_id BIGINT,
		actor_name TEXT,
		changes_json TEXT NOT NULL DEFAULT '[]',
		remark TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	_, _ = s.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_crm_customer_chg_cid ON crm_customer_change_log(customer_id, id DESC)`)
}

func validCustomerTradeStatus(st string) bool {
	switch strings.TrimSpace(st) {
	case "active", "inactive", "frozen", "blacklist":
		return true
	default:
		return false
	}
}

// assertCustomerCanTrade returns error code if customer cannot place/convert sales orders.
func (s *Services) assertCustomerCanTrade(customerID int64) string {
	if customerID <= 0 {
		return "CUSTOMER_REQUIRED"
	}
	s.ensureCustomerCommercialColumns()
	var status string
	var deleted int
	err := s.DB.QueryRow(`SELECT COALESCE(status,'active'), COALESCE(is_deleted,0)
		FROM crm_customer WHERE id=?`, customerID).Scan(&status, &deleted)
	if err != nil {
		return "CUSTOMER_NOT_FOUND"
	}
	if deleted == 1 {
		return "CUSTOMER_DELETED"
	}
	switch status {
	case "active":
		return ""
	case "frozen":
		return "CUSTOMER_FROZEN"
	case "blacklist":
		return "CUSTOMER_BLACKLIST"
	case "inactive":
		return "CUSTOMER_INACTIVE"
	default:
		return "CUSTOMER_NOT_TRADABLE"
	}
}

func (s *Services) customerCreditSnapshot(customerID int64) gin.H {
	var limit float64
	_ = s.DB.QueryRow(`SELECT COALESCE(credit_limit,0) FROM crm_customer WHERE id=?`, customerID).Scan(&limit)
	var openOrders float64
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(total_amount),0) FROM sl_sales_order
		WHERE customer_id=? AND COALESCE(status,'') NOT IN ('cancelled','closed')`, customerID).Scan(&openOrders)
	var unpaidAR float64
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(amount),0) FROM fin_receipt_alert
		WHERE customer_id=? AND COALESCE(status,'') IN ('unpaid','overdue','open','pending')`, customerID).Scan(&unpaidAR)
	occupied := openOrders + unpaidAR
	available := 0.0
	unlimited := limit <= 0
	if !unlimited {
		available = limit - occupied
	}
	return gin.H{
		"credit_limit":   limit,
		"open_orders":    openOrders,
		"unpaid_ar":      unpaidAR,
		"occupied":       occupied,
		"available":      available,
		"unlimited":      unlimited,
		"exceeded":       !unlimited && occupied > limit,
	}
}

// assertCustomerCreditOK checks credit when credit_limit > 0; extraAmount is the new order total.
func (s *Services) assertCustomerCreditOK(customerID int64, extraAmount float64) (string, gin.H) {
	snap := s.customerCreditSnapshot(customerID)
	if snap["unlimited"] == true {
		return "", snap
	}
	limit, _ := snap["credit_limit"].(float64)
	occupied, _ := snap["occupied"].(float64)
	if occupied+extraAmount > limit+1e-6 {
		snap["extra_amount"] = extraAmount
		snap["projected"] = occupied + extraAmount
		return "CREDIT_EXCEEDED", snap
	}
	return "", snap
}

func (s *Services) setCustomerTradeStatus(c *gin.Context, id int64, status, action, remark string) bool {
	s.ensureCustomerCommercialColumns()
	before := s.loadCustomer(id)
	if before["id"] == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	if !validCustomerTradeStatus(status) {
		api.FailJSON(c, "INVALID_STATUS")
		return true
	}
	_, err := s.DB.Exec(`UPDATE crm_customer SET status=?, updated_at=NOW() WHERE id=? AND COALESCE(is_deleted,0)=0`, status, id)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	after := s.loadCustomer(id)
	s.writeCustomerChangeLog(c, id, action, before, after, remark)
	api.OK(c, after)
	return true
}

// ---------- ship addresses ----------

func (s *Services) rememberCustomerShipAddr(customerID int64, address, contactName, mobile string) {
	address = strings.TrimSpace(address)
	if customerID <= 0 || address == "" {
		return
	}
	s.ensureCustomerCommercialColumns()
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(`UPDATE crm_customer_ship_addr
		SET use_count = use_count + 1, last_used_at=?, updated_at=?,
			contact_name=COALESCE(NULLIF(?,''),contact_name),
			mobile=COALESCE(NULLIF(?,''),mobile)
		WHERE customer_id=? AND address=?`, now, now, contactName, mobile, customerID, address)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			return
		}
	}
	_, _ = s.DB.Exec(`INSERT INTO crm_customer_ship_addr(customer_id, address, contact_name, mobile, is_default, use_count, last_used_at, created_at, updated_at)
		VALUES(?,?,?,?,0,1,?,?,?)
		ON CONFLICT (customer_id, address) DO UPDATE SET
			use_count = crm_customer_ship_addr.use_count + 1,
			last_used_at = EXCLUDED.last_used_at,
			updated_at = EXCLUDED.updated_at,
			contact_name = COALESCE(NULLIF(EXCLUDED.contact_name,''), crm_customer_ship_addr.contact_name),
			mobile = COALESCE(NULLIF(EXCLUDED.mobile,''), crm_customer_ship_addr.mobile)`,
		customerID, address, nullStr(contactName), nullStr(mobile), now, now, now)
	_, _ = s.DB.Exec(`UPDATE crm_customer SET address=?, updated_at=?
		WHERE id=? AND COALESCE(is_deleted,0)=0
		  AND NULLIF(TRIM(COALESCE(address,'')),'') IS NULL`, address, now, customerID)
}

func (s *Services) listCustomerShipAddrs(customerID int64) []gin.H {
	s.ensureCustomerCommercialColumns()
	list := []gin.H{}
	rows, err := s.DB.Query(`SELECT id, customer_id, address, COALESCE(contact_name,''), COALESCE(mobile,''),
		COALESCE(is_default,0), COALESCE(use_count,0), COALESCE(last_used_at,''), created_at
		FROM crm_customer_ship_addr WHERE customer_id=?
		ORDER BY is_default DESC, use_count DESC, id DESC`, customerID)
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, cid int64
			var addr, contact, mobile, lastUsed, created string
			var def, useN int
			if rows.Scan(&id, &cid, &addr, &contact, &mobile, &def, &useN, &lastUsed, &created) != nil {
				continue
			}
			list = append(list, gin.H{
				"id": id, "customer_id": cid, "address": addr, "contact_name": contact, "mobile": mobile,
				"is_default": def == 1, "use_count": useN, "last_used_at": lastUsed, "created_at": created,
			})
		}
	}
	var profileAddr, profileContact, profileMobile string
	_ = s.DB.QueryRow(`SELECT COALESCE(address,''), COALESCE(contact_name,''), COALESCE(mobile,'')
		FROM crm_customer WHERE id=?`, customerID).Scan(&profileAddr, &profileContact, &profileMobile)
	profileAddr = strings.TrimSpace(profileAddr)
	if profileAddr != "" {
		found := false
		for _, it := range list {
			if strings.TrimSpace(strOr(it["address"])) == profileAddr {
				found = true
				break
			}
		}
		if !found {
			list = append([]gin.H{{
				"id": 0, "customer_id": customerID, "address": profileAddr,
				"contact_name": profileContact, "mobile": profileMobile,
				"is_default": true, "use_count": 0, "from_profile": true,
			}}, list...)
		}
	}
	return list
}

func (s *Services) handleCustomerShipAddresses(c *gin.Context, method string) bool {
	id := paramID(c)
	if id <= 0 || s.loadCustomer(id)["id"] == nil {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	s.ensureCustomerCommercialColumns()
	switch method {
	case "GET":
		list := s.listCustomerShipAddrs(id)
		api.OK(c, gin.H{"customer_id": id, "list": list, "total": len(list)})
		return true
	case "POST":
		body := bindBody(c)
		addr := strings.TrimSpace(strOr(body["address"]))
		if addr == "" {
			api.FailJSON(c, "ADDRESS_REQUIRED")
			return true
		}
		contact := strings.TrimSpace(strOr(body["contact_name"]))
		mobile := strings.TrimSpace(strOr(body["mobile"]))
		s.rememberCustomerShipAddr(id, addr, contact, mobile)
		if boolish(body["is_default"]) {
			_, _ = s.DB.Exec(`UPDATE crm_customer_ship_addr SET is_default=0 WHERE customer_id=?`, id)
			_, _ = s.DB.Exec(`UPDATE crm_customer_ship_addr SET is_default=1, updated_at=NOW() WHERE customer_id=? AND address=?`, id, addr)
			_, _ = s.DB.Exec(`UPDATE crm_customer SET address=?, contact_name=COALESCE(NULLIF(?,''),contact_name),
				mobile=COALESCE(NULLIF(?,''),mobile), updated_at=NOW() WHERE id=?`, addr, contact, mobile, id)
		}
		api.OK(c, gin.H{"customer_id": id, "list": s.listCustomerShipAddrs(id)})
		return true
	case "DELETE":
		addrID := pathInt64(c, "addrId")
		if addrID <= 0 {
			addrID = pathInt64(c, "address_id")
		}
		if addrID <= 0 {
			body := bindBody(c)
			addr := strings.TrimSpace(strOr(body["address"]))
			if addr == "" {
				api.FailJSON(c, "ID_REQUIRED")
				return true
			}
			_, _ = s.DB.Exec(`DELETE FROM crm_customer_ship_addr WHERE customer_id=? AND address=?`, id, addr)
		} else {
			_, _ = s.DB.Exec(`DELETE FROM crm_customer_ship_addr WHERE customer_id=? AND id=?`, id, addrID)
		}
		api.OK(c, gin.H{"customer_id": id, "list": s.listCustomerShipAddrs(id)})
		return true
	default:
		api.FailJSON(c, "METHOD_NOT_ALLOWED")
		return true
	}
}

// ---------- change log ----------

type customerFieldChange struct {
	Field  string `json:"field"`
	Label  string `json:"label"`
	Before string `json:"before"`
	After  string `json:"after"`
}

var customerTrackedFields = []struct {
	key, label string
}{
	{"name", "名称"},
	{"short_name", "简称"},
	{"party_kind", "主体"},
	{"status", "状态"},
	{"level", "等级"},
	{"source", "来源"},
	{"contact_name", "联系人"},
	{"mobile", "手机"},
	{"address", "地址"},
	{"uscc", "信用代码"},
	{"legal_person", "法人"},
	{"register_address", "注册地址"},
	{"invoice_title", "发票抬头"},
	{"tax_no", "税号"},
	{"bank_name", "开户行"},
	{"bank_account", "银行账号"},
	{"license_copy_url", "执照副本"},
	{"settle_method", "结算方式"},
	{"payment_days", "账期天"},
	{"credit_limit", "信用额"},
	{"logistics_remark", "物流备注"},
	{"remark", "备注"},
	{"is_public_sea", "公海"},
	{"is_locked", "锁定"},
	{"is_hidden", "隐藏"},
}

func customerFieldStr(m gin.H, key string) string {
	return supplierFieldStr(m, key)
}

func displayCustomerField(key, raw string) string {
	if raw == "" {
		return "（空）"
	}
	switch key {
	case "party_kind":
		if raw == "person" {
			return "个人"
		}
		return "企业"
	case "status":
		switch raw {
		case "active":
			return "正常"
		case "inactive":
			return "停用"
		case "frozen":
			return "冻结"
		case "blacklist":
			return "黑名单"
		}
	case "is_public_sea", "is_locked", "is_hidden":
		if raw == "1" || raw == "true" {
			return "是"
		}
		return "否"
	case "license_copy_url":
		if len(raw) > 48 {
			return "有图…" + raw[len(raw)-24:]
		}
		return "有图 " + raw
	}
	return raw
}

func diffCustomerMaps(before, after gin.H) []customerFieldChange {
	out := make([]customerFieldChange, 0)
	for _, f := range customerTrackedFields {
		b := customerFieldStr(before, f.key)
		a := customerFieldStr(after, f.key)
		if b == a {
			continue
		}
		out = append(out, customerFieldChange{
			Field: f.key, Label: f.label,
			Before: displayCustomerField(f.key, b),
			After:  displayCustomerField(f.key, a),
		})
	}
	return out
}

func (s *Services) writeCustomerChangeLog(c *gin.Context, customerID int64, action string, before, after gin.H, remark string) {
	s.ensureCustomerCommercialColumns()
	changes := diffCustomerMaps(before, after)
	if action == "create" && len(changes) == 0 && after != nil {
		for _, key := range []string{"name", "party_kind", "mobile", "status"} {
			v := customerFieldStr(after, key)
			if v == "" {
				continue
			}
			label := key
			for _, f := range customerTrackedFields {
				if f.key == key {
					label = f.label
					break
				}
			}
			changes = append(changes, customerFieldChange{
				Field: key, Label: label, Before: "（空）", After: displayCustomerField(key, v),
			})
		}
	}
	if len(changes) == 0 && (action == "update" || action == "profile") {
		return
	}
	b, _ := json.Marshal(changes)
	var uid int64
	actorName := ""
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
		actorName = strings.TrimSpace(cl.LoginName)
	}
	_, _ = s.DB.Exec(`INSERT INTO crm_customer_change_log(customer_id, action, actor_user_id, actor_name, changes_json, remark, created_at)
		VALUES(?,?,?,?,?,?,NOW())`, customerID, action, uid, nullStr(actorName), string(b), nullStr(remark))
	s.writeAuditCtx(c, "crm_customer", customerID, action, remark, before, after)
}

func (s *Services) listCustomerChangeLogs(c *gin.Context) bool {
	s.ensureCustomerCommercialColumns()
	id := paramID(c)
	if id <= 0 {
		api.FailJSON(c, "INVALID_ID")
		return true
	}
	pageNum, pageSize := sqlutil.Page(c)
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM crm_customer_change_log WHERE customer_id=?`, id).Scan(&total)
	rows, err := s.DB.Query(`SELECT id, customer_id, action, COALESCE(actor_user_id,0), COALESCE(actor_name,''),
		COALESCE(changes_json,'[]'), COALESCE(remark,''), created_at
		FROM crm_customer_change_log WHERE customer_id=? ORDER BY id DESC LIMIT ? OFFSET ?`,
		id, pageSize, (pageNum-1)*pageSize)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var lid, cid, actorID int64
		var action, actorName, changesJSON, remark, createdAt string
		if err := rows.Scan(&lid, &cid, &action, &actorID, &actorName, &changesJSON, &remark, &createdAt); err != nil {
			continue
		}
		var changes []customerFieldChange
		_ = json.Unmarshal([]byte(changesJSON), &changes)
		if changes == nil {
			changes = []customerFieldChange{}
		}
		list = append(list, gin.H{
			"id": lid, "customer_id": cid, "action": action,
			"actor_user_id": actorID, "actor_name": actorName,
			"changes": changes, "remark": remark, "created_at": createdAt,
		})
	}
	api.PageOK(c, list, total, pageNum, pageSize)
	return true
}

func (s *Services) portalBoundHint(customerID int64) bool {
	var n int
	err := s.DB.QueryRow(`SELECT COUNT(1) FROM iam_user WHERE customer_id=? AND COALESCE(is_deleted,0)=0`, customerID).Scan(&n)
	if err != nil {
		_ = s.DB.QueryRow(`SELECT COUNT(1) FROM iam_user WHERE customer_id=?`, customerID).Scan(&n)
	}
	return n > 0
}

func normalizeCustomerPartyKind(v string) string {
	v = strings.TrimSpace(strings.ToLower(v))
	if v == "person" || v == "individual" {
		return "person"
	}
	return "enterprise"
}

func boolFlagInt(body map[string]interface{}, key string) *int {
	v, ok := body[key]
	if !ok || v == nil {
		return nil
	}
	n := 0
	if boolish(v) {
		n = 1
	}
	return &n
}

func fmtCustomerCreditErr(snap gin.H) string {
	return fmt.Sprintf("CREDIT_EXCEEDED:limit=%v occupied=%v extra=%v",
		snap["credit_limit"], snap["occupied"], snap["extra_amount"])
}

// parseCustomerImportCSV parses CSV with header. Supported columns:
// code,name,short_name,contact_name,mobile,address,level,source,invoice_title,tax_no,uscc,bank_name,bank_account,party_kind,remark
func parseCustomerImportCSV(text string) []interface{} {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := []interface{}{}
	var headers []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		cols := splitCSVLine(line)
		if headers == nil {
			headers = make([]string, len(cols))
			for i, h := range cols {
				headers[i] = normalizeImportHeader(h)
			}
			continue
		}
		m := map[string]interface{}{}
		for i, h := range headers {
			if h == "" || i >= len(cols) {
				continue
			}
			m[h] = strings.TrimSpace(cols[i])
		}
		if strOr(m["name"]) == "" {
			continue
		}
		out = append(out, m)
	}
	return out
}

func normalizeImportHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.TrimPrefix(h, "\ufeff")
	switch h {
	case "名称", "客户名称", "name":
		return "name"
	case "编码", "客户编码", "code":
		return "code"
	case "简称", "short_name":
		return "short_name"
	case "联系人", "contact_name", "contact":
		return "contact_name"
	case "手机", "电话", "mobile", "phone":
		return "mobile"
	case "地址", "address":
		return "address"
	case "等级", "level":
		return "level"
	case "来源", "source":
		return "source"
	case "发票抬头", "抬头", "invoice_title":
		return "invoice_title"
	case "税号", "tax_no", "taxpayer_id":
		return "tax_no"
	case "信用代码", "uscc":
		return "uscc"
	case "开户行", "bank_name":
		return "bank_name"
	case "账号", "银行账号", "bank_account":
		return "bank_account"
	case "主体", "party_kind":
		return "party_kind"
	case "备注", "remark":
		return "remark"
	default:
		return h
	}
}

func splitCSVLine(line string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	for i := 0; i < len(line); i++ {
		ch := line[i]
		switch {
		case ch == '"':
			if inQuote && i+1 < len(line) && line[i+1] == '"' {
				cur.WriteByte('"')
				i++
			} else {
				inQuote = !inQuote
			}
		case (ch == ',' || ch == '\t') && !inQuote:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(ch)
		}
	}
	out = append(out, cur.String())
	return out
}
