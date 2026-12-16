<#
.SYNOPSIS
  检查 ERP 库是否存在 box→board 改名残留、mes/public 漂移、幽灵表引用。
.PARAMETER Dsn
  PostgreSQL DSN；默认读 ERP_DATABASE_DSN。
#>
param(
  [string]$Dsn = $env:ERP_DATABASE_DSN
)

$ErrorActionPreference = "Stop"
if (-not $Dsn) {
  Write-Error "请设置 -Dsn 或环境变量 ERP_DATABASE_DSN（须与 API 运行配置一致）"
}

$tmp = Join-Path $PSScriptRoot "..\cmd\_schema_drift_check"
New-Item -ItemType Directory -Force -Path $tmp | Out-Null
$main = Join-Path $tmp "main.go"
@'
package main

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Args[1])
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	fail := 0
	check := func(ok bool, msg string) {
		if ok {
			fmt.Println("OK  ", msg)
			return
		}
		fail++
		fmt.Println("FAIL", msg)
	}

	var hasBoard, hasBox bool
	_ = conn.QueryRow(ctx, `SELECT to_regclass('public.inv_board_code') IS NOT NULL`).Scan(&hasBoard)
	_ = conn.QueryRow(ctx, `SELECT to_regclass('public.inv_box_code') IS NOT NULL`).Scan(&hasBox)
	check(hasBoard, "public.inv_board_code exists")
	check(!hasBox, "public.inv_box_code removed (renamed)")

	var mesBoard, mesBox bool
	_ = conn.QueryRow(ctx, `SELECT to_regclass('mes.inv_board_code') IS NOT NULL`).Scan(&mesBoard)
	_ = conn.QueryRow(ctx, `SELECT to_regclass('mes.inv_box_code') IS NOT NULL`).Scan(&mesBox)
	if mesBoard || mesBox {
		check(mesBoard && !mesBox, "mes.inv_board_code renamed")
	}

	var v42 int
	_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM erp_schema_migration WHERE version='v1.0.42'`).Scan(&v42)
	check(v42 == 1, "migration v1.0.42 applied")

	var v43 int
	_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM erp_schema_migration WHERE version='v1.0.43'`).Scan(&v43)
	check(v43 == 1, "migration v1.0.43 applied")

	if hasBoard && mesBoard {
		var pubN, mesN int
		_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM public.inv_board_code`).Scan(&pubN)
		_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM mes.inv_board_code`).Scan(&mesN)
		check(pubN >= mesN, fmt.Sprintf("board rows public=%d >= mes=%d", pubN, mesN))
	}

	var ghost int
	_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM information_schema.tables WHERE table_schema IN ('public','mes') AND table_name='pd_piecework_day'`).Scan(&ghost)
	check(ghost == 0, "no pd_piecework_day ghost table (use pd_piecework_summary)")

	var boxCols int
	_ = conn.QueryRow(ctx, `
SELECT COUNT(1) FROM information_schema.columns
WHERE table_schema IN ('public','mes')
  AND column_name IN ('box_code_id','parent_box_id')`).Scan(&boxCols)
	check(boxCols == 0, "no leftover box_code_id/parent_box_id columns")

	var oldPerm int
	_ = conn.QueryRow(ctx, `SELECT COUNT(1) FROM iam_permission WHERE module IN ('箱码管理','溯源批号')`).Scan(&oldPerm)
	check(oldPerm == 0, "iam modules renamed away from 箱码/溯源批号")

	if fail > 0 {
		fmt.Fprintf(os.Stderr, "\n%d check(s) failed. Upgrade the DSN used by the API process.\n", fail)
		os.Exit(1)
	}
	fmt.Println("\nall checks passed")
	_ = strings.TrimSpace
}
'@ | Set-Content -Path $main -Encoding UTF8

Push-Location (Join-Path $PSScriptRoot "..")
try {
  go run ./cmd/_schema_drift_check $Dsn
  $code = $LASTEXITCODE
} finally {
  Pop-Location
  Remove-Item -Recurse -Force $tmp -ErrorAction SilentlyContinue
}
exit $code
