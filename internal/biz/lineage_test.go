package biz

import "testing"

func TestAssertIssueClearForWorkDone(t *testing.T) {
	// 中途离岗带走未退料 → 禁止结束
	if got := assertIssueClearForWorkDone("open", 100, 0, 0); got != "ISSUE_REMAIN_MUST_CLEAR" {
		t.Fatalf("open full remain: got %q", got)
	}
	// 退了一部分但仍有占用
	if got := assertIssueClearForWorkDone("open", 100, 40, 0); got != "ISSUE_REMAIN_MUST_CLEAR" {
		t.Fatalf("partial return: got %q", got)
	}
	// 退净 → 可结束（工资基数=0，无法耍赖）
	if got := assertIssueClearForWorkDone("open", 100, 100, 0); got != "" {
		t.Fatalf("fully returned: got %q", got)
	}
	// 下道领走 completed 清零 remain → 可结束；工资基数=issue-returned=completed
	if got := assertIssueClearForWorkDone("open", 100, 0, 100); got != "" {
		t.Fatalf("fully completed: got %q", got)
	}
	if got := assertIssueClearForWorkDone("open", 100, 30, 70); got != "" {
		t.Fatalf("return+completed clear: got %q", got)
	}
	if got := assertIssueClearForWorkDone("return_pending", 100, 0, 0); got != "RETURN_PENDING" {
		t.Fatalf("return_pending: got %q", got)
	}
	if got := assertIssueClearForWorkDone("issue_pending_warehouse", 10, 0, 0); got != "ISSUE_NOT_APPROVED" {
		t.Fatalf("pending warehouse: got %q", got)
	}
}

func TestWageBaseEqualsCompletedWhenCleared(t *testing.T) {
	// 自我循环：闭环后 issue-returned == completed → 计件有据且不可超领
	issue, returned, completed := 100.0, 25.0, 75.0
	if fail := assertIssueClearForWorkDone("open", issue, returned, completed); fail != "" {
		t.Fatal(fail)
	}
	wageBase := roundKg(issue - returned)
	if wageBase != roundKg(completed) {
		t.Fatalf("wage_base %v != completed %v — 员工可超报或少退", wageBase, completed)
	}
}

func TestAssertBoardIssueLineage(t *testing.T) {
	if got := assertBoardIssueLineage(nil); got != "BOARD_REQUIRED" {
		t.Fatalf("nil board: %q", got)
	}
	b := &boardState{ID: 1, Code: "B1", Trace: "", Status: "open"}
	if got := assertBoardIssueLineage(b); got != "TRACE_CODE_REQUIRED" {
		t.Fatalf("no trace: %q", got)
	}
	b.Trace = "T1"
	b.Status = "finished"
	if got := assertBoardIssueLineage(b); got != "BOARD_FINISHED" {
		t.Fatalf("finished: %q", got)
	}
	b.Status = "open"
	if got := assertBoardIssueLineage(b); got != "" {
		t.Fatalf("ok: %q", got)
	}
}

func TestAssertShipLineage(t *testing.T) {
	if got := assertShipLineage(0, 1, 1); got != "WAREHOUSE_REQUIRED" {
		t.Fatalf("wh: %q", got)
	}
	if got := assertShipLineage(3, 0, 1); got != "PRODUCT_REQUIRED" {
		t.Fatalf("pid: %q", got)
	}
	if got := assertShipLineage(3, 1, 0); got != "INVALID_QTY" {
		t.Fatalf("qty: %q", got)
	}
	if got := assertShipLineage(3, 1, 2); got != "" {
		t.Fatalf("ok: %q", got)
	}
}
