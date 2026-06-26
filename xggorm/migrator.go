package xggorm

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

var regFullDataType = regexp.MustCompile(`\D*(\d+)\D?`)

var typeAliasMap = map[string][]string{
	"char":    {"varchar"},
	"string":  {"varchar"},
	"bool":    {"boolean"},
	"tinyint": {"tinyint"},
	"uint":    {"bigint"},
}

// tableColumnMetaCache bridges ColumnTypes and MigrateColumn across separate Migrator instances.
var tableColumnMetaCache sync.Map

type Migrator struct {
	migrator.Migrator
	Dialector
}

type columnMeta struct {
	dbType     string
	unique     bool
	comment    string
	defaultVal string
	hasDefault bool
	notNull    bool
	hasNotNull bool
}

// xuguColumnType implements gorm.ColumnType (gorm.io/gorm v1.20.5+).
type xuguColumnType struct {
	name    string
	dbType  string
	meta    columnMeta
	hasMeta bool
	driver  *sql.ColumnType
}

func (c xuguColumnType) Name() string { return c.name }

func (c xuguColumnType) DatabaseTypeName() string {
	if c.dbType != "" {
		return c.dbType
	}
	if c.driver != nil {
		return c.driver.DatabaseTypeName()
	}
	return ""
}

func (c xuguColumnType) Length() (int64, bool) {
	if c.driver != nil {
		if l, ok := c.driver.Length(); ok {
			return l, true
		}
	}
	if c.dbType != "" {
		if m := regFullDataType.FindStringSubmatch(strings.ToLower(c.dbType)); len(m) > 1 {
			if n, err := strconv.ParseInt(m[1], 10, 64); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func (c xuguColumnType) DecimalSize() (int64, int64, bool) {
	if c.driver != nil {
		return c.driver.DecimalSize()
	}
	return 0, 0, false
}

func (c xuguColumnType) Nullable() (bool, bool) {
	if c.hasMeta && c.meta.hasNotNull {
		return !c.meta.notNull, true
	}
	if c.driver != nil {
		return c.driver.Nullable()
	}
	return false, false
}

func currentTable(stmt *gorm.Statement) clause.Table {
	return clause.Table{Name: stmt.Table}
}

func columnMetaCacheKey(db *gorm.DB, table string) string {
	return fmt.Sprintf("%p:%s", db, strings.ToLower(table))
}

func storeColumnMetaCache(db *gorm.DB, table string, metaByCol map[string]columnMeta) {
	tableColumnMetaCache.Store(columnMetaCacheKey(db, table), metaByCol)
}

func invalidateColumnMetaCache(db *gorm.DB, table string) {
	tableColumnMetaCache.Delete(columnMetaCacheKey(db, table))
}

func fieldComment(field *schema.Field) string {
	if field == nil {
		return ""
	}
	if v, ok := field.TagSettings["COMMENT"]; ok {
		return v
	}
	return field.Comment
}

func (m Migrator) columnDefinitionForCreate(field *schema.Field, inlinePrimaryKey bool) clause.Expr {
	expr := m.FullDataTypeOf(field)
	if comment := fieldComment(field); comment != "" {
		expr.SQL += " COMMENT " + quoteSQLStringLiteral(comment)
	}
	if inlinePrimaryKey && field.PrimaryKey {
		expr.SQL += " PRIMARY KEY"
	}
	return expr
}

func buildXuguConstraint(constraint *schema.Constraint) (sql string, results []interface{}) {
	// Xugu: CONSTRAINT fk REFERENCES ref_table(ref_cols) — 与 Oracle 风格外键一致，不用 MySQL 占位符拼接。
	var foreignKeys, references []interface{}
	for _, field := range constraint.ForeignKeys {
		foreignKeys = append(foreignKeys, clause.Column{Name: field.DBName})
	}
	for _, field := range constraint.References {
		references = append(references, clause.Column{Name: field.DBName})
	}

	refTable := constraint.ReferenceSchema.Table
	sql = "CONSTRAINT ? FOREIGN KEY ? REFERENCES ??"
	results = []interface{}{
		clause.Column{Name: constraint.Name},
		foreignKeys,
		clause.Table{Name: refTable},
		references,
	}
	if constraint.OnDelete != "" {
		sql += " ON DELETE " + constraint.OnDelete
	}
	return sql, results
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
	return expr
}

func (m Migrator) CurrentDatabase() (name string) {
	_ = m.DB.Raw("select current_database").Row().Scan(&name)
	return
}

func (m Migrator) CreateTable(values ...interface{}) error {
	for _, value := range m.ReorderModels(values, false) {
		tx := m.DB.Session(&gorm.Session{})
		if err := m.RunWithValue(value, func(stmt *gorm.Statement) (errr error) {
			inlinePrimaryKey := len(stmt.Schema.PrimaryFields) == 1
			createTableSQL := "CREATE TABLE ? ("
			sqlVars := []interface{}{currentTable(stmt)}

			for _, dbName := range stmt.Schema.DBNames {
				field := stmt.Schema.FieldsByDBName[dbName]
				createTableSQL += "? ?,"
				sqlVars = append(sqlVars, clause.Column{Name: dbName}, m.columnDefinitionForCreate(field, inlinePrimaryKey))
			}

			if !inlinePrimaryKey && len(stmt.Schema.PrimaryFields) > 0 {
				createTableSQL += "PRIMARY KEY ?,"
				primaryKeys := make([]interface{}, 0, len(stmt.Schema.PrimaryFields))
				for _, field := range stmt.Schema.PrimaryFields {
					primaryKeys = append(primaryKeys, clause.Column{Name: field.DBName})
				}
				sqlVars = append(sqlVars, primaryKeys)
			}

			for _, idx := range stmt.Schema.ParseIndexes() {
				if m.CreateIndexAfterCreateTable {
					defer func(value interface{}, name string) {
						errr = tx.Migrator().CreateIndex(value, name)
					}(value, idx.Name)
				} else {
					if idx.Class != "" {
						createTableSQL += idx.Class + " "
					}
					createTableSQL += "INDEX ? ?,"
					sqlVars = append(sqlVars, clause.Column{Name: idx.Name}, m.BuildIndexOptions(idx.Fields, stmt))
				}
			}

			if !m.DB.DisableForeignKeyConstraintWhenMigrating {
				for _, rel := range stmt.Schema.Relationships.Relations {
					if constraint := rel.ParseConstraint(); constraint != nil && constraint.Schema == stmt.Schema {
						constraintSQL, constraintVars := buildXuguConstraint(constraint)
						createTableSQL += constraintSQL + ","
						sqlVars = append(sqlVars, constraintVars...)
					}
				}
			}

			for _, chk := range stmt.Schema.ParseCheckConstraints() {
				createTableSQL += "CONSTRAINT ? CHECK (?),"
				sqlVars = append(sqlVars, clause.Column{Name: chk.Name}, clause.Expr{SQL: chk.Constraint})
			}

			createTableSQL = strings.TrimSuffix(createTableSQL, ",") + ")"

			if tableOption, ok := m.DB.Get("gorm:table_options"); ok {
				createTableSQL += fmt.Sprint(tableOption)
			}

			errr = tx.Exec(createTableSQL, sqlVars...).Error
			if errr == nil {
				invalidateColumnMetaCache(m.DB, stmt.Table)
			}
			return errr
		}); err != nil {
			return err
		}
	}
	return nil
}

func (m Migrator) AddColumn(value interface{}, field string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		f := stmt.Schema.LookUpField(field)
		if f == nil {
			return fmt.Errorf("failed to look up field with name: %s", field)
		}
		err := m.DB.Exec(
			"ALTER TABLE ? ADD COLUMN ? ?",
			currentTable(stmt), clause.Column{Name: f.DBName}, m.columnDefinitionForCreate(f, false),
		).Error
		if err == nil {
			invalidateColumnMetaCache(m.DB, stmt.Table)
		}
		return err
	})
}

func (m Migrator) DropColumn(value interface{}, name string) error {
	err := m.Migrator.DropColumn(value, name)
	if err == nil {
		_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
			invalidateColumnMetaCache(m.DB, stmt.Table)
			return nil
		})
	}
	return err
}

func (m Migrator) CreateConstraint(value interface{}, name string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		checkConstraints := stmt.Schema.ParseCheckConstraints()
		if chk, ok := checkConstraints[name]; ok {
			err := m.DB.Exec(
				"ALTER TABLE ? ADD CONSTRAINT ? CHECK (?)",
				currentTable(stmt), clause.Column{Name: chk.Name}, clause.Expr{SQL: chk.Constraint},
			).Error
			if err == nil {
				invalidateColumnMetaCache(m.DB, stmt.Table)
			}
			return err
		}

		for _, rel := range stmt.Schema.Relationships.Relations {
			if constraint := rel.ParseConstraint(); constraint != nil && constraint.Name == name {
				constraintSQL, constraintVars := buildXuguConstraint(constraint)
				err := m.DB.Exec(
					"ALTER TABLE ? ADD "+constraintSQL,
					append([]interface{}{currentTable(stmt)}, constraintVars...)...,
				).Error
				if err == nil {
					invalidateColumnMetaCache(m.DB, stmt.Table)
				}
				return err
			}
		}

		err := fmt.Errorf("failed to create constraint with name %v", name)
		if field := stmt.Schema.LookUpField(name); field != nil {
			for _, cc := range checkConstraints {
				if err = m.DB.Migrator().CreateIndex(value, cc.Name); err != nil {
					return err
				}
			}
			for _, rel := range stmt.Schema.Relationships.Relations {
				if constraint := rel.ParseConstraint(); constraint != nil && constraint.Field == field {
					if err = m.DB.Migrator().CreateIndex(value, constraint.Name); err != nil {
						return err
					}
				}
			}
		}
		return err
	})
}

func (m Migrator) RenameTable(oldName, newName interface{}) error {
	return m.DB.Exec(
		"ALTER TABLE ? RENAME TO ?",
		clause.Table{Name: tableNameFromMigrateValue(m.DB, oldName)},
		clause.Table{Name: tableNameFromMigrateValue(m.DB, newName)},
	).Error
}

func tableNameFromMigrateValue(db *gorm.DB, value interface{}) string {
	if v, ok := value.(string); ok {
		return v
	}
	stmt := &gorm.Statement{DB: db}
	if err := stmt.Parse(value); err == nil {
		return stmt.Table
	}
	return fmt.Sprint(value)
}

func (m Migrator) BuildIndexOptions(opts []schema.IndexOption, stmt *gorm.Statement) (results []interface{}) {
	for _, opt := range opts {
		str := stmt.Quote(opt.DBName)
		if opt.Expression != "" {
			str = opt.Expression
		} else if opt.Length > 0 {
			str += fmt.Sprintf("(%d)", opt.Length)
		}
		if opt.Sort != "" {
			str += " " + opt.Sort
		}
		results = append(results, clause.Expr{SQL: str})
	}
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
		err := m.DB.Exec(
			sql,
			currentTable(stmt), clause.Column{Name: field.DBName},
		).Error
		if err == nil {
			invalidateColumnMetaCache(m.DB, stmt.Table)
		}
		return err
	})
}

func (m Migrator) AlterColumn(value interface{}, field string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		if field := stmt.Schema.LookUpField(field); field != nil {
			fileType := m.FullDataTypeOf(field)
			err := m.DB.Exec(
				"ALTER TABLE ? ALTER COLUMN ?  ?",
				currentTable(stmt), clause.Column{Name: field.DBName}, fileType,
			).Error
			if err == nil {
				invalidateColumnMetaCache(m.DB, stmt.Table)
			}
			return err
		}
		return fmt.Errorf("failed to look up field with name: %s", field)
	})
}

func (m Migrator) RenameIndex(value interface{}, oldName, newName string) error {
	if m.Dialector.Config != nil && m.Dialector.DontSupportRenameIndex {
		return fmt.Errorf("xugu: rename index is disabled by DontSupportRenameIndex")
	}
	err := m.RunWithValue(value, func(stmt *gorm.Statement) error {
		return m.DB.Exec(
			"ALTER INDEX ?.? RENAME TO ?",
			currentTable(stmt), clause.Column{Name: oldName}, clause.Column{Name: newName},
		).Error
	})
	if err == nil {
		_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
			invalidateColumnMetaCache(m.DB, stmt.Table)
			return nil
		})
	}
	return err
}

func (m Migrator) RenameColumn(value interface{}, oldName, newName string) error {
	if m.Dialector.Config != nil && m.Dialector.DontSupportRenameColumn {
		return fmt.Errorf("xugu: rename column is disabled by DontSupportRenameColumn")
	}
	err := m.RunWithValue(value, func(stmt *gorm.Statement) error {
		if field := stmt.Schema.LookUpField(oldName); field != nil {
			oldName = field.DBName
		}
		if field := stmt.Schema.LookUpField(newName); field != nil {
			newName = field.DBName
		}
		return m.DB.Exec(
			"ALTER TABLE ? RENAME ? TO ? CASCADE",
			currentTable(stmt), clause.Column{Name: oldName}, clause.Column{Name: newName},
		).Error
	})
	if err == nil {
		_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
			invalidateColumnMetaCache(m.DB, stmt.Table)
			return nil
		})
	}
	return err
}

func (m Migrator) CreateIndex(value interface{}, name string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		idx := stmt.Schema.LookIndex(name)
		if idx == nil {
			return fmt.Errorf("failed to create index with name %v", name)
		}

		opts := m.BuildIndexOptions(idx.Fields, stmt)
		createIndexSQL := "CREATE "
		if idx.Class != "" {
			createIndexSQL += idx.Class + " "
		}
		createIndexSQL += "INDEX ? ON ? ("
		for i := range opts {
			if i > 0 {
				createIndexSQL += ","
			}
			createIndexSQL += "?"
		}
		createIndexSQL += ")"

		args := []interface{}{clause.Column{Name: idx.Name}, clause.Table{Name: stmt.Table}}
		args = append(args, opts...)
		err := m.DB.Exec(createIndexSQL, args...).Error
		if err == nil {
			invalidateColumnMetaCache(m.DB, stmt.Table)
		}
		return err
	})
}

func (m Migrator) ColumnTypes(value interface{}) (columnTypes []gorm.ColumnType, err error) {
	err = m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase, table := m.CurrentSchema(stmt, stmt.Table)

		driverByName := make(map[string]*sql.ColumnType)
		rows, rowErr := m.DB.Session(&gorm.Session{}).Table(table).Limit(1).Rows()
		if rowErr == nil {
			rawColumnTypes, ctErr := rows.ColumnTypes()
			_ = rows.Close()
			if ctErr == nil {
				for _, c := range rawColumnTypes {
					if c != nil {
						driverByName[c.Name()] = c
					}
				}
			}
		}

		metaByCol := make(map[string]columnMeta)
		orderedColNames := make([]string, 0)
		const columnTypeSQL = `
select a.col_name, a.type_name, a.def_val, a.comments, a.not_null,
       max(case when b.cons_type = 'U' then 1 else 0 end) as is_unique
from all_columns a
left join all_constraints b
  on a.db_id = b.db_id and a.table_id = b.table_id and b.define = '"' || a.col_name || '"'
where a.db_id = (select db_id from all_databases where db_name = ?)
  and a.table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name = ?) and table_name = ?)
group by a.col_name, a.type_name, a.def_val, a.comments, a.not_null, a.col_no
order by a.col_no`

		metaRows, metaErr := m.DB.Raw(columnTypeSQL, currentDatabase, currentDatabase, table).Rows()
		if metaErr == nil {
			defer metaRows.Close()
			for metaRows.Next() {
				var (
					colName  string
					typeName sql.NullString
					defVal   sql.NullString
					comments sql.NullString
					notNull  sql.NullBool
					isUnique sql.NullInt64
				)
				if scanErr := metaRows.Scan(&colName, &typeName, &defVal, &comments, &notNull, &isUnique); scanErr != nil {
					return scanErr
				}
				meta := columnMeta{}
				if typeName.Valid {
					meta.dbType = strings.ToLower(typeName.String)
				}
				if isUnique.Valid {
					meta.unique = isUnique.Int64 > 0
				}
				if notNull.Valid {
					meta.notNull = notNull.Bool
					meta.hasNotNull = true
				}
				if defVal.Valid {
					meta.defaultVal = defVal.String
					switch meta.defaultVal {
					case "CAST(FALSE AS BOOLEAN)":
						meta.defaultVal = "0"
					case "CAST(TRUE AS BOOLEAN)":
						meta.defaultVal = "1"
					}
					meta.defaultVal = strings.Trim(meta.defaultVal, "'")
					meta.hasDefault = meta.defaultVal != ""
				}
				if comments.Valid {
					meta.comment = comments.String
				}
				metaByCol[colName] = meta
				orderedColNames = append(orderedColNames, colName)
			}
			if err := metaRows.Err(); err != nil {
				return err
			}
		}

		storeColumnMetaCache(m.DB, table, metaByCol)

		seen := make(map[string]struct{}, len(orderedColNames)+len(driverByName))
		appendColumn := func(name string, meta columnMeta, hasMeta bool, driver *sql.ColumnType) {
			if _, dup := seen[name]; dup {
				return
			}
			ct := xuguColumnType{name: name, dbType: meta.dbType, meta: meta, hasMeta: hasMeta, driver: driver}
			columnTypes = append(columnTypes, ct)
			seen[name] = struct{}{}
		}
		for _, colName := range orderedColNames {
			meta := metaByCol[colName]
			appendColumn(colName, meta, true, driverByName[colName])
		}
		for name, d := range driverByName {
			if _, ok := seen[name]; !ok {
				appendColumn(name, columnMeta{}, false, d)
			}
		}
		if len(columnTypes) == 0 && metaErr != nil {
			return metaErr
		}
		return nil
	})
	return columnTypes, err
}

func (m Migrator) lookupColumnMeta(table, colName string) (columnMeta, bool) {
	key := columnMetaCacheKey(m.DB, table)
	if v, ok := tableColumnMetaCache.Load(key); ok {
		if metaByCol, ok := v.(map[string]columnMeta); ok {
			meta, found := metaByCol[colName]
			return meta, found
		}
	}
	return columnMeta{}, false
}

func (m Migrator) MigrateColumn(value interface{}, field *schema.Field, columnType gorm.ColumnType) error {
	if columnType == nil || field == nil || field.Schema == nil {
		return nil
	}

	tableName := field.Schema.Table
	meta, hasMeta := m.lookupColumnMeta(tableName, field.DBName)

	fullDataType := strings.TrimSpace(strings.ToLower(m.FullDataTypeOf(field).SQL))
	realDataType := strings.ToLower(columnType.DatabaseTypeName())
	if hasMeta && meta.dbType != "" {
		realDataType = meta.dbType
	}

	var (
		alterColumn  bool
		alterComment bool
		isSameType   = fullDataType == realDataType
	)

	if !field.PrimaryKey && !strings.HasPrefix(fullDataType, realDataType) {
		for _, alias := range m.GetTypeAliases(realDataType) {
			if strings.HasPrefix(fullDataType, alias) {
				isSameType = true
				break
			}
		}
		if !isSameType {
			alterColumn = true
		}
	}

	if !isSameType {
		if length, ok := columnType.Length(); ok && length != int64(field.Size) {
			if length > 0 && field.Size > 0 {
				alterColumn = true
			} else {
				matches2 := regFullDataType.FindAllStringSubmatch(fullDataType, -1)
				if !field.PrimaryKey && len(matches2) == 1 && matches2[0][1] != fmt.Sprint(length) {
					alterColumn = true
				}
			}
		}

		if precision, _, ok := columnType.DecimalSize(); ok && int64(field.Precision) != precision {
			if regexp.MustCompile(fmt.Sprintf("[^0-9]%d[^0-9]", field.Precision)).MatchString(m.Migrator.DataTypeOf(field)) {
				alterColumn = true
			}
		}
	}

	if nullable, ok := columnType.Nullable(); ok && nullable == field.NotNull {
		if !field.PrimaryKey && nullable {
			alterColumn = true
		}
	}

	if hasMeta && meta.unique != field.Unique && !field.PrimaryKey {
		alterColumn = true
	}

	if !field.PrimaryKey {
		currentDefaultNotNull := field.HasDefaultValue && (field.DefaultValueInterface != nil || !strings.EqualFold(field.DefaultValue, "NULL"))
		dv := meta.defaultVal
		dvNotNull := hasMeta && meta.hasDefault
		if dvNotNull && !currentDefaultNotNull {
			alterColumn = true
		} else if !dvNotNull && currentDefaultNotNull {
			alterColumn = true
		} else if hasMeta && ((field.GORMDataType != schema.Time && dv != field.DefaultValue) ||
			(field.GORMDataType == schema.Time && !strings.EqualFold(strings.TrimSuffix(dv, "()"), strings.TrimSuffix(field.DefaultValue, "()")))) {
			if currentDefaultNotNull || dvNotNull {
				alterColumn = true
			}
		}
	}

	if alterColumn {
		return m.AlterColumn(value, field.DBName)
	}

	if hasMeta && meta.comment != fieldComment(field) && !field.PrimaryKey {
		alterComment = true
	}
	if alterComment {
		return m.AlterColumnComment(value, field.DBName)
	}

	return nil
}

func (m Migrator) DropTable(values ...interface{}) error {
	values = m.ReorderModels(values, false)
	for i := len(values) - 1; i >= 0; i-- {
		tx := m.DB.Session(&gorm.Session{})
		if err := m.RunWithValue(values[i], func(stmt *gorm.Statement) error {
			table := stmt.Table
			err := tx.Exec("DROP TABLE IF EXISTS ? CASCADE", currentTable(stmt)).Error
			if err == nil {
				invalidateColumnMetaCache(m.DB, table)
			}
			return err
		}); err != nil {
			return err
		}
	}
	return nil
}

func (m Migrator) DropConstraint(value interface{}, name string) error {
	return m.RunWithValue(value, func(stmt *gorm.Statement) error {
		constraint, chk, _ := guessConstraintAndTable(stmt, name)
		if chk != nil {
			return m.DB.Exec(
				"ALTER TABLE ? DROP CONSTRAINT ?",
				currentTable(stmt), clause.Column{Name: chk.Name},
			).Error
		}
		if constraint != nil {
			name = constraint.Name
		}

		if err := m.DB.Exec(
			"ALTER TABLE ? DROP CONSTRAINT ?",
			currentTable(stmt), clause.Column{Name: name},
		).Error; err == nil {
			return nil
		}
		return m.DropIndex(value, name)
	})
}

func (m Migrator) GetTables() (tableList []string, err error) {
	err = m.DB.Raw(
		"select table_name from all_tables where db_id = (select db_id from all_databases where db_name = ? );",
		m.CurrentDatabase(),
	).Scan(&tableList).Error
	return
}

func (m Migrator) HasTable(value interface{}) bool {
	var count int64
	m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase := m.CurrentDatabase()
		return m.DB.Raw(
			"SELECT count(*) FROM all_tables WHERE db_id  = (select db_id from all_databases where db_name = ?) AND table_name = ?",
			currentDatabase, stmt.Table,
		).Row().Scan(&count)
	})
	return count > 0
}

func (m Migrator) HasColumn(value interface{}, field string) bool {
	var count int64
	m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase := m.CurrentDatabase()
		name := field
		if f := stmt.Schema.LookUpField(field); f != nil {
			name = f.DBName
		}
		return m.DB.Raw(
			"select count(*) from all_columns where  db_id = (select db_id from all_databases where db_name = ?) and table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name =? ) and table_name = ?) and col_name = ?",
			currentDatabase, currentDatabase, stmt.Table, name,
		).Row().Scan(&count)
	})
	return count > 0
}

func (m Migrator) HasConstraint(value interface{}, name string) bool {
	var count int64
	m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase := m.CurrentDatabase()
		constraint, chk, _ := guessConstraintAndTable(stmt, name)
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
	err := m.RunWithValue(value, func(stmt *gorm.Statement) error {
		if stmt.Schema != nil {
			if idx := stmt.Schema.LookIndex(name); idx != nil {
				name = idx.Name
			}
		}
		table := currentTable(stmt)
		index := clause.Column{Name: name}
		if err := m.DB.Exec("DROP INDEX ?.?", table, index).Error; err == nil {
			return nil
		}
		if err := m.DB.Exec("ALTER TABLE ? DROP INDEX ?", table, index).Error; err == nil {
			return nil
		}
		return m.DB.Exec("DROP INDEX ?", index).Error
	})
	if err == nil {
		_ = m.RunWithValue(value, func(stmt *gorm.Statement) error {
			invalidateColumnMetaCache(m.DB, stmt.Table)
			return nil
		})
	}
	return err
}

func (m Migrator) CurrentSchema(stmt *gorm.Statement, table string) (string, string) {
	if tables := strings.Split(table, `.`); len(tables) == 2 {
		return tables[0], tables[1]
	}
	return m.CurrentDatabase(), table
}

func (m Migrator) GetTypeAliases(databaseTypeName string) []string {
	return typeAliasMap[strings.ToLower(databaseTypeName)]
}

func (m Migrator) HasIndex(value interface{}, name string) bool {
	var count int64
	m.RunWithValue(value, func(stmt *gorm.Statement) error {
		currentDatabase := m.CurrentDatabase()
		if stmt.Schema != nil {
			if idx := stmt.Schema.LookIndex(name); idx != nil {
				name = idx.Name
			}
		}
		return m.DB.Raw(
			"SELECT count(*) FROM all_indexes WHERE db_id = (select db_id from all_databases where db_name = ?) AND table_id = (select table_id from all_tables where db_id = (select db_id from all_databases where db_name = ?) and table_name = ?) AND index_name = ?",
			currentDatabase, currentDatabase, stmt.Table, name,
		).Row().Scan(&count)
	})
	return count > 0
}

func guessConstraintAndTable(stmt *gorm.Statement, name string) (*schema.Constraint, *schema.Check, string) {
	if stmt.Schema == nil {
		return nil, nil, stmt.Table
	}

	checkConstraints := stmt.Schema.ParseCheckConstraints()
	if chk, ok := checkConstraints[name]; ok {
		return nil, &chk, stmt.Table
	}

	getTable := func(rel *schema.Relationship) string {
		switch rel.Type {
		case schema.HasOne, schema.HasMany:
			return rel.FieldSchema.Table
		case schema.Many2Many:
			return rel.JoinTable.Table
		}
		return stmt.Table
	}

	for _, rel := range stmt.Schema.Relationships.Relations {
		if constraint := rel.ParseConstraint(); constraint != nil && constraint.Name == name {
			return constraint, nil, getTable(rel)
		}
	}

	if field := stmt.Schema.LookUpField(name); field != nil {
		for k, chk := range checkConstraints {
			if k == field.Name {
				c := chk
				return nil, &c, stmt.Table
			}
		}
		for _, rel := range stmt.Schema.Relationships.Relations {
			if constraint := rel.ParseConstraint(); constraint != nil && constraint.Field == field {
				return constraint, nil, stmt.Table
			}
		}
	}

	return nil, nil, stmt.Table
}
