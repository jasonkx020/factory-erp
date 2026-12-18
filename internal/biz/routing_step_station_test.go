package biz

import "testing"

func TestCompileProcessStepsStationIO(t *testing.T) {
	doc := &flowGraphDoc{
		Nodes: []flowGraphNode{
			{ID: "start", Type: "start"},
			{ID: "ps1", Type: "process_step", Data: map[string]interface{}{
				"process_id": 8, "label": "入库-原料", "auto_stock_in": true, "warehouse_id": 1,
				"tool_names": "叉车", "input_product_id": 1, "output_product_id": 1, "default_exit": "warehouse",
			}},
			{ID: "ps2", Type: "process_step", Data: map[string]interface{}{
				"process_id": 9, "label": "入库-半成品库", "auto_stock_in": true, "warehouse_id": 2,
				"input_product_id": 1, "output_product_id": 2, "sku_change": true,
			}},
			{ID: "end", Type: "end"},
		},
		Edges: []flowGraphEdge{
			{ID: "e1", Source: "start", Target: "ps1", Data: map[string]interface{}{"is_default": true}},
			{ID: "e2", Source: "ps1", Target: "ps2", Data: map[string]interface{}{"is_default": true}},
			{ID: "e3", Source: "ps2", Target: "end", Data: map[string]interface{}{"is_default": true}},
		},
	}
	steps, errMsg := compileProcessSteps(doc)
	if errMsg != "" {
		t.Fatalf("compile: %s", errMsg)
	}
	if len(steps) != 2 {
		t.Fatalf("steps=%d", len(steps))
	}
	if steps[0].ToolNames != "叉车" || steps[0].InputProductID != 1 || steps[0].DefaultExit != "warehouse" {
		t.Fatalf("step1 station: %+v", steps[0])
	}
	if !steps[1].SkuChange || steps[1].OutputProductID != 2 {
		t.Fatalf("step2 sku change: %+v", steps[1])
	}
	if !steps[0].AllowReturn || !steps[0].AllowScrap {
		t.Fatalf("default exception flags: %+v", steps[0])
	}
}
