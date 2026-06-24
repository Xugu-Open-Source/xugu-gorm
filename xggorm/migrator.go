package xggorm

import (
        "database/sql"
        "fmt"
        "reflect"
        "regexp"
        "strings"


	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

var regFullDataType = regexp.MustCompile(`\D*(\d+)\D?`)

var typeAliasMap = map[string][]string{
	"char": {"varchar"},
	"string":  {"varchar"},
	"bool":    {"boolean"},
	"tinyint": {"tinyint"},
	"uint": {"bigint"},
}

type Migrator struct {
	migrator.Migrator
	Dialector
}

func (m Migrator) FullDataTypeOf(field *schema.Field) clause.Expr {
	expr := clause.Expr{SQL: m.Dialector.DataTypeOf(field)}

	if field.NotNull {
		expr.SQL += " NOT NULL"
	}

	if field.Unique {
		expr.SQL += " UNIQUE"
	}

	if field.HasDefaultValue && (field.DefaultValueInterface != nil || field.DefaultValue != "") {
		if field.DataType == schema.Bool {
			switch strings.ToLower(field.DefaultValue) {
			case "0", "false":
				expr.SQL += " DEFAULT False"
			case "1", "true":
				expr.SQL += " DEFAULT True"
			default:
				expr.SQL += " DEFAULT " + field.DefaultValue
			}
		} else if !strings.EqualFold(field.DefaultValue, "(-)") {
			expr.SQL += " DEFAULT " + field.DefaultValue
		}
	}

	if value, ok := field.TagSettings["COMMENT"]; ok && value != "" {
		expr.SQL += " COMMENT " + quoteSQLStringLiteral(value)
	}
	return expr
}




func (m Migrator) CurrentDatabase() (name string) {
	m.DB.Raw("select current_database").Row().Scan(&name)
        return
}


func quoteSQLStringLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func (m Migrator) AlterColumnComment(value interface{}, fieldName string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		field := stmt.Schema.LookUpField(fieldName)
		if field == nil {
			return fmt.Errorf("failed to look up field with name: %s", fieldName)
		}

		comment, _ := field.TagSettings["COMMENT"]
		sql := "COMMENT ON COLUMN ?.? IS " + quoteSQLStringLiteral(comment)
		return m.DB.Exec(
			sql,
			m.CurrentTable(stmt), clause.Column{Name: field.DBName},
		).Error
	})
}


// AlterColumn alter value's `field` column' type based on schema definition
func (m Migrator) AlterColumn(value interface{}, field string) error {
        return m.RunWithValue(value, func(stmt *gorm.Statement) error {
                if field := stmt.Schema.LookUpField(field); field != nil {
                        fileType := m.FullDataTypeOf(field)
                        return m.DB.Exec(
                                "ALTER TABLE ? ALTER COLUMN ?  ?",
                                m.CurrentTable(stmt), clause.Column{Name: field.DBName}, fileType,
                        ).Error

                }
                return fmt.Errorf("failed to look up field with name: %s", field)
        })
}




func (m Migrator) RenameIndex(value interface{}, oldName, newName string) error {
	if m.Dialector.Config != nil && m.Dialector.DontSupportRenameIndex {
		return fmt.Errorf("xugu: rename index is disabled by DontSupportRenameIndex")
	}
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		return m.DB.Exec(
			"ALTER INDEX ?.? RENAME TO ?",
			clause.Table{Name: stmt.Table}, clause.Column{Name: oldName}, clause.Column{Name: newName},
		).Error
	})
}

func (m Migrator) RenameColumn(value interface{}, oldName, newName string) error {
	if m.Dialector.Config != nil && m.Dialector.DontSupportRenameColumn {
		return fmt.Errorf("xugu: rename column is disabled by DontSupportRenameColumn")
	}
	return m.Migrator.RenameColumn(value, oldName, newName)
}



func (m Migrator) ColumnTypes(value interface{}) ([]gorm.ColumnType, error) {
	columnTypes := make([]gorm.ColumnType, 0)
	err := m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase, table := m.CurrentSchema(stmt, stmt.Table)
		const columnTypeSQL = `
select a.col_name, a.type_name, a.scale, a.def_val, a.is_serial, a.comments, a.not_null,
       max(case when b.cons_type = 'P' then 1 else 0 end) as is_pk,
       max(case when b.cons_type = 'U' then 1 else 0 end) as is_unique
from all_columns a
left join all_constraints b
  on a.db_id = b.db_id and a.table_id = b.table_id and b.define = '"' || a.col_name || '"'
where a.db_id = (select db_id from all_databases where db_name = ?)
  and a.table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name = ?) and table_name = ?)
group by a.col_name, a.type_name, a.scale, a.def_val, a.is_serial, a.comments, a.not_null, a.col_no
order by a.col_no`

		columns, rowErr := m.DB.Raw(columnTypeSQL, currentDatabase, currentDatabase, table).Rows()
		if rowErr != nil {
			return rowErr
		}
		defer columns.Close()

		for columns.Next() {
			var (
				column   migrator.ColumnType
				typeName sql.NullString
				scale    sql.NullInt64
				isSerial sql.NullBool
				notNull  sql.NullBool
				isPK     sql.NullInt64
				isUnique sql.NullInt64
				values   = []interface{}{
					&column.NameValue, &typeName, &scale, &column.DefaultValueValue,
					&isSerial, &column.CommentValue, &notNull, &isPK, &isUnique,
				}
			)

			if scanErr := columns.Scan(values...); scanErr != nil {
				return scanErr
			}

			if typeName.Valid {
				dbType := strings.ToUpper(typeName.String)
				column.DataTypeValue = sql.NullString{String: dbType, Valid: true}
				if scale.Valid && scale.Int64 > 0 {
					column.LengthValue = sql.NullInt64{Int64: scale.Int64, Valid: true}
					column.ColumnTypeValue = sql.NullString{
						String: fmt.Sprintf("%s(%d)", dbType, scale.Int64),
						Valid:  true,
					}
				} else {
					column.ColumnTypeValue = sql.NullString{String: dbType, Valid: true}
				}
			}

			column.PrimaryKeyValue = sql.NullBool{Bool: isPK.Valid && isPK.Int64 > 0, Valid: true}
			column.UniqueValue = sql.NullBool{Bool: isUnique.Valid && isUnique.Int64 > 0, Valid: true}
			column.AutoIncrementValue = sql.NullBool{Bool: isSerial.Valid && isSerial.Bool, Valid: isSerial.Valid}

			switch column.DefaultValueValue.String {
			case "CAST(FALSE AS BOOLEAN)":
				column.DefaultValueValue.String = "0"
			case "CAST(TRUE AS BOOLEAN)":
				column.DefaultValueValue.String = "1"
			}
			column.DefaultValueValue.String = strings.Trim(column.DefaultValueValue.String, "'")

			if notNull.Valid {
				column.NullableValue = sql.NullBool{Bool: !notNull.Bool, Valid: true}
			}

			columnTypes = append(columnTypes, safeColumnType{col: column})
		}

		return columns.Err()
	})

	return columnTypes, err
}

func columnTypeLength(columnType gorm.ColumnType) (int64, bool) {
	if ct, ok := columnType.(safeColumnType); ok {
		return ct.Length()
	}
	ct, ok := columnType.(migrator.ColumnType)
	if !ok {
		return columnType.Length()
	}
	if ct.LengthValue.Valid {
		return ct.LengthValue.Int64, true
	}
	if ct.SQLColumnType != nil {
		return ct.SQLColumnType.Length()
	}
	return 0, false
}

func columnTypeDecimalSize(columnType gorm.ColumnType) (precision int64, scale int64, ok bool) {
	if ct, ok := columnType.(safeColumnType); ok {
		return ct.DecimalSize()
	}
	ct, typed := columnType.(migrator.ColumnType)
	if !typed {
		return columnType.DecimalSize()
	}
	if ct.DecimalSizeValue.Valid {
		return ct.DecimalSizeValue.Int64, ct.ScaleValue.Int64, true
	}
	if ct.SQLColumnType != nil {
		return ct.SQLColumnType.DecimalSize()
	}
	return 0, 0, false
}

// safeColumnType avoids nil SQLColumnType panics from gorm migrator.ColumnType helpers.
type safeColumnType struct {
	col migrator.ColumnType
}

func (ct safeColumnType) Name() string               { return ct.col.Name() }
func (ct safeColumnType) DatabaseTypeName() string   { return ct.col.DatabaseTypeName() }
func (ct safeColumnType) ColumnType() (string, bool) { return ct.col.ColumnType() }
func (ct safeColumnType) PrimaryKey() (bool, bool)   { return ct.col.PrimaryKey() }
func (ct safeColumnType) AutoIncrement() (bool, bool) {
	return ct.col.AutoIncrement()
}
func (ct safeColumnType) Nullable() (bool, bool)       { return ct.col.Nullable() }
func (ct safeColumnType) Unique() (bool, bool)         { return ct.col.Unique() }
func (ct safeColumnType) ScanType() reflect.Type       { return ct.col.ScanType() }
func (ct safeColumnType) Comment() (string, bool)      { return ct.col.Comment() }
func (ct safeColumnType) DefaultValue() (string, bool) { return ct.col.DefaultValue() }

func (ct safeColumnType) Length() (int64, bool) {
	if ct.col.LengthValue.Valid {
		return ct.col.LengthValue.Int64, true
	}
	if ct.col.SQLColumnType != nil {
		return ct.col.SQLColumnType.Length()
	}
	return 0, false
}

func (ct safeColumnType) DecimalSize() (int64, int64, bool) {
	if ct.col.DecimalSizeValue.Valid {
		return ct.col.DecimalSizeValue.Int64, ct.col.ScaleValue.Int64, true
	}
	if ct.col.SQLColumnType != nil {
		return ct.col.SQLColumnType.DecimalSize()
	}
	return 0, 0, false
}

// MigrateColumn migrate column
func (m Migrator) MigrateColumn(value interface{}, field *schema.Field, columnType gorm.ColumnType) error {
        // found, smart migrate
        fullDataType := strings.TrimSpace(strings.ToLower(m.FullDataTypeOf(field).SQL))
        realDataType := strings.ToLower(columnType.DatabaseTypeName())


        var (
                alterColumn bool
                isSameType  = fullDataType == realDataType
        )


        if !field.PrimaryKey {
                // check type
                if !strings.HasPrefix(fullDataType, realDataType) {
                        // check type aliases
                        aliases := m.GetTypeAliases(realDataType)
                        for _, alias := range aliases {
                                if strings.HasPrefix(fullDataType, alias) {
                                        isSameType = true
                                        break
                                }
                        }

                        if !isSameType {
                                alterColumn = true
                        }
                }
        }

        if !isSameType {
                // check size
                if length, ok := columnTypeLength(columnType); ok && length != int64(field.Size) {
                        if length > 0 && field.Size > 0 {
                                alterColumn = true
                        } else {
                                // has size in data type and not equal
                                // Since the following code is frequently called in the for loop, reg optimization is needed here
                                matches2 := regFullDataType.FindAllStringSubmatch(fullDataType, -1)
                                if !field.PrimaryKey &&
                                        (len(matches2) == 1 && matches2[0][1] != fmt.Sprint(length) && ok) {
                                        alterColumn = true
                                }
                        }
                }

                // check precision
                if precision, _, ok := columnTypeDecimalSize(columnType); ok && int64(field.Precision) != precision {
                        if regexp.MustCompile(fmt.Sprintf("[^0-9]%d[^0-9]", field.Precision)).MatchString(m.Migrator.DataTypeOf(field)) {
                                alterColumn = true
                        }
                }
        }

        // check nullable
        if nullable, ok := columnType.Nullable(); ok && nullable == field.NotNull {
                // not primary key & database is nullable
                if !field.PrimaryKey && nullable {
                        alterColumn = true
                }
        }
        // check unique

        if unique, ok := columnType.Unique(); ok && unique != field.Unique {
                // not primary key
                if !field.PrimaryKey {
                        alterColumn = true
                }
        }
        // check default value
        if !field.PrimaryKey {
                currentDefaultNotNull := field.HasDefaultValue && (field.DefaultValueInterface != nil || !strings.EqualFold(field.DefaultValue, "NULL"))
                dv, dvNotNull := columnType.DefaultValue()
                if dvNotNull && !currentDefaultNotNull {
                        // default value -> null
                        alterColumn = true
                } else if !dvNotNull && currentDefaultNotNull {
                        // null -> default value
                        alterColumn = true
                } else if (field.GORMDataType != schema.Time && dv != field.DefaultValue) ||
                        (field.GORMDataType == schema.Time && !strings.EqualFold(strings.TrimSuffix(dv, "()"), strings.TrimSuffix(field.DefaultValue, "()"))) {
                        // default value not equal
                        // not both null
                        if currentDefaultNotNull || dvNotNull {
                                alterColumn = true
                        }
                }
        }

	if alterColumn && !field.IgnoreMigration {

                return m.AlterColumn(value, field.DBName)
        }


        // check comment
        if comment, ok := columnType.Comment(); ok && comment != field.Comment {
                // not primary key
                if !field.PrimaryKey {
                        alterColumn = true
                }
        }
        if alterColumn && !field.IgnoreMigration {

                return m.AlterColumnComment(value, field.DBName)
        }

        return nil
}





func (m Migrator) DropTable(values ...interface{}) error {
	values = m.ReorderModels(values, false)
	return m.DB.Connection(func(tx *gorm.DB) error {
		for i := len(values) - 1; i >= 0; i-- {
			if err := m.RunWithValue(values[i], func(stmt *gorm.Statement) error {
				return tx.Exec("DROP TABLE IF EXISTS ? CASCADE", clause.Table{Name: stmt.Table}).Error
			}); err != nil {
				return err
			}
		}
		return nil
	})
}

func (m Migrator) DropConstraint(value interface{}, name string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		constraint, chk, _ := m.GuessConstraintAndTable(stmt, name)
		if chk != nil {
			return m.DB.Exec(
				"ALTER TABLE ? DROP CONSTRAINT ?",
				clause.Table{Name: stmt.Table}, clause.Column{Name: chk.Name},
			).Error
		}
		if constraint != nil {
			name = constraint.Name
		}

		if err := m.DB.Exec(
			"ALTER TABLE ? DROP CONSTRAINT ?",
			clause.Table{Name: stmt.Table}, clause.Column{Name: name},
		).Error; err == nil {
			return nil
		}
		return m.DropIndex(value, name)
	})
}



func (m Migrator) GetTables() (tableList []string, err error) {
	err = m.DB.Raw("select table_name from all_tables where db_id = (select db_id from all_databases where db_name = ? );", m.CurrentDatabase()).
		Scan(&tableList).Error
	return
}


func (m Migrator) HasTable(value interface{}) bool {
        var count int64

        m.RunWithValue(value, func(stmt *gorm.Statement) error {
                currentDatabase := m.DB.Migrator().CurrentDatabase()
                return m.DB.Raw(
			"SELECT count(*) FROM all_tables WHERE db_id  = (select db_id from all_databases where db_name = ?) AND table_name = ?", 
			currentDatabase, stmt.Table).Row().Scan(&count)
        })

        return count > 0
}




func (m Migrator) HasColumn(value interface{}, field string) bool {
        var count int64
        m.RunWithValue(value, func(stmt *gorm.Statement) error {
                currentDatabase := m.DB.Migrator().CurrentDatabase()
                name := field
                if field := stmt.Schema.LookUpField(field); field != nil {
                        name = field.DBName
                }

                return m.DB.Raw(
                        "select count(*) from all_columns where  db_id = (select db_id from all_databases where db_name = ?) and table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name =? ) and table_name = ?) and col_name = ?",
                        currentDatabase,currentDatabase, stmt.Table, name,
                ).Row().Scan(&count)
        })

        return count > 0
}


func (m Migrator) HasConstraint(value interface{}, name string) bool {
        var count int64
        m.RunWithValue(value, func(stmt *gorm.Statement) error {
                currentDatabase := m.DB.Migrator().CurrentDatabase()
                constraint, chk, _ := m.GuessConstraintAndTable(stmt, name)
                if constraint != nil {
                        name = constraint.Name
                } else if chk != nil {
                        name = chk.Name
                }

                if err := m.DB.Raw(
                        "select count(*) from all_constraints where  db_id = (select db_id from all_databases where db_name = ?) and table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name = ?) and table_name = ?) and cons_name = ?",
			currentDatabase, currentDatabase, stmt.Table, name,
                ).Row().Scan(&count); err == nil && count > 0 {
                        return nil
                }

                if m.HasIndex(value, name) {
                        count = 1
                }
                return nil
        })

        return count > 0
}

func (m Migrator) DropIndex(value interface{}, name string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		if stmt.Schema != nil {
			if idx := stmt.Schema.LookIndex(name); idx != nil {
				name = idx.Name
			}
		}

		table := clause.Table{Name: stmt.Table}
		index := clause.Column{Name: name}

		if err := m.DB.Exec("DROP INDEX ?.?", table, index).Error; err == nil {
			return nil
		}
		if err := m.DB.Exec("ALTER TABLE ? DROP INDEX ?", table, index).Error; err == nil {
			return nil
		}
		return m.DB.Exec("DROP INDEX ?", index).Error
	})
}

// Index table index info (legacy row shape for groupByIndexName tests).
type Index struct {
	TableName  string `gorm:"column:TABLE_NAME"`
	ColumnName string `gorm:"column:COLUMN_NAME"`
	IndexName  string `gorm:"column:INDEX_NAME"`
	NonUnique  int32  `gorm:"column:NON_UNIQUE"`
}

func groupByIndexName(indexList []*Index) (map[string][]*Index, []string) {
	columnIndexMap := make(map[string][]*Index, len(indexList))
	indexNames := make([]string, 0, len(indexList))
	for _, idx := range indexList {
		if _, ok := columnIndexMap[idx.IndexName]; !ok {
			indexNames = append(indexNames, idx.IndexName)
		}
		columnIndexMap[idx.IndexName] = append(columnIndexMap[idx.IndexName], idx)
	}
	return columnIndexMap, indexNames
}

func parseIndexKeys(keys string) []string {
	keys = strings.TrimSpace(keys)
	if keys == "" {
		return nil
	}
	cols := make([]string, 0, strings.Count(keys, ",")+1)
	for _, part := range strings.Split(keys, ",") {
		part = strings.TrimSpace(part)
		part = strings.Trim(part, `"`)
		if part != "" {
			cols = append(cols, part)
		}
	}
	return cols
}

func (m Migrator) GetIndexes(value interface{}) ([]gorm.Index, error) {
	indexes := make([]gorm.Index, 0)
	err := m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase, table := m.CurrentSchema(stmt, stmt.Table)
		const indexSQL = `
SELECT index_name, is_primary, is_unique, keys
FROM all_indexes
WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?)
  AND table_id = (SELECT table_id FROM all_tables WHERE db_id = (SELECT db_id FROM all_databases WHERE db_name = ?) AND table_name = ?)
  AND valid = 1
ORDER BY index_name`

		rows, rowErr := m.DB.Raw(indexSQL, currentDatabase, currentDatabase, table).Rows()
		if rowErr != nil {
			return rowErr
		}
		defer rows.Close()

		for rows.Next() {
			var (
				name      string
				isPrimary sql.NullBool
				isUnique  sql.NullBool
				keys      sql.NullString
			)
			if scanErr := rows.Scan(&name, &isPrimary, &isUnique, &keys); scanErr != nil {
				return scanErr
			}
			indexes = append(indexes, migrator.Index{
				TableName:       table,
				NameValue:       name,
				ColumnList:      parseIndexKeys(keys.String),
				PrimaryKeyValue: sql.NullBool{Bool: isPrimary.Bool, Valid: isPrimary.Valid},
				UniqueValue:     sql.NullBool{Bool: isUnique.Bool, Valid: isUnique.Valid},
			})
		}
		return rows.Err()
	})
	return indexes, err
}

func (m Migrator) CurrentSchema(stmt *gorm.Statement, table string) (string, string) {
	if tables := strings.Split(table, `.`); len(tables) == 2 {
		return tables[0], tables[1]
	}
	return m.CurrentDatabase(), table
}

func (m Migrator) GetTypeAliases(databaseTypeName string) []string {
	return typeAliasMap[databaseTypeName]
}

func (m Migrator) HasIndex(value interface{}, name string) bool {
	var count int64
	m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase := m.DB.Migrator().CurrentDatabase()
		if idx := stmt.Schema.LookIndex(name); idx != nil {
			name = idx.Name
		}

		return m.DB.Raw(
			"SELECT count(*) FROM all_indexes WHERE db_id = (select db_id from all_databases where db_name = ?) AND table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name = ?) and table_name = ?) AND index_name = ?",
			currentDatabase, currentDatabase, stmt.Table, name,
		).Row().Scan(&count)
	})

	return count > 0
}

