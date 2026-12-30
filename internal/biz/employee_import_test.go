package biz

import "testing"

func TestParseEmployeeImportCSV(t *testing.T) {
	text := "姓名,手机,身份证,用工类型\n张三,13800138000,110101199001011234,计件工\n,,,\n李四,13900139000,bad,临时工\n"
	rows, errs := parseEmployeeImportCSV(text)
	if len(errs) != 0 {
		t.Fatalf("unexpected parse errors: %+v", errs)
	}
	if len(rows) != 2 {
		t.Fatalf("want 2 data rows, got %d", len(rows))
	}
	if strOr(rows[0]["name"]) != "张三" || strOr(rows[0]["id_card_no"]) != "110101199001011234" {
		t.Fatalf("first row mismatch: %+v", rows[0])
	}
	if msg := validateEmployeeImportRow(rows[0]); msg != "" {
		t.Fatalf("valid row rejected: %s", msg)
	}
	if msg := validateEmployeeImportRow(rows[1]); msg != "ID_CARD_INVALID" {
		t.Fatalf("want ID_CARD_INVALID, got %s", msg)
	}
}

func TestValidateEmployeeImportRowRequired(t *testing.T) {
	if msg := validateEmployeeImportRow(map[string]interface{}{"name": "王五"}); msg != "ID_CARD_REQUIRED" {
		t.Fatalf("got %s", msg)
	}
}
