package dbmigrate

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// MesTables are execution tables owned by mes-api. Ledger tables such as inv_balance stay in ERP.
var MesTables = []string{
	"pd_work_team", "pd_process", "pd_routing", "pd_flow_graph", "pd_routing_step",
	"pd_process_issue", "pd_process_stock_in", "pd_process_move", "pd_process_move_alloc",
	"pd_board_process_yield", "pd_trace_process_yield", "pd_flow_event", "pd_piecework_summary",
	"pd_dispatch", "pd_report_work", "pd_piece_issue_line", "pd_piece_issue_sheet",
	"pd_process_return", "pd_process_return_log", "pd_qc_order", "pd_rework_order", "pd_scrap_record",
	"pd_shift", "pd_shift_member", "pd_shift_auto_plan", "pd_station_flow_log",
	"inv_board_code", "pur_trace_batch_code", "pur_trace_lot", "pur_weigh_ticket", "pur_weigh_variety",
}

// SplitMes creates the MES database, applies migrations/mes/schema.sql, and copies rows once.
// Source rows are left in place so the ERP database can keep serving until cutover.
func SplitMes(ctx context.Context, sourceDSN, destDSN, schemaPath string) error {
	if err := ensureDatabase(ctx, destDSN); err != nil {
		if isCreateDBDenied(err) {
			fmt.Println("mes database create denied; copying into schema mes on the source database")
			return splitMesSchema(ctx, sourceDSN, schemaPath, "mes")
		}
		return err
	}
	src, err := sql.Open("pgx", sourceDSN)
	if err != nil {
		return err
	}
	defer src.Close()
	dst, err := sql.Open("pgx", destDSN)
	if err != nil {
		return err
	}
	defer dst.Close()
	if err := src.PingContext(ctx); err != nil {
		return fmt.Errorf("source: %w", err)
	}
	if err := dst.PingContext(ctx); err != nil {
		return fmt.Errorf("mes: %w", err)
	}
	body, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}
	if err := execScript(ctx, dst, string(body)); err != nil {
		return err
	}
	for _, table := range MesTables {
		n, err := copyTableIfEmpty(ctx, src, dst, table)
		if err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
		fmt.Printf("mes %s copied %d rows\n", table, n)
	}
	return nil
}

func ensureDatabase(ctx context.Context, destDSN string) error {
	dbName := dbNameOf(destDSN)
	if dbName == "" || dbName == "postgres" {
		return fmt.Errorf("mes dsn must name a database")
	}
	admin := replaceDB(destDSN, "postgres")
	db, err := sql.Open("pgx", admin)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	var exists int
	_ = db.QueryRowContext(ctx, `SELECT 1 FROM pg_database WHERE datname=$1`, dbName).Scan(&exists)
	if exists == 1 {
		return nil
	}
	_, err = db.ExecContext(ctx, `CREATE DATABASE `+quoteIdent(dbName))
	return err
}

func execScript(ctx context.Context, db *sql.DB, script string) error {
	script = strings.ReplaceAll(script, "\r\n", "\n")
	for _, stmt := range strings.Split(script, ";\n") {
		stmt = strings.TrimSpace(stmt)
		if stmt == "" || strings.HasPrefix(stmt, "--") && !strings.Contains(stmt, "\n") {
			continue
		}
		if _, err := db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("%s: %w", trimStmt(stmt), err)
		}
	}
	return nil
}

func copyTableIfEmpty(ctx context.Context, src, dst *sql.DB, table string) (int, error) {
	var n int
	if err := dst.QueryRowContext(ctx, `SELECT COUNT(1) FROM `+quoteIdent(table)).Scan(&n); err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, nil
	}
	cols, err := columnNames(ctx, src, table)
	if err != nil {
		return 0, err
	}
	if len(cols) == 0 {
		return 0, nil
	}
	qcols := make([]string, len(cols))
	for i, c := range cols {
		qcols[i] = quoteIdent(c)
	}
	rows, err := src.QueryContext(ctx, `SELECT `+strings.Join(qcols, ",")+` FROM `+quoteIdent(table))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	copied := 0
	for rows.Next() {
		vals := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return copied, err
		}
		holders := make([]string, len(cols))
		for i := range cols {
			holders[i] = fmt.Sprintf("$%d", i+1)
		}
		if _, err := dst.ExecContext(ctx, `INSERT INTO `+quoteIdent(table)+` (`+strings.Join(qcols, ",")+`) VALUES (`+strings.Join(holders, ",")+`)`, vals...); err != nil {
			return copied, err
		}
		copied++
	}
	if err := rows.Err(); err != nil {
		return copied, err
	}
	_, _ = dst.ExecContext(ctx, `SELECT setval(pg_get_serial_sequence($1, 'id'), GREATEST((SELECT COALESCE(MAX(id),1) FROM `+quoteIdent(table)+`), 1))`, table)
	return copied, nil
}

func columnNames(ctx context.Context, db *sql.DB, table string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema='public' AND table_name=$1 ORDER BY ordinal_position`, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func dbNameOf(dsn string) string {
	if i := strings.Index(dsn, "://"); i >= 0 {
		rest := dsn[i+3:]
		if s := strings.LastIndex(rest, "/"); s >= 0 {
			name := rest[s+1:]
			if q := strings.Index(name, "?"); q >= 0 {
				name = name[:q]
			}
			return name
		}
	}
	return ""
}

func replaceDB(dsn, name string) string {
	cur := dbNameOf(dsn)
	if cur == "" {
		return dsn
	}
	return strings.Replace(dsn, "/"+cur, "/"+name, 1)
}

func isCreateDBDenied(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "permission denied")
}

func splitMesSchema(ctx context.Context, sourceDSN, schemaPath, schema string) error {
	db, err := sql.Open("pgx", sourceDSN)
	if err != nil {
		return err
	}
	defer db.Close()
	if err := db.PingContext(ctx); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `CREATE SCHEMA IF NOT EXISTS `+quoteIdent(schema)); err != nil {
		return err
	}
	if _, err := db.ExecContext(ctx, `SET search_path TO `+quoteIdent(schema)); err != nil {
		return err
	}
	body, err := os.ReadFile(schemaPath)
	if err != nil {
		return err
	}
	if err := execScript(ctx, db, string(body)); err != nil {
		return err
	}
	for _, table := range MesTables {
		n, err := copySchemaTableIfEmpty(ctx, db, "public", schema, table)
		if err != nil {
			return fmt.Errorf("%s: %w", table, err)
		}
		fmt.Printf("mes %s copied %d rows\n", table, n)
	}
	return nil
}

func copySchemaTableIfEmpty(ctx context.Context, db *sql.DB, srcSchema, dstSchema, table string) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM `+quoteIdent(dstSchema)+`.`+quoteIdent(table)).Scan(&n); err != nil {
		return 0, err
	}
	if n > 0 {
		return 0, nil
	}
	srcCols, err := columnNamesIn(ctx, db, srcSchema, table)
	if err != nil {
		return 0, err
	}
	dstCols, err := columnNamesIn(ctx, db, dstSchema, table)
	if err != nil {
		return 0, err
	}
	have := map[string]struct{}{}
	for _, c := range srcCols {
		have[c] = struct{}{}
	}
	var cols []string
	for _, c := range dstCols {
		if _, ok := have[c]; ok {
			cols = append(cols, c)
		}
	}
	if len(cols) == 0 {
		return 0, nil
	}
	qcols := make([]string, len(cols))
	for i, c := range cols {
		qcols[i] = quoteIdent(c)
	}
	stmt := `INSERT INTO ` + quoteIdent(dstSchema) + `.` + quoteIdent(table) + ` (` + strings.Join(qcols, ",") + `) SELECT ` + strings.Join(qcols, ",") + ` FROM ` + quoteIdent(srcSchema) + `.` + quoteIdent(table)
	res, err := db.ExecContext(ctx, stmt)
	if err != nil {
		return 0, err
	}
	affected, _ := res.RowsAffected()
	_, _ = db.ExecContext(ctx, `SELECT setval(pg_get_serial_sequence($1, 'id'), GREATEST((SELECT COALESCE(MAX(id),1) FROM `+quoteIdent(dstSchema)+`.`+quoteIdent(table)+`), 1))`, dstSchema+"."+table)
	return int(affected), nil
}

func columnNamesIn(ctx context.Context, db *sql.DB, schema, table string) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT column_name FROM information_schema.columns WHERE table_schema=$1 AND table_name=$2 ORDER BY ordinal_position`, schema, table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var cols []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		cols = append(cols, name)
	}
	return cols, rows.Err()
}

func quoteIdent(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func trimStmt(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 80 {
		return s[:80]
	}
	return s
}
