package cassava

import "testing"

func TestCapabilities(t *testing.T) {
	m := &Module{}
	caps := m.Capabilities()
	if len(caps) < 4 {
		t.Fatalf("expected core MES capabilities, got %v", caps)
	}
	if m.Industry() != "cassava" {
		t.Fatalf("industry=%s", m.Industry())
	}
}
