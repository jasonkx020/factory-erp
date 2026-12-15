package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"erp/internal/dbmigrate"
)

func main() {
	p := filepath.Join("migrations", "erp", "upgrades", "v1.0.39_pur_supplier_change_log.sql")
	b, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}
	content := strings.ReplaceAll(string(b), "\r\n", "\n")
	ver, desc, footer, ok := dbmigrate.ParseMigrationFooter(content)
	if ok {
		sum := dbmigrate.BodyChecksum(content)
		if footer == sum {
			fmt.Println("already ok", sum)
			return
		}
		fmt.Printf("mismatch %s -> %s (ver=%s desc=%s)\n", footer, sum, ver, desc)
	}
	body := dbmigrate.StripMigrationFooter(content)
	sum := dbmigrate.BodyChecksum(body + "\n")
	// BodyChecksum strips footer; hash the body alone via StripMigrationFooter path
	sum = dbmigrate.BodyChecksum(strings.TrimRight(body, "\n") + "\n\nINSERT INTO erp_schema_migration (version, description, checksum)\nVALUES ('x','y','z')\nON CONFLICT (version) DO NOTHING;\n")
	outBody := strings.TrimRight(body, "\n")
	sum = dbmigrate.BodyChecksum(outBody + "\n\nINSERT INTO erp_schema_migration (version, description, checksum)\nVALUES ('v1.0.39', 'supplier field change log', 'PLACEHOLDER')\nON CONFLICT (version) DO NOTHING;\n")
	out := outBody + "\n\nINSERT INTO erp_schema_migration (version, description, checksum)\n" +
		fmt.Sprintf("VALUES ('v1.0.39', 'supplier field change log', '%s')\n", sum) +
		"ON CONFLICT (version) DO NOTHING;\n"
	if got := dbmigrate.BodyChecksum(out); got != sum {
		panic(fmt.Sprintf("rewrite mismatch want=%s got=%s", sum, got))
	}
	if err := os.WriteFile(p, []byte(out), 0644); err != nil {
		panic(err)
	}
	fmt.Println(sum)
}
