package biz

import "testing"

func TestCalcGateNetWeight(t *testing.T) {
	rate, deduct, net := calcGateNetWeight(1000, 5, 0, 20, 0, true, false, false)
	if rate != 0.05 || deduct != 50 || net != 930 {
		t.Fatalf("rate path: rate=%v deduct=%v net=%v", rate, deduct, net)
	}
	rate, deduct, net = calcGateNetWeight(1000, 0, 40, 10, 0, false, true, false)
	if deduct != 40 || net != 950 {
		t.Fatalf("deduct path: rate=%v deduct=%v net=%v", rate, deduct, net)
	}
	_, _, net = calcGateNetWeight(1000, 5, 0, 20, 900, true, false, true)
	if net != 900 {
		t.Fatalf("override net=%v", net)
	}
	_, _, net = calcGateNetWeight(10, 0, 8, 5, 0, false, true, false)
	if net != 0 {
		t.Fatalf("negative clamp net=%v", net)
	}
}
