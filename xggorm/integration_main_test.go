//go:build integration

package xggorm

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"
)

var integrationPrefixRegexp = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)

func TestMain(m *testing.M) {
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		fmt.Fprintln(os.Stderr, "XUGU_TEST_DSN is required for integration tests")
		os.Exit(2)
	}

	basePrefix := os.Getenv("XUGU_TEST_PREFIX")
	if basePrefix == "" {
		basePrefix = "xggorm_it"
	}
	if !integrationPrefixRegexp.MatchString(basePrefix) {
		fmt.Fprintln(os.Stderr, "XUGU_TEST_PREFIX must match [a-z][a-z0-9_]{0,39}")
		os.Exit(2)
	}
	var err error
	integrationTablePrefix, err = uniqueIntegrationPrefix(basePrefix)
	if err != nil {
		fmt.Fprintln(os.Stderr, "generate Xugu integration prefix:", err)
		os.Exit(2)
	}

	db, err := Open(dsn)
	if err != nil {
		fmt.Fprintln(os.Stderr, "open Xugu integration database:", err)
		os.Exit(2)
	}
	var one int
	if err := db.Raw("SELECT 1 FROM DUAL").Row().Scan(&one); err != nil {
		fmt.Fprintln(os.Stderr, "query Xugu integration database:", err)
		os.Exit(2)
	}
	if err := db.Close(); err != nil {
		fmt.Fprintln(os.Stderr, "close Xugu integration database:", err)
		os.Exit(2)
	}

	status := m.Run()
	if err := cleanupIntegrationObjects(dsn, integrationTablePrefix); err != nil {
		fmt.Fprintln(os.Stderr, err)
		status = 1
	}
	if err := assertIntegrationCleanup(dsn); err != nil {
		fmt.Fprintln(os.Stderr, err)
		status = 1
	}
	os.Exit(status)
}

func uniqueIntegrationPrefix(base string) (string, error) {
	var random [4]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", err
	}
	suffix := fmt.Sprintf("_%d_%s", os.Getpid(), hex.EncodeToString(random[:]))
	maxBase := 40 - len(suffix)
	if len(base) > maxBase {
		base = base[:maxBase]
	}
	return base + suffix, nil
}

func cleanupIntegrationObjects(dsn, prefix string) error {
	db, err := Open(dsn)
	if err != nil {
		return fmt.Errorf("reopen Xugu integration database for final cleanup: %w", err)
	}
	defer db.Close()
	rows, err := db.Raw(`SELECT t.table_name FROM all_tables t JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = CURRENT_SCHEMA() AND t.table_name LIKE ? ESCAPE '\'`, ownedObjectNamePattern(prefix)).Rows()
	if err != nil {
		return fmt.Errorf("list integration tables for final cleanup: %w", err)
	}
	var tables []string
	for rows.Next() {
		var table string
		if err := rows.Scan(&table); err != nil {
			rows.Close()
			return fmt.Errorf("scan integration table for final cleanup: %w", err)
		}
		tables = append(tables, table)
	}
	if err := rows.Close(); err != nil {
		return fmt.Errorf("close integration cleanup rows: %w", err)
	}
	for _, table := range tables {
		if err := db.DropTableIfExists(table).Error; err != nil {
			return fmt.Errorf("drop integration table %q during final cleanup: %w", table, err)
		}
	}
	return nil
}

func assertIntegrationCleanup(dsn string) error {
	return assertIntegrationCleanupForPrefix(dsn, integrationTablePrefix)
}

func assertIntegrationCleanupForPrefix(dsn, prefix string) error {
	db, err := Open(dsn)
	if err != nil {
		return fmt.Errorf("reopen Xugu integration database for cleanup check: %w", err)
	}
	defer db.Close()

	namePatterns := ownedObjectNamePatterns(prefix)
	checks := []struct {
		kind  string
		query string
		args  []interface{}
	}{
		{"table", `SELECT count(*) FROM all_tables WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND table_name LIKE ? ESCAPE '\'`, []interface{}{ownedObjectNamePattern(prefix)}},
		{"index", `SELECT count(*) FROM all_indexes WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND (index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\' OR index_name LIKE ? ESCAPE '\')`, namePatterns},
		{"constraint", `SELECT count(*) FROM all_constraints WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND (cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\' OR cons_name LIKE ? ESCAPE '\')`, namePatterns},
	}
	for _, check := range checks {
		var count int
		args := append([]interface{}{db.Dialect().CurrentDatabase()}, check.args...)
		if err := db.Raw(check.query, args...).Row().Scan(&count); err != nil {
			return fmt.Errorf("check integration %s cleanup: %w", check.kind, err)
		}
		if count != 0 {
			return fmt.Errorf("integration cleanup left %d %s(s) with prefix %q", count, check.kind, prefix)
		}
	}
	return nil
}

func ownedObjectNamePatterns(prefix string) []interface{} {
	return []interface{}{
		ownedObjectNamePattern(prefix),
		ownedObjectNamePattern("uix_" + prefix),
		ownedObjectNamePattern("idx_" + prefix),
		ownedObjectNamePattern("fk_" + prefix),
	}
}

func ownedObjectNamePattern(name string) string {
	return strings.NewReplacer(`\`, `\\`, `_`, `\_`, `%`, `\%`).Replace(name) + `\_%`
}
