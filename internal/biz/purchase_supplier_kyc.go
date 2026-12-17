package biz

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func (s *Services) ensureSupplierKYCColumns() {
	for _, stmt := range []string{
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS party_kind TEXT NOT NULL DEFAULT 'enterprise'`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS mobile TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_no TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_front_url TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS id_card_back_url TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS bank_card_front_url TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS origin TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS default_unit_price DOUBLE PRECISION NOT NULL DEFAULT 0`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS source_farmer_id BIGINT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS legal_mobile TEXT`,
		`ALTER TABLE pur_supplier ADD COLUMN IF NOT EXISTS license_copy_url TEXT`,
		`ALTER TABLE pur_weigh_ticket ADD COLUMN IF NOT EXISTS supplier_id BIGINT`,
		`ALTER TABLE pur_farmer_settlement ADD COLUMN IF NOT EXISTS supplier_id BIGINT`,
		// v1.0.38：仅挂 supplier 时允许 farmer_id 为空（个人供应商无 source_farmer）
		`ALTER TABLE pur_weigh_ticket ALTER COLUMN farmer_id DROP NOT NULL`,
		`CREATE INDEX IF NOT EXISTS idx_pur_supplier_party_mobile ON pur_supplier(party_kind, mobile)`,
		`CREATE INDEX IF NOT EXISTS idx_pur_weigh_ticket_supplier ON pur_weigh_ticket(supplier_id)`,
	} {
		_, _ = s.DB.Exec(stmt)
	}
}

func normalizePartyKind(v string) string {
	v = strings.ToLower(strings.TrimSpace(v))
	if v == "person" || v == "individual" || v == "personal" {
		return "person"
	}
	return "enterprise"
}

// validateSupplierKYC returns error code when required KYC missing.
func validateSupplierKYC(partyKind string, body map[string]interface{}) string {
	if partyKind == "person" {
		mobile := normalizeMobile(strOrDef(body["mobile"], strOr(body["legal_mobile"])))
		if mobile == "" {
			return "MOBILE_REQUIRED"
		}
		if !validMobileCN(mobile) {
			return "MOBILE_INVALID"
		}
		front := strings.TrimSpace(strOr(body["id_card_front_url"]))
		back := strings.TrimSpace(strOr(body["id_card_back_url"]))
		if front == "" || back == "" {
			return "ID_CARD_PHOTO_REQUIRED"
		}
		return ""
	}
	legalMobile := normalizeMobile(strOrDef(body["legal_mobile"], strOr(body["mobile"])))
	if legalMobile == "" {
		return "LEGAL_MOBILE_REQUIRED"
	}
	if !validMobileCN(legalMobile) {
		return "MOBILE_INVALID"
	}
	lic := strings.TrimSpace(strOr(body["license_copy_url"]))
	if lic == "" {
		return "LICENSE_COPY_REQUIRED"
	}
	return ""
}

// mergeSupplierKYCBody 更新时：请求空字段沿用库中已有证照/手机，避免 Admin 全量提交空 URL 误判 KYC 失败。
func mergeSupplierKYCBody(body, before map[string]interface{}) map[string]interface{} {
	out := make(map[string]interface{}, len(body)+8)
	for k, v := range body {
		out[k] = v
	}
	if before == nil {
		return out
	}
	for _, k := range []string{
		"mobile", "legal_mobile",
		"id_card_front_url", "id_card_back_url",
		"bank_card_front_url", "license_copy_url",
	} {
		if strings.TrimSpace(strOr(out[k])) != "" {
			continue
		}
		if v := strings.TrimSpace(strOr(before[k])); v != "" {
			out[k] = v
		}
	}
	return out
}

func (s *Services) allocSupplierCode(prefix string) string {
	return fmt.Sprintf("%s%s", prefix, time.Now().Format("060102150405"))
}

// ensureSupplierForWeigh 过磅建单：按手机匹配个人供应商，否则新建 party_kind=person（不再写 pur_farmer）。
func (s *Services) ensureSupplierForWeigh(name, mobile, origin string) (int64, error) {
	s.ensureSupplierKYCColumns()
	name = strings.TrimSpace(name)
	mobile = normalizeMobile(mobile)
	origin = strings.TrimSpace(origin)
	if name == "" {
		return 0, fmt.Errorf("name required")
	}
	if mobile != "" {
		var id int64
		_ = s.DB.QueryRow(`SELECT id FROM pur_supplier WHERE COALESCE(is_deleted,0)=0 AND party_kind='person'
			AND mobile=? AND status IN ('qualified','active','potential') ORDER BY id LIMIT 1`, mobile).Scan(&id)
		if id > 0 {
			return id, nil
		}
		// 兼容：旧 farmer 已迁入但手机匹配失败时按 source 不再查；直接建
	}
	code := s.allocSupplierCode("SP")
	status := "qualified"
	res, err := s.DB.Exec(`INSERT INTO pur_supplier(code, name, supplier_type, status, party_kind, mobile, origin, default_unit_price, remark)
		VALUES(?,?,'raw',?,'person',?,?,0,'')`, code, name, status, nullStr(mobile), nullStr(origin))
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	if id == 0 {
		_ = s.DB.QueryRow(`SELECT id FROM pur_supplier WHERE code=?`, code).Scan(&id)
	}
	if id > 0 && origin != "" {
		s.rememberSupplierOriginAddr(id, origin)
	}
	return id, nil
}

// resolveWeighSupplierID 解析过磅供应商：优先 supplier_id，其次 farmer→source，再次按手机/姓名新建个人供应商。
// 返回 supplierID；farmerID 为兼容回写（source_farmer_id 或 0）。
func (s *Services) resolveWeighSupplierID(body map[string]interface{}, partyName, partyMobile, origin string) (supplierID, farmerID int64, err error) {
	s.ensureSupplierKYCColumns()
	supplierID, _ = asInt64(body["supplier_id"])
	farmerID, _ = asInt64(body["farmer_id"])
	// 过渡：客户端仍把供应商 id 填在 farmer_id 时，优先按供应商解析
	if supplierID == 0 && farmerID > 0 && s.supplierExists(farmerID) {
		supplierID = farmerID
		farmerID = 0
	}
	if supplierID > 0 {
		if !s.supplierExists(supplierID) {
			return 0, 0, fmt.Errorf("SUPPLIER_NOT_FOUND")
		}
		_ = s.DB.QueryRow(`SELECT COALESCE(source_farmer_id,0) FROM pur_supplier WHERE id=?`, supplierID).Scan(&farmerID)
		return supplierID, farmerID, nil
	}
	if farmerID > 0 {
		_ = s.DB.QueryRow(`SELECT id FROM pur_supplier WHERE source_farmer_id=? AND COALESCE(is_deleted,0)=0 ORDER BY id LIMIT 1`, farmerID).Scan(&supplierID)
		if supplierID > 0 {
			return supplierID, farmerID, nil
		}
		// 未迁移的旧 farmer：现场建供应商并挂 source_farmer_id
		var name, mobile, orig string
		_ = s.DB.QueryRow(`SELECT name, COALESCE(mobile,''), COALESCE(origin,'') FROM pur_farmer WHERE id=?`, farmerID).
			Scan(&name, &mobile, &orig)
		if name == "" {
			name = partyName
		}
		if mobile == "" {
			mobile = partyMobile
		}
		if orig == "" {
			orig = origin
		}
		supplierID, err = s.ensureSupplierForWeigh(name, mobile, orig)
		if err != nil {
			return 0, 0, err
		}
		_, _ = s.DB.Exec(`UPDATE pur_supplier SET source_farmer_id=? WHERE id=? AND COALESCE(source_farmer_id,0)=0`, farmerID, supplierID)
		return supplierID, farmerID, nil
	}
	supplierID, err = s.ensureSupplierForWeigh(partyName, partyMobile, origin)
	if err != nil {
		return 0, 0, err
	}
	_ = s.DB.QueryRow(`SELECT COALESCE(source_farmer_id,0) FROM pur_supplier WHERE id=?`, supplierID).Scan(&farmerID)
	return supplierID, farmerID, nil
}

func (s *Services) handlePurchaseOCR(c *gin.Context, kind string) bool {
	switch kind {
	case "business-license":
		return s.respondBusinessLicenseOCR(c)
	default:
		return s.respondIDCardOCR(c)
	}
}

func (s *Services) syncSupplierBusinessLicense(supplierID int64, licenseNo, attachmentURL string) {
	if supplierID <= 0 || attachmentURL == "" {
		return
	}
	var exist int64
	_ = s.DB.QueryRow(`SELECT id FROM pur_supplier_license WHERE supplier_id=? AND license_type='business_license' ORDER BY id LIMIT 1`, supplierID).Scan(&exist)
	if exist > 0 {
		_, _ = s.DB.Exec(`UPDATE pur_supplier_license SET license_no=COALESCE(NULLIF(?,''),license_no), attachment_url=? WHERE id=?`,
			licenseNo, attachmentURL, exist)
		return
	}
	_, _ = s.DB.Exec(`INSERT INTO pur_supplier_license(supplier_id, license_type, license_no, attachment_url)
		VALUES(?,'business_license',?,?)`, supplierID, licenseNo, attachmentURL)
}
