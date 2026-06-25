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
	if len(cfg.Columns) == 0 || len(cfg.Values) == 0 {
		return "", nil, fmt.Errorf("xugu merge: invalid data")
	}
	if len(cfg.Values) > maxMergeBatchRows {
		return "", nil, fmt.Errorf("xugu merge: batch size %d exceeds limit %d", len(cfg.Values), maxMergeBatchRows)
	}
	if len(cfg.ConflictColumns) == 0 {
		return "", nil, fmt.Errorf("xugu merge requires conflict columns")
	}

	var (
		sql  strings.Builder
		vars []interface{}
	)

	sql.WriteString("MERGE INTO ")
	sql.WriteString(quote(cfg.Table))
	sql.WriteString(" T USING (")

	for rowIdx, rowValues := range cfg.Values {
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

func quoteQualified(quote func(string) string, table, column string) string {
	return quote(table) + "." + quote(column)
}
