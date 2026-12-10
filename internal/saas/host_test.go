package saas

import "testing"

func TestResolveTenantCodeFromHost(t *testing.T) {
	if got := ResolveTenantCodeFromHost("plant_a.example.com", "example.com"); got != "plant_a" {
		t.Fatalf("got %q", got)
	}
	if got := ResolveTenantCodeFromHost("www.example.com", "example.com"); got != "" {
		t.Fatalf("www should skip, got %q", got)
	}
	if got := ResolveTenantCodeFromHost("demo.localhost", ""); got != "demo" {
		t.Fatalf("localhost subdomain got %q", got)
	}
	if got := ResolveTenantCodeFromHost("127.0.0.1:18080", "example.com"); got != "" {
		t.Fatalf("ip should skip")
	}
}
