package biz

import (
	"strings"

	"github.com/gin-gonic/gin"

	"erp/internal/api"
)

// Stock class product rules (P2 · 单一可用量):
//
//  raw      — 原料仓；结存按板(board_code_id)挂账；扣减只走领料/退料 PostStockMove，禁止无板出库。
//  wip      — 在制不进「可售」；经营量以 pd_process_issue（issue/returned/completed）为准，与 inv_balance 成品仓分离。
//  finished — 成品仓；可售 = on_hand − active reservation；发货只能扣可售且须走 PostStockMove。
//  other    — 废料/其他；不计可售。
//
const (
	StockClassRaw      = "raw"
	StockClassWIP      = "wip"
	StockClassFinished = "finished"
	StockClassOther    = "other"
)

// warehouseStockClass maps inv_warehouse.warehouse_type → stock class.
func warehouseStockClass(warehouseType string) string {
	switch strings.ToLower(strings.TrimSpace(warehouseType)) {
	case "raw":
		return StockClassRaw
	case "semi", "wip", "semi_finished":
		return StockClassWIP
	case "finished", "fg", "finish":
		return StockClassFinished
	default:
		return StockClassOther
	}
}

func isFinishedStockClass(class string) bool {
	return class == StockClassFinished
}

// computeAvailable is the single 可用量口径: on_hand − reserved (floored at 0).
func computeAvailable(onHand, reserved float64) float64 {
	v := onHand - reserved
	if v < 0 {
		return 0
	}
	return roundKg(v)
}

// computeSellable: only finished-class balances contribute to 可售.
func computeSellable(stockClass string, onHand, reserved float64) float64 {
	if !isFinishedStockClass(stockClass) {
		return 0
	}
	return computeAvailable(onHand, reserved)
}

// assertSellableShip enforces sales_out must hit a finished warehouse with enough sellable qty.
func (s *Services) assertSellableShip(warehouseID, productID int64, qty float64) string {
	if fail := assertShipLineage(warehouseID, productID, qty); fail != "" {
		return fail
	}
	var wtype string
	_ = s.DB.QueryRow(`SELECT COALESCE(warehouse_type,'') FROM inv_warehouse WHERE id=?`, warehouseID).Scan(&wtype)
	class := warehouseStockClass(wtype)
	if !isFinishedStockClass(class) {
		return "SELLABLE_WAREHOUSE_REQUIRED"
	}
	onHand, reserved := s.balanceOnHandReserved(warehouseID, productID)
	if qty > computeSellable(class, onHand, reserved)+kgEps {
		return "INSUFFICIENT_SELLABLE"
	}
	return ""
}

func (s *Services) balanceOnHandReserved(warehouseID, productID int64) (onHand, reserved float64) {
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM inv_balance WHERE warehouse_id=? AND product_id=?`, warehouseID, productID).Scan(&onHand)
	_ = s.DB.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM inv_reservation
		WHERE warehouse_id=? AND product_id=? AND status='active'`, warehouseID, productID).Scan(&reserved)
	return onHand, reserved
}

// sumSellableFinished totals sellable across finished warehouses (老板驾驶舱 / 可用量).
func (s *Services) sumSellableFinished() float64 {
	rows, err := s.DB.Query(`
SELECT COALESCE(w.warehouse_type,''), b.warehouse_id, b.product_id, COALESCE(SUM(b.qty),0)
FROM inv_balance b
JOIN inv_warehouse w ON w.id=b.warehouse_id
WHERE b.qty<>0
GROUP BY w.warehouse_type, b.warehouse_id, b.product_id`)
	if err != nil {
		return 0
	}
	defer rows.Close()
	var total float64
	for rows.Next() {
		var wtype string
		var wh, pid int64
		var onHand float64
		if rows.Scan(&wtype, &wh, &pid, &onHand) != nil {
			continue
		}
		class := warehouseStockClass(wtype)
		if !isFinishedStockClass(class) {
			continue
		}
		var reserved float64
		_ = s.DB.QueryRow(`SELECT COALESCE(SUM(qty),0) FROM inv_reservation
			WHERE warehouse_id=? AND product_id=? AND status='active'`, wh, pid).Scan(&reserved)
		total += computeSellable(class, onHand, reserved)
	}
	return roundKg(total)
}

// listAvailability returns on_hand / reserved / available / sellable with stock_class.
// available = on_hand − reserved（全仓统一）；sellable 仅成品仓非零。
func (s *Services) listAvailability(c *gin.Context) {
	rows, err := s.DB.Query(`
SELECT b.warehouse_id, COALESCE(w.code,''), COALESCE(w.name,''), COALESCE(w.warehouse_type,''),
  b.product_id, COALESCE(SUM(b.qty),0),
  COALESCE((SELECT SUM(r.qty) FROM inv_reservation r
    WHERE r.warehouse_id=b.warehouse_id AND r.product_id=b.product_id AND r.status='active'),0)
FROM inv_balance b
LEFT JOIN inv_warehouse w ON w.id=b.warehouse_id
GROUP BY b.warehouse_id, w.code, w.name, w.warehouse_type, b.product_id
ORDER BY b.warehouse_id, b.product_id`)
	if err != nil {
		api.FailJSON(c, "DB_ERROR")
		return
	}
	defer rows.Close()
	list := []gin.H{}
	var sellableTotal, availableTotal float64
	for rows.Next() {
		var wh, pid int64
		var code, name, wtype string
		var onHand, reserved float64
		if rows.Scan(&wh, &code, &name, &wtype, &pid, &onHand, &reserved) != nil {
			continue
		}
		class := warehouseStockClass(wtype)
		avail := computeAvailable(onHand, reserved)
		sellable := computeSellable(class, onHand, reserved)
		availableTotal += avail
		sellableTotal += sellable
		list = append(list, gin.H{
			"warehouse_id":   wh,
			"warehouse_code": code,
			"warehouse_name": name,
			"warehouse_type": wtype,
			"stock_class":    class,
			"product_id":     pid,
			"on_hand":        roundKg(onHand),
			"reserved":       roundKg(reserved),
			"available":      avail,
			"sellable":       sellable,
			"is_sellable":    isFinishedStockClass(class),
		})
	}
	api.OK(c, gin.H{
		"list": list,
		"total": len(list),
		"policy": gin.H{
			"available": "on_hand - reserved (>=0)",
			"sellable":  "finished warehouse only: on_hand - reserved (>=0)",
			"raw":       "board-bound; deduct via board issue / PostStockMove",
			"wip":       "pd_process_issue custody; not sellable",
			"finished":  "sales_out via PostStockMove only",
		},
		"summary": gin.H{
			"available_total": roundKg(availableTotal),
			"sellable_total":  roundKg(sellableTotal),
		},
	})
}
