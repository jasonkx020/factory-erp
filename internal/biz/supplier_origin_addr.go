package biz

import (
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

func (s *Services) ensureSupplierOriginAddrTable() {
	_, _ = s.DB.Exec(`CREATE TABLE IF NOT EXISTS pur_supplier_origin_addr (
		id BIGSERIAL PRIMARY KEY,
		supplier_id BIGINT NOT NULL,
		address TEXT NOT NULL,
		is_default INTEGER NOT NULL DEFAULT 0,
		use_count INTEGER NOT NULL DEFAULT 0,
		last_used_at TEXT,
		created_at TEXT NOT NULL DEFAULT NOW(),
		updated_at TEXT NOT NULL DEFAULT NOW(),
		UNIQUE(supplier_id, address)
	)`)
	_, _ = s.DB.Exec(`CREATE INDEX IF NOT EXISTS idx_pur_supplier_origin_addr_sid ON pur_supplier_origin_addr(supplier_id)`)
}

// rememberSupplierOriginAddr upserts a supplier origin address and bumps use_count.
// Empty address is ignored (供应商可以没有产地关联).
func (s *Services) rememberSupplierOriginAddr(supplierID int64, address string) {
	address = strings.TrimSpace(address)
	if supplierID <= 0 || address == "" {
		return
	}
	s.ensureSupplierOriginAddrTable()
	now := time.Now().Format("2006-01-02 15:04:05")
	res, err := s.DB.Exec(`UPDATE pur_supplier_origin_addr
		SET use_count = use_count + 1, last_used_at=?, updated_at=?
		WHERE supplier_id=? AND address=?`, now, now, supplierID, address)
	if err == nil {
		if n, _ := res.RowsAffected(); n > 0 {
			return
		}
	}
	_, _ = s.DB.Exec(`INSERT INTO pur_supplier_origin_addr(supplier_id, address, is_default, use_count, last_used_at, created_at, updated_at)
		VALUES(?,?,0,1,?,?,?)
		ON CONFLICT (supplier_id, address) DO UPDATE SET
			use_count = pur_supplier_origin_addr.use_count + 1,
			last_used_at = EXCLUDED.last_used_at,
			updated_at = EXCLUDED.updated_at`,
		supplierID, address, now, now, now)

	// 档案单字段 origin 为空时回写首条，兼容旧读法
	_, _ = s.DB.Exec(`UPDATE pur_supplier SET origin=?, updated_at=?
		WHERE id=? AND COALESCE(is_deleted,0)=0
		  AND NULLIF(TRIM(COALESCE(origin,'')),'') IS NULL`, address, now, supplierID)
}

func (s *Services) listSupplierOriginAddrs(supplierID int64) []gin.H {
	s.ensureSupplierOriginAddrTable()
	list := []gin.H{}
	rows, err := s.DB.Query(`SELECT id, supplier_id, address, COALESCE(is_default,0), COALESCE(use_count,0),
		COALESCE(last_used_at,''), created_at
		FROM pur_supplier_origin_addr WHERE supplier_id=?
		ORDER BY is_default DESC, use_count DESC, id DESC`, supplierID)
	if err == nil && rows != nil {
		defer rows.Close()
		for rows.Next() {
			var id, sid int64
			var addr, lastUsed, created string
			var def, useN int
			if rows.Scan(&id, &sid, &addr, &def, &useN, &lastUsed, &created) != nil {
				continue
			}
			list = append(list, gin.H{
				"id": id, "supplier_id": sid, "address": addr,
				"is_default": def == 1, "use_count": useN,
				"last_used_at": lastUsed, "created_at": created,
			})
		}
	}
	// 兼容：档案 origin 尚未迁入关联表时补一条只读选项
	var profileOrigin string
	_ = s.DB.QueryRow(`SELECT COALESCE(origin,'') FROM pur_supplier WHERE id=?`, supplierID).Scan(&profileOrigin)
	profileOrigin = strings.TrimSpace(profileOrigin)
	if profileOrigin != "" {
		found := false
		for _, it := range list {
			if strings.TrimSpace(strOr(it["address"])) == profileOrigin {
				found = true
				break
			}
		}
		if !found {
			list = append([]gin.H{{
				"id": 0, "supplier_id": supplierID, "address": profileOrigin,
				"is_default": true, "use_count": 0, "from_profile": true,
			}}, list...)
		}
	}
	return list
}

func (s *Services) handleSupplierOriginAddresses(c *gin.Context, method string) bool {
	id := paramID(c)
	if id <= 0 || !s.supplierExists(id) {
		api.FailJSON(c, "NOT_FOUND")
		return true
	}
	s.ensureSupplierOriginAddrTable()

	switch method {
	case "GET":
		list := s.listSupplierOriginAddrs(id)
		api.OK(c, gin.H{"supplier_id": id, "list": list, "total": len(list)})
		return true
	case "POST":
		body := bindBody(c)
		addr := strings.TrimSpace(strOrDef(body["address"], strOr(body["origin"])))
		if addr == "" {
			api.FailJSON(c, "ADDRESS_REQUIRED")
			return true
		}
		s.rememberSupplierOriginAddr(id, addr)
		if boolish(body["is_default"]) {
			_, _ = s.DB.Exec(`UPDATE pur_supplier_origin_addr SET is_default=0 WHERE supplier_id=?`, id)
			_, _ = s.DB.Exec(`UPDATE pur_supplier_origin_addr SET is_default=1, updated_at=NOW() WHERE supplier_id=? AND address=?`, id, addr)
			_, _ = s.DB.Exec(`UPDATE pur_supplier SET origin=?, updated_at=NOW() WHERE id=?`, addr, id)
		}
		api.OK(c, gin.H{"supplier_id": id, "list": s.listSupplierOriginAddrs(id)})
		return true
	case "DELETE":
		addrID := pathInt64(c, "addrId")
		if addrID <= 0 {
			addrID = pathInt64(c, "address_id")
		}
		if addrID <= 0 {
			// allow delete by address text
			body := bindBody(c)
			addr := strings.TrimSpace(strOr(body["address"]))
			if addr == "" {
				api.FailJSON(c, "ID_REQUIRED")
				return true
			}
			_, _ = s.DB.Exec(`DELETE FROM pur_supplier_origin_addr WHERE supplier_id=? AND address=?`, id, addr)
		} else {
			_, _ = s.DB.Exec(`DELETE FROM pur_supplier_origin_addr WHERE supplier_id=? AND id=?`, id, addrID)
		}
		api.OK(c, gin.H{"supplier_id": id, "list": s.listSupplierOriginAddrs(id)})
		return true
	default:
		api.FailJSON(c, "METHOD_NOT_ALLOWED")
		return true
	}
}

func boolish(v interface{}) bool {
	switch t := v.(type) {
	case bool:
		return t
	case float64:
		return t != 0
	case int:
		return t != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(t))
		return s == "1" || s == "true" || s == "yes"
	default:
		return false
	}
}

func pathInt64(c *gin.Context, key string) int64 {
	v := strings.TrimSpace(c.Param(key))
	if v == "" {
		return 0
	}
	n, _ := parseInt(v)
	return int64(n)
}
