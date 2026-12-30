package biz

import (
	"encoding/csv"
	"io"
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

const employeeImportTemplateCSV = "工号,姓名,手机,身份证,用工类型,工种备注,部门编号,银行卡,税号,计薪方式,日工资\n,张三,13800138000,110101199001011234,计件工,去皮,,6222000011112222,,,\n"

func employeeImportTemplate() string {
	return "\ufeff" + employeeImportTemplateCSV
}

func normalizeEmployeeImportHeader(h string) string {
	h = strings.TrimSpace(strings.ToLower(h))
	h = strings.TrimPrefix(h, "\ufeff")
	switch h {
	case "工号", "emp_no", "员工编号":
		return "emp_no"
	case "姓名", "name":
		return "name"
	case "手机", "电话", "mobile", "phone":
		return "mobile"
	case "身份证", "身份证号", "id_card_no", "id_card":
		return "id_card_no"
	case "用工类型", "类型", "emp_type":
		return "emp_type"
	case "工种备注", "岗位", "job_title":
		return "job_title"
	case "部门编号", "部门", "dept_id":
		return "dept_id"
	case "银行卡", "银行账号", "bank_account":
		return "bank_account"
	case "税号", "tax_no":
		return "tax_no"
	case "计薪方式", "pay_type":
		return "pay_type"
	case "日工资", "日薪", "daily_rate":
		return "daily_rate"
	case "登录账号", "login_name":
		return "login_name"
	default:
		return h
	}
}

func parseEmployeeImportCSV(text string) ([]map[string]interface{}, []gin.H) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.TrimPrefix(text, "\ufeff")
	r := csv.NewReader(strings.NewReader(text))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	headers := []string{}
	rows := []map[string]interface{}{}
	errs := []gin.H{}
	lineNo := 0
	for {
		cols, err := r.Read()
		if err == io.EOF {
			break
		}
		lineNo++
		if err != nil {
			errs = append(errs, gin.H{"line": lineNo, "error": "CSV_PARSE_ERROR"})
			continue
		}
		empty := true
		for _, c := range cols {
			if strings.TrimSpace(c) != "" {
				empty = false
				break
			}
		}
		if empty {
			continue
		}
		if len(headers) == 0 {
			headers = make([]string, len(cols))
			for i, h := range cols {
				headers[i] = normalizeEmployeeImportHeader(h)
			}
			continue
		}
		m := map[string]interface{}{"_line": lineNo}
		for i, h := range headers {
			if h == "" || i >= len(cols) {
				continue
			}
			m[h] = strings.TrimSpace(cols[i])
		}
		rows = append(rows, m)
	}
	if len(headers) == 0 {
		errs = append(errs, gin.H{"line": 1, "error": "HEADER_REQUIRED"})
	}
	return rows, errs
}

func validateEmployeeImportRow(m map[string]interface{}) string {
	if strings.TrimSpace(strOr(m["name"])) == "" {
		return "NAME_REQUIRED"
	}
	idCard := normalizeIDCard(strOr(m["id_card_no"]))
	if idCard == "" {
		return "ID_CARD_REQUIRED"
	}
	if !validIDCardCN(idCard) {
		return "ID_CARD_INVALID"
	}
	mobile := normalizeMobile(strOr(m["mobile"]))
	if mobile == "" {
		return "MOBILE_REQUIRED"
	}
	if !validMobileCN(mobile) {
		return "MOBILE_INVALID"
	}
	if typ := strings.TrimSpace(strOr(m["emp_type"])); typ != "" {
		if _, ok := normalizeEmpType(typ); !ok {
			return "INVALID_EMP_TYPE"
		}
	}
	return ""
}

func (s *Services) handleEmployeeImports(c *gin.Context, method string) bool {
	if method == "GET" {
		api.OK(c, gin.H{
			"filename": "employee_import_template.csv",
			"template": employeeImportTemplate(),
			"columns":  []string{"工号", "姓名", "手机", "身份证", "用工类型", "工种备注", "部门编号", "银行卡", "税号", "计薪方式", "日工资"},
			"required": []string{"姓名", "手机", "身份证"},
		})
		return true
	}
	return s.batchImportEmployees(c)
}

func (s *Services) batchImportEmployees(c *gin.Context) bool {
	body := bindBody(c)
	raw := []interface{}{}
	if rows, ok := body["rows"].([]interface{}); ok {
		raw = rows
	}
	parseErrs := []gin.H{}
	if csvText := strings.TrimSpace(strOrDef(body["csv"], strOr(body["text"]))); csvText != "" {
		parsed, errs := parseEmployeeImportCSV(csvText)
		parseErrs = append(parseErrs, errs...)
		for _, m := range parsed {
			raw = append(raw, m)
		}
	}
	if len(raw) == 0 && len(parseErrs) == 0 {
		api.FailJSON(c, "ROWS_REQUIRED")
		return true
	}
	autoOpen := boolOr(body["auto_open_account"], false)
	created, skipped := 0, 0
	errors := append([]gin.H{}, parseErrs...)
	ids := []int64{}
	for i, item := range raw {
		m, _ := item.(map[string]interface{})
		line := i + 1
		if m != nil {
			if v, ok := asInt64(m["_line"]); ok && v > 0 {
				line = int(v)
			}
		}
		if m == nil {
			skipped++
			errors = append(errors, gin.H{"index": i, "line": line, "error": "INVALID_ROW"})
			continue
		}
		if msg := validateEmployeeImportRow(m); msg != "" {
			skipped++
			errors = append(errors, gin.H{"index": i, "line": line, "emp_no": strOr(m["emp_no"]), "name": strOr(m["name"]), "error": msg})
			continue
		}
		if _, ok := m["emp_type"]; !ok || strings.TrimSpace(strOr(m["emp_type"])) == "" {
			m["emp_type"] = "piece"
		} else if code, ok := normalizeEmpType(strOr(m["emp_type"])); ok {
			m["emp_type"] = code
		}
		if _, ok := m["status"]; !ok {
			m["status"] = "active"
		}
		id, errMsg := s.createEmployeeFromBody(m, strOrDef(m["status"], "active"))
		if errMsg != "" {
			skipped++
			errors = append(errors, gin.H{"index": i, "line": line, "emp_no": strOr(m["emp_no"]), "name": strOr(m["name"]), "error": errMsg})
			continue
		}
		created++
		ids = append(ids, id)
		if autoOpen {
			_, _, _ = s.openAccountForEmployeeEx(id, "[]", strOr(m["login_name"]), strOr(m["password"]))
		}
	}
	api.OK(c, gin.H{
		"created": created, "skipped": skipped, "errors": errors, "ids": ids, "total": len(raw),
		"success_count": created, "fail_count": skipped + len(parseErrs),
	})
	return true
}
