package mes

import (
	"testing"

	"erp/internal/apigen"
)

func TestOwnsCombinedServesMES(t *testing.T) {
	if !apigen.Owns("combined", "/api/v1/production/station-flows") {
		t.Fatal("combined should own MES station routes")
	}
	if !apigen.Owns("", "/api/v1/purchase/weigh-tickets") {
		t.Fatal("empty role should behave as combined")
	}
}
