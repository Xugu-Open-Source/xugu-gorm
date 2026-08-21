package xggorm

import (
	"fmt"
	"strings"

	"github.com/jinzhu/gorm"
)

const maxMergeBatchRows = 256

// MergeOptions configures MERGE INTO upsert for Xugu.
type MergeOptions struct {
	ConflictColumns []string
	DoNothing       bool
	UpdateColumns   []string
}

// MergeCreate inserts or updates rows using Xugu MERGE INTO syntax.
// GORM v1 has no clause.OnConflict; use this helper for upsert semantics.
func MergeCreate(db *gorm.DB, value interface{}, opts MergeOptions) error {
	if db == nil {
		return fmt.Errorf("xugu merge: database is nil")
	}
	if db.Error != nil {
		return db.Error
	}

	scope := db.NewScope(value)
	if scope.PrimaryKeyZero() {
		scope.Fields()
	}

	columns := make([]string, 0, len(scope.Fields()))
	values := make([]interface{}, 0, len(scope.Fields()))
	for _, field := range scope.Fields() {
		if field.IsIgnored || field.IsBlank && field.IsPrimaryKey {
			continue
		}
		if field.IsNormal || field.IsPrimaryKey {
			columns = append(columns, field.DBName)
			values = append(values, field.Field.Interface())
		}
	}
	if len(columns) == 0 {
		return fmt.Errorf("xugu merge: no insertable columns")
	}

	conflictColumns := opts.ConflictColumns
	if len(conflictColumns) == 0 {
		for _, field := range scope.PrimaryFields() {
			conflictColumns = append(conflictColumns, field.DBName)
		}
	}
	if len(conflictColumns) == 0 {
		return fmt.Errorf("xugu merge requires conflict columns")
	}

	updateColumns := opts.UpdateColumns
	if !opts.DoNothing && len(updateColumns) == 0 {
		if len(conflictColumns) > 0 {
			updateColumns = append(updateColumns, conflictColumns[0])
		} else if len(columns) > 0 {
			updateColumns = append(updateColumns, columns[0])
		}
	}

	quote := scope.Dialect().Quote
	sql, vars, err := buildMergeSQL(MergeConfig{
		Table:           scope.TableName(),
		Columns:         columns,
		Values:          [][]interface{}{values},
		ConflictColumns: conflictColumns,
		DoNothing:       opts.DoNothing,
		UpdateColumns:   updateColumns,
	}, quote)
	if err != nil {
		return err
	}

	return db.Exec(sql, vars...).Error
}

// MergeConfig describes MERGE INTO SQL inputs.
type MergeConfig struct {
	Table           string
	Columns         []string
	Values          [][]interface{}
	ConflictColumns []string
	DoNothing       bool
	UpdateColumns   []string
}

func buildMergeSQL(cfg MergeConfig, quote func(string) string) (string, []interface{}, error) {
	if err := validateMergeConfig(cfg, quote); err != nil {
		return "", nil, err
	}

	var (
		sql  strings.Builder
		vars []interface{}
	)

	sql.WriteString("MERGE INTO ")
	sql.WriteString(quote(cfg.Table))
	sql.WriteString(" T USING (")

	for rowIdx, rowValues := range cfg.Values {
		if len(rowValues) != len(cfg.Columns) {
			return "", nil, fmt.Errorf("xugu merge: row %d has %d values for %d columns", rowIdx, len(rowValues), len(cfg.Columns))
		}
		if rowIdx > 0 {
			sql.WriteString(" UNION ALL ")
		}
		sql.WriteString("SELECT ")
		for colIdx, col := range cfg.Columns {
			if colIdx > 0 {
				sql.WriteString(", ")
			}
			sql.WriteString("? AS ")
			sql.WriteString(quote(col))
			vars = append(vars, rowValues[colIdx])
		}
		sql.WriteString(" FROM DUAL")
	}

	sql.WriteString(") S ON (")
	for idx, col := range cfg.ConflictColumns {
		if idx > 0 {
			sql.WriteString(" AND ")
		}
		sql.WriteString(quoteQualified(quote, "T", col))
		sql.WriteString(" = ")
		sql.WriteString(quoteQualified(quote, "S", col))
	}
	sql.WriteString(")")

	if !cfg.DoNothing && len(cfg.UpdateColumns) > 0 {
		sql.WriteString(" WHEN MATCHED THEN UPDATE SET ")
		for idx, col := range cfg.UpdateColumns {
			if idx > 0 {
				sql.WriteString(", ")
			}
			sql.WriteString(quoteQualified(quote, "T", col))
			sql.WriteString(" = ")
			sql.WriteString(quoteQualified(quote, "S", col))
		}
	}

	sql.WriteString(" WHEN NOT MATCHED THEN INSERT (")
	for idx, col := range cfg.Columns {
		if idx > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(quote(col))
	}
	sql.WriteString(") VALUES (")
	for idx, col := range cfg.Columns {
		if idx > 0 {
			sql.WriteString(",")
		}
		sql.WriteString(quoteQualified(quote, "S", col))
	}
	sql.WriteString(")")

	return sql.String(), vars, nil
}

func validateMergeConfig(cfg MergeConfig, quote func(string) string) error {
	if quote == nil {
		return fmt.Errorf("xugu merge: quote function is nil")
	}
	if strings.TrimSpace(cfg.Table) == "" {
		return fmt.Errorf("xugu merge: table is empty")
	}
	if len(cfg.Columns) == 0 || len(cfg.Values) == 0 {
		return fmt.Errorf("xugu merge: invalid data")
	}
	if len(cfg.Values) > maxMergeBatchRows {
		return fmt.Errorf("xugu merge: batch size %d exceeds limit %d", len(cfg.Values), maxMergeBatchRows)
	}
	columns, err := validateMergeIdentifiers("column", cfg.Columns, nil)
	if err != nil {
		return err
	}
	if len(cfg.ConflictColumns) == 0 {
		return fmt.Errorf("xugu merge requires conflict columns")
	}
	if _, err := validateMergeIdentifiers("conflict column", cfg.ConflictColumns, columns); err != nil {
		return err
	}
	if cfg.DoNothing && len(cfg.UpdateColumns) != 0 {
		return fmt.Errorf("xugu merge: DoNothing cannot be combined with update columns")
	}
	if _, err := validateMergeIdentifiers("update column", cfg.UpdateColumns, columns); err != nil {
		return err
	}
	for row, values := range cfg.Values {
		if len(values) != len(cfg.Columns) {
			return fmt.Errorf("xugu merge: row %d has %d values for %d columns", row, len(values), len(cfg.Columns))
		}
	}
	return nil
}

func validateMergeIdentifiers(kind string, identifiers []string, allowed map[string]struct{}) (map[string]struct{}, error) {
	seen := make(map[string]struct{}, len(identifiers))
	for _, identifier := range identifiers {
		if strings.TrimSpace(identifier) == "" {
			return nil, fmt.Errorf("xugu merge: %s is empty", kind)
		}
		key := strings.ToLower(identifier)
		if _, exists := seen[key]; exists {
			return nil, fmt.Errorf("xugu merge: duplicate %s %q", kind, identifier)
		}
		if allowed != nil {
			if _, exists := allowed[key]; !exists {
				return nil, fmt.Errorf("xugu merge: %s %q is not a source column", kind, identifier)
			}
		}
		seen[key] = struct{}{}
	}
	return seen, nil
}

func quoteQualified(quote func(string) string, table, column string) string {
	return quote(table) + "." + quote(column)
}
