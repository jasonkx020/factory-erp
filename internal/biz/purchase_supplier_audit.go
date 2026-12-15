package biz

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
	"erp/internal/middleware"
	"erp/internal/persistence/sqlutil"
)

type supplierFieldChange struct {
	Field  string `json:"field"`
	Label  string `json:"label"`
	Before string `json:"before"`
	After  string `json:"after"`
}

var supplierTrackedFields = []struct {
	key, label string
}{
	{"name", "名称"},
	{"short_name", "简称"},
	{"party_kind", "主体"},
	{"supplier_type", "类型"},
	{"status", "状态"},
	{"rating", "等级"},
	{"is_preferred", "首选"},
	{"mobile", "手机"},
	{"legal_mobile", "法人手机"},
	{"id_card_no", "身份证号"},
	{"id_card_front_url", "身份证正面"},
	{"id_card_back_url", "身份证反面"},
	{"bank_card_front_url", "银行卡正面"},
	{"license_copy_url", "执照副本"},
	{"origin", "产地"},
	{"default_unit_price", "默认单价"},
	{"uscc", "信用代码"},
	{"legal_person", "法人"},
	{"register_address", "注册地址"},
	{"bank_name", "开户行"},
	{"bank_account", "银行账号"},
	{"settle_method", "结算方式"},
	{"payment_days", "账期天"},
	{"currency", "币种"},
	{"tax_no", "税号"},
	{"invoice_title", "发票抬头"},
	{"lead_time_days", "交期天"},
	{"moq", "MOQ"},
	{"remark", "备注"},
}

func supplierFieldStr(m gin.H, key string) string {
	if m == nil {
		return ""
	}
	v, ok := m[key]
	if !ok || v == nil {
		return ""
	}
	switch t := v.(type) {
	case string:
		return strings.TrimSpace(t)
	case float64:
		if t == float64(int64(t)) {
			return fmt.Sprintf("%d", int64(t))
		}
		return strings.TrimRight(strings.TrimRight(fmt.Sprintf("%.4f", t), "0"), ".")
	case int64:
		return fmt.Sprintf("%d", t)
	case int:
		return fmt.Sprintf("%d", t)
	case bool:
		if t {
			return "1"
		}
		return "0"
	default:
		return strings.TrimSpace(fmt.Sprint(t))
	}
}

func displaySupplierField(key, raw string) string {
	if raw == "" {
		return "（空）"
	}
	switch key {
	case "id_card_front_url", "id_card_back_url", "bank_card_front_url", "license_copy_url":
		if len(raw) > 48 {
			return "有图…" + raw[len(raw)-24:]
		}
		return "有图 " + raw
	case "party_kind":
		if raw == "person" {
			return "个人"
		}
		if raw == "enterprise" {
			return "企业"
		}
	case "status":
		switch raw {
		case "potential":
			return "潜在"
		case "qualified", "active":
			return "合格"
		case "frozen":
			return "冻结"
		case "blacklist":
			return "黑名单"
		case "eliminated":
			return "淘汰"
		}
	case "is_preferred":
		if raw == "1" || raw == "true" {
			return "是"
		}
		return "否"
	}
	return raw
}

func diffSupplierMaps(before, after gin.H) []supplierFieldChange {
	out := make([]supplierFieldChange, 0)
	for _, f := range supplierTrackedFields {
		b := supplierFieldStr(before, f.key)
		a := supplierFieldStr(after, f.key)
		if b == a {
			continue
		}
		out = append(out, supplierFieldChange{
			Field:  f.key,
			Label:  f.label,
			Before: displaySupplierField(f.key, b),
			After:  displaySupplierField(f.key, a),
		})
	}
	return out
}

func (s *Services) ensureSupplierChangeLogTable() {
	_, _ = s.DB.Exec(`CREATE TABLE IF NOT EXISTS pur_supplier_change_log (
		id BIGSERIAL PRIMARY KEY,
		supplier_id BIGINT NOT NULL,
		action TEXT NOT NULL,
		actor_user_id BIGINT,
		actor_name TEXT,
		changes_json TEXT NOT NULL DEFAULT '[]',
		remark TEXT,
		created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
	)`)
	_, _ = s.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_pur_supplier_chg_sid ON pur_supplier_change_log(supplier_id, id DESC)`)
}

func (s *Services) writeSupplierChangeLog(c *gin.Context, supplierID int64, action string, before, after gin.H, remark string) {
	s.ensureSupplierChangeLogTable()
	changes := diffSupplierMaps(before, after)
	if action == "create" && len(changes) == 0 && after != nil {
		// 新建：记关键摘要字段
		for _, key := range []string{"name", "party_kind", "mobile", "status"} {
			v := supplierFieldStr(after, key)
			if v == "" {
				continue
			}
			label := key
			for _, f := range supplierTrackedFields {
				if f.key == key {
					label = f.label
					break
				}
			}
			changes = append(changes, supplierFieldChange{
				Field:  key,
				Label:  label,
				Before: "（空）",
				After:  displaySupplierField(key, v),
			})
		}
	}
	if len(changes) == 0 && action == "update" {
		return
	}
	b, _ := json.Marshal(changes)
	var uid int64
	actorName := ""
	if cl := middleware.Claims(c); cl != nil {
		uid = cl.UserID
		actorName = strings.TrimSpace(cl.LoginName)
	}
	_, _ = s.DB.Exec(`INSERT INTO pur_supplier_change_log(supplier_id, action, actor_user_id, actor_name, changes_json, remark, created_at)
		VALUES(?,?,?,?,?,?,NOW())`, supplierID, action, uid, nullStr(actorName), string(b), nullStr(remark))
	s.writeAuditCtx(c, "pur_supplier", supplierID, action, remark, before, after)
}

func (s *Services) listSupplierChangeLogs(c *gin.Context) bool {
	s.ensureSupplierChangeLogTable()
	id := paramID(c)
	if id <= 0 {
		api.FailJSON(c, "INVALID_ID")
		return true
	}
	pageNum, pageSize := sqlutil.Page(c)
	var total int
	_ = s.DB.QueryRow(`SELECT COUNT(1) FROM pur_supplier_change_log WHERE supplier_id=?`, id).Scan(&total)
	rows, err := s.DB.Query(`SELECT id, supplier_id, action, COALESCE(actor_user_id,0), COALESCE(actor_name,''),
		COALESCE(changes_json,'[]'), COALESCE(remark,''), created_at
		FROM pur_supplier_change_log WHERE supplier_id=? ORDER BY id DESC LIMIT ? OFFSET ?`,
		id, pageSize, (pageNum-1)*pageSize)
	if err != nil {
		api.FailJSON(c, "DB_ERROR:"+err.Error())
		return true
	}
	defer rows.Close()
	list := []gin.H{}
	for rows.Next() {
		var lid, sid, actorID int64
		var action, actorName, changesJSON, remark, createdAt string
		if err := rows.Scan(&lid, &sid, &action, &actorID, &actorName, &changesJSON, &remark, &createdAt); err != nil {
			continue
		}
		var changes []supplierFieldChange
		_ = json.Unmarshal([]byte(changesJSON), &changes)
		if changes == nil {
			changes = []supplierFieldChange{}
		}
		list = append(list, gin.H{
			"id":            lid,
			"supplier_id":   sid,
			"action":        action,
			"actor_user_id": actorID,
			"actor_name":    actorName,
			"changes":       changes,
			"remark":        remark,
			"created_at":    createdAt,
		})
	}
	api.PageOK(c, list, total, pageNum, pageSize)
	return true
}
