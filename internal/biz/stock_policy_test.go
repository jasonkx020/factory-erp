package biz

import "testing"

func TestWarehouseStockClass(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"raw", StockClassRaw},
		{"semi", StockClassWIP},
		{"wip", StockClassWIP},
		{"finished", StockClassFinished},
		{"fg", StockClassFinished},
		{"scrap", StockClassOther},
		{"", StockClassOther},
	}
	for _, c := range cases {
		if got := warehouseStockClass(c.in); got != c.want {
			t.Fatalf("warehouseStockClass(%q)=%q want %q", c.in, got, c.want)
		}
	}
}

func TestComputeAvailableSellable(t *testing.T) {
	if got := computeAvailable(100, 30); got != 70 {
		t.Fatalf("available want 70 got %v", got)
	}
	if got := computeAvailable(10, 30); got != 0 {
		t.Fatalf("available floor want 0 got %v", got)
	}
	if got := computeSellable(StockClassFinished, 100, 25); got != 75 {
		t.Fatalf("sellable finished want 75 got %v", got)
	}
	if got := computeSellable(StockClassRaw, 100, 0); got != 0 {
		t.Fatalf("raw must not be sellable")
	}
	if got := computeSellable(StockClassWIP, 50, 0); got != 0 {
		t.Fatalf("wip must not be sellable")
	}
}
