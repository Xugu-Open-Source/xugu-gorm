package blackbox

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
)

var blackBoxTablePrefix string

func TestMain(m *testing.M) {
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		os.Exit(m.Run())
	}

	var random [4]byte
	if _, err := rand.Read(random[:]); err != nil {
		fmt.Fprintln(os.Stderr, "generate black-box prefix:", err)
		os.Exit(2)
	}
	blackBoxTablePrefix = fmt.Sprintf("xgbb_%d_%s", os.Getpid(), hex.EncodeToString(random[:]))
	status := m.Run()
	if err := cleanupBlackBoxObjects(dsn, blackBoxTablePrefix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		status = 1
	}
	if err := assertBlackBoxCleanup(dsn, blackBoxTablePrefix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		status = 1
	}
	os.Exit(status)
}

func cleanupBlackBoxObjects(dsn, prefix string) error {
	db, err := xggorm.Open(dsn)
	if err != nil {
		return fmt.Errorf("reopen Xugu black-box database for final cleanup: %w", err)
	}
	defer db.Close()
	rows, err := db.Raw(`SELECT t.table_name FROM all_tables t JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = CURRENT_SCHEMA() AND t.table_name LIKE ? ESCAPE '\'`, blackBoxObjectNamePattern(prefix)).Rows()
	if err != nil {
		return fmt.Errorf("list black-box tables for final cleanup: %w", err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			rows.Close()
			return fmt.Errorf("scan black-box table for final cleanup: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close black-box cleanup rows: %w", err)
	}
	for _, table := range tables {
		if err := db.DropTableIfExists(table).Error; err != nil {
			return fmt.Errorf("drop black-box table %q during final cleanup: %w", table, err)
		}
	}
	return nil
}

func assertBlackBoxCleanup(dsn, prefix string) error {
	db, err := xggorm.Open(dsn)
	if err != nil {
		return fmt.Errorf("reopen Xugu black-box database for cleanup check: %w", err)
	}
	defer db.Close()

	namePatterns := blackBoxObjectNamePatterns(prefix)
	checks := []struct {
		kind  string
		query string
		args  []interface{}
	}{
		{"table", `SELECT count(*) FROM all_tables WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND table_name LIKE ? ESCAPE '\'`, []interface{}{blackBoxObjectNamePattern(prefix)}},
		{"index", `SELECT count(*) FROM all_indexes WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND (index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\')`, namePatterns},
		{"constraint", `SELECT count(*) FROM all_constraints WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND (cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\')`, namePatterns},
	}
	for _, check := range checks {
		var count int
		args := append([]interface{}{db.Dialect().CurrentDatabase()}, check.args...)
		if err := db.Raw(check.query, args...).Row().Scan(&count); err != nil {
			return fmt.Errorf("check black-box %s cleanup: %w", check.kind, err)
		}
		if count != 0 {
			return fmt.Errorf("black-box cleanup left %d %s(s) with prefix %q", count, check.kind, prefix)
		}
	}
	return nil
}

func blackBoxObjectNamePatterns(prefix string) []interface{} {
	return []interface{}{
		blackBoxObjectNamePattern(prefix),
		blackBoxObjectNamePattern("uix_" + prefix),
		blackBoxObjectNamePattern("idx_" + prefix),
		blackBoxObjectNamePattern("fk_" + prefix),
	}
}

func blackBoxObjectNamePattern(name string) string {
	return strings.NewReplacer(`\`, `\\`, `_`, `\_`, `%`, `\%`).Replace(name) + `\_%`
}
