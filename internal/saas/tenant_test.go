package saas

import "testing"

func TestNormalizePlan(t *testing.T) {
	if NormalizePlan("") != "lean" {
		t.Fatalf("default want lean")
	}
	if NormalizePlan("FULL") != "full" {
		t.Fatalf("want full")
	}
	if NormalizePlan("lean") != "lean" {
		t.Fatalf("want lean")
	}
}
