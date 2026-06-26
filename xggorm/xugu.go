package xggorm

import (
	"context"
	"database/sql"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

const (
	AutoRandomTag     = "auto_random()" // TiDB tag; mapped to Xugu identity on migrate
	maxMergeBatchRows = 256
	minServerVersion  = "12.0.0"
)

var serverVersionRegexp = regexp.MustCompile(`(\d+\.\d+\.\d+)`)

type Config struct {
	DriverName               string
	ServerVersion            string
	DSN                      string
	Conn                     gorm.ConnPool
	DefaultStringSize        uint
	DefaultDatetimePrecision *int
	DisableWithReturning     bool // reserved: Xugu RETURNING not supported yet; keeps WithReturning false
	DisableDatetimePrecision bool
	DontSupportRenameIndex   bool
	DontSupportRenameColumn  bool
}

type Dialector struct {
	*Config
}

var defaultDatetimePrecision = 3

func Open(dsn string) gorm.Dialector {
	return &Dialector{Config: &Config{DSN: dsn}}
}

func New(config Config) gorm.Dialector {
	return &Dialector{Config: &config}
}

func (dialector Dialector) Name() string {
	return "xugu"
}

func (dialector Dialector) NowFunc(n int) func() time.Time {
	return func() time.Time {
		round := time.Second / time.Duration(math.Pow10(n))
		return time.Now().Round(round)
	}
}

func (dialector Dialector) Apply(config *gorm.Config) error {
	dialector.applyNowFunc(config)
	return nil
}

func (dialector Dialector) applyNowFunc(config *gorm.Config) {
	if config == nil || config.NowFunc != nil {
		return
	}
	precision := defaultDatetimePrecision
	if dialector.DefaultDatetimePrecision != nil {
		precision = *dialector.DefaultDatetimePrecision
	}
	config.NowFunc = dialector.NowFunc(precision)
}

func (dialector Dialector) Initialize(db *gorm.DB) (err error) {
	if dialector.DriverName == "" {
		dialector.DriverName = "xugu"
	}

	if dialector.DefaultDatetimePrecision == nil {
		dialector.DefaultDatetimePrecision = &defaultDatetimePrecision
	}

	dialector.applyNowFunc(db.Config)

	if dialector.Conn != nil {
		db.ConnPool = dialector.Conn
	} else {
		db.ConnPool, err = sql.Open(dialector.DriverName, dialector.DSN)
		if err != nil {
			return err
		}
	}

	// Xugu does not support RETURNING yet; WithReturning stays false even when DisableWithReturning is false.
	callbackConfig := &callbacks.Config{
		WithReturning: false,
	}
	callbacks.RegisterDefaultCallbacks(db, callbackConfig)
	db.Callback().Create().Replace("gorm:create", dialector.createWithMerge(callbackConfig))

	for k, v := range dialector.ClauseBuilders() {
		db.ClauseBuilders[k] = v
	}

	if pool, ok := db.ConnPool.(*sql.DB); ok && dialector.ServerVersion == "" {
		var raw string
		if err := pool.QueryRowContext(context.Background(), "select version()").Scan(&raw); err == nil {
			dialector.ServerVersion = parseServerVersion(raw)
		}
	}
	if dialector.ServerVersion != "" && !checkVersion(dialector.ServerVersion, minServerVersion) && db.Logger != nil {
		db.Logger.Warn(context.Background(), "xugu server %s is below recommended %s", dialector.ServerVersion, minServerVersion)
	}
	return nil
}

const (
	ClauseOnConflict = "ON CONFLICT"
	ClauseValues     = "VALUES"
)

func (dialector Dialector) ClauseBuilders() map[string]clause.ClauseBuilder {
	return map[string]clause.ClauseBuilder{
		ClauseOnConflict: func(c clause.Clause, builder clause.Builder) {
			_ = c
			_ = builder
		},
		ClauseValues: func(c clause.Clause, builder clause.Builder) {
			if values, ok := c.Expression.(clause.Values); ok && len(values.Columns) == 0 {
				builder.WriteString("VALUES()")
				return
			}
			c.Build(builder)
		},
	}
}

func (dialector Dialector) createWithMerge(config *callbacks.Config) func(db *gorm.DB) {
	defaultCreate := callbacks.Create(config)
	return func(db *gorm.DB) {
		if db.Error != nil {
			return
		}

		c, ok := db.Statement.Clauses[ClauseOnConflict]
		if !ok {
			defaultCreate(db)
			return
		}

		onConflict, ok := c.Expression.(clause.OnConflict)
		if !ok {
			defaultCreate(db)
			return
		}

		values := callbacks.ConvertToCreateValues(db.Statement)
		if db.Error != nil {
			return
		}

		db.Statement.SQL.Reset()
		db.Statement.Vars = nil
		if err := dialector.buildMergeIntoSQL(db.Statement, values, onConflict); err != nil {
			db.AddError(err)
			return
		}

		if db.DryRun || db.Error != nil {
			return
		}

		result, err := db.Statement.ConnPool.ExecContext(
			db.Statement.Context, db.Statement.SQL.String(), db.Statement.Vars...,
		)
		if err != nil {
			db.AddError(err)
			return
		}

		db.RowsAffected, _ = result.RowsAffected()
		if insertID, err := result.LastInsertId(); err == nil && insertID > 0 {
			applyLastInsertID(db, config, insertID)
		}
	}
}

func (dialector Dialector) buildMergeIntoSQL(
	stmt *gorm.Statement,
	values clause.Values,
	onConflict clause.OnConflict,
) error {
	if len(values.Columns) == 0 || len(values.Values) == 0 {
		return gorm.ErrInvalidData
	}
	if len(values.Values) > maxMergeBatchRows {
		return fmt.Errorf("xugu merge: batch size %d exceeds limit %d", len(values.Values), maxMergeBatchRows)
	}

	conflictColumns := onConflict.Columns
	if len(conflictColumns) == 0 && stmt.Schema != nil {
		for _, field := range stmt.Schema.PrimaryFields {
			conflictColumns = append(conflictColumns, clause.Column{Name: field.DBName})
		}
	}
	if len(conflictColumns) == 0 {
		return fmt.Errorf("xugu merge requires conflict columns")
	}

	assignments := onConflict.DoUpdates
	if !onConflict.DoNothing && len(assignments) == 0 {
		var column clause.Column
		if stmt.Schema != nil && stmt.Schema.PrioritizedPrimaryField != nil {
			column = clause.Column{Name: stmt.Schema.PrioritizedPrimaryField.DBName}
		} else if len(values.Columns) > 0 {
			column = values.Columns[0]
		}
		if column.Name != "" {
			assignments = []clause.Assignment{{Column: column, Value: clause.Column{Table: "S", Name: column.Name}}}
		}
	}

	stmt.SQL.WriteString("MERGE INTO ")
	stmt.SQL.WriteString(stmt.Quote(clause.Table{Name: stmt.Table}))
	stmt.SQL.WriteString(" T USING (")

	for rowIdx, rowValues := range values.Values {
		if rowIdx > 0 {
			stmt.SQL.WriteString(" UNION ALL ")
		}
		stmt.SQL.WriteString("SELECT ")
		for colIdx, col := range values.Columns {
			if colIdx > 0 {
				stmt.SQL.WriteString(", ")
			}
			stmt.AddVar(&stmt.SQL, rowValues[colIdx])
			stmt.SQL.WriteString(" AS ")
			stmt.SQL.WriteString(stmt.Quote(clause.Column{Name: col.Name}))
		}
		stmt.SQL.WriteString(" FROM DUAL")
	}

	stmt.SQL.WriteString(") S ON (")
	for idx, col := range conflictColumns {
		if idx > 0 {
			stmt.SQL.WriteString(" AND ")
		}
		stmt.SQL.WriteString(stmt.Quote(clause.Column{Table: "T", Name: col.Name}))
		stmt.SQL.WriteString(" = ")
		stmt.SQL.WriteString(stmt.Quote(clause.Column{Table: "S", Name: col.Name}))
	}
	stmt.SQL.WriteString(")")

	if !onConflict.DoNothing && len(assignments) > 0 {
		stmt.SQL.WriteString(" WHEN MATCHED THEN UPDATE SET ")
		for idx, assignment := range assignments {
			if idx > 0 {
				stmt.SQL.WriteString(", ")
			}
			stmt.SQL.WriteString(stmt.Quote(clause.Column{Table: "T", Name: assignment.Column.Name}))
			stmt.SQL.WriteString(" = ")
			if col, ok := assignment.Value.(clause.Column); ok {
				if col.Table == "excluded" || col.Table == "" {
					stmt.SQL.WriteString(stmt.Quote(clause.Column{Table: "S", Name: col.Name}))
				} else {
					stmt.SQL.WriteString(stmt.Quote(col))
				}
			} else {
				stmt.AddVar(&stmt.SQL, assignment.Value)
			}
		}
	}

	stmt.SQL.WriteString(" WHEN NOT MATCHED THEN INSERT (")
	for idx, col := range values.Columns {
		if idx > 0 {
			stmt.SQL.WriteString(",")
		}
		stmt.SQL.WriteString(stmt.Quote(clause.Column{Name: col.Name}))
	}
	stmt.SQL.WriteString(") VALUES (")
	for idx, col := range values.Columns {
		if idx > 0 {
			stmt.SQL.WriteString(",")
		}
		stmt.SQL.WriteString(stmt.Quote(clause.Column{Table: "S", Name: col.Name}))
	}
	stmt.SQL.WriteString(")")

	return nil
}

func (dialector Dialector) DefaultValueOf(field *schema.Field) clause.Expression {
	return clause.Expr{SQL: "DEFAULT"}
}

func (dialector Dialector) Migrator(db *gorm.DB) gorm.Migrator {
	return Migrator{
		Migrator: migrator.Migrator{
			Config: migrator.Config{
				DB:                          db,
				Dialector:                   dialector,
				CreateIndexAfterCreateTable: true,
			},
		},
		Dialector: dialector,
	}
}

func (dialector Dialector) BindVarTo(writer clause.Writer, stmt *gorm.Statement, v interface{}) {
	writer.WriteByte('?')
}

func (dialector Dialector) QuoteTo(writer clause.Writer, str string) {
	var (
		underQuoted, selfQuoted bool
		continuousBacktick      int8
		shiftDelimiter          int8
	)

	for _, v := range []byte(str) {
		switch v {
		case '`':
			continuousBacktick++
			if continuousBacktick == 2 {
				writer.WriteString("``")
				continuousBacktick = 0
			}
		case '.':
			if continuousBacktick > 0 || !selfQuoted {
				shiftDelimiter = 0
				underQuoted = false
				continuousBacktick = 0
				writer.WriteByte('`')
			}
			writer.WriteByte(v)
			continue
		default:
			if shiftDelimiter-continuousBacktick <= 0 && !underQuoted {
				writer.WriteByte('`')
				underQuoted = true
				if selfQuoted = continuousBacktick > 0; selfQuoted {
					continuousBacktick -= 1
				}
			}

			for ; continuousBacktick > 0; continuousBacktick -= 1 {
				writer.WriteString("``")
			}

			writer.WriteByte(v)
		}
		shiftDelimiter++
	}

	if continuousBacktick > 0 && !selfQuoted {
		writer.WriteString("``")
	}
	writer.WriteByte('`')
}

func parseServerVersion(raw string) string {
	if m := serverVersionRegexp.FindStringSubmatch(raw); len(m) > 1 {
		return m[1]
	}
	return strings.TrimSpace(raw)
}

func applyLastInsertID(db *gorm.DB, config *callbacks.Config, insertID int64) {
	if db.Statement.Schema == nil {
		return
	}
	pkField := db.Statement.Schema.PrioritizedPrimaryField
	if pkField == nil || (!pkField.AutoIncrement && !pkField.HasDefaultValue) {
		return
	}

	switch db.Statement.ReflectValue.Kind() {
	case reflect.Slice, reflect.Array:
		if config != nil && config.LastInsertIDReversed {
			for i := db.Statement.ReflectValue.Len() - 1; i >= 0; i-- {
				rv := db.Statement.ReflectValue.Index(i)
				if reflect.Indirect(rv).Kind() != reflect.Struct {
					break
				}
				if _, isZero := pkField.ValueOf(rv); isZero {
					db.AddError(pkField.Set(rv, insertID))
					insertID--
				}
			}
		} else {
			for i := 0; i < db.Statement.ReflectValue.Len(); i++ {
				rv := db.Statement.ReflectValue.Index(i)
				if reflect.Indirect(rv).Kind() != reflect.Struct {
					break
				}
				if _, isZero := pkField.ValueOf(rv); isZero {
					db.AddError(pkField.Set(rv, insertID))
					insertID++
				}
			}
		}
	case reflect.Struct:
		if insertID > 0 {
			if _, isZero := pkField.ValueOf(db.Statement.ReflectValue); isZero {
				db.AddError(pkField.Set(db.Statement.ReflectValue, insertID))
			}
		}
	}
}

func (dialector Dialector) Explain(sql string, vars ...interface{}) string {
	return logger.ExplainSQL(sql, nil, `'`, vars...)
}

func (dialector Dialector) DataTypeOf(field *schema.Field) string {
	switch field.DataType {
	case schema.Bool:
		return "boolean"
	case schema.Int, schema.Uint:
		return dialector.getSchemaIntAndUnitType(field)
	case schema.Float:
		return dialector.getSchemaFloatType(field)
	case schema.String:
		return dialector.getSchemaStringType(field)
	case schema.Time:
		return dialector.getSchemaTimeType(field)
	case schema.Bytes:
		return dialector.getSchemaBytesType(field)
	default:
		return dialector.getSchemaCustomType(field)
	}
}

func (dialector Dialector) getSchemaFloatType(field *schema.Field) string {
	if field.Precision > 0 {
		return fmt.Sprintf("numeric(%d, %d)", field.Precision, field.Scale)
	}
	if field.Size <= 32 {
		return "float"
	}
	return "double"
}

func (dialector Dialector) getSchemaStringType(field *schema.Field) string {
	size := field.Size
	if size == 0 {
		if dialector.DefaultStringSize > 0 {
			size = int(dialector.DefaultStringSize)
		} else {
			hasIndex := field.TagSettings["INDEX"] != "" || field.TagSettings["UNIQUE"] != ""
			if field.PrimaryKey || field.HasDefaultValue || hasIndex {
				size = 191
			}
		}
	}

	if size >= 65536 && size <= int(math.Pow(2, 24)) {
		return "clob"
	}
	if size > int(math.Pow(2, 24)) || size <= 0 {
		return "clob"
	}
	return fmt.Sprintf("varchar(%d)", size)
}

func (dialector Dialector) getSchemaTimeType(field *schema.Field) string {
	precision := field.Precision
	if !dialector.DisableDatetimePrecision && precision == 0 {
		precision = *dialector.DefaultDatetimePrecision
	}

	var precisionSQL string
	if precision > 0 {
		precisionSQL = fmt.Sprintf("(%d)", precision)
	}
	if field.NotNull || field.PrimaryKey {
		return "datetime" + precisionSQL
	}
	return "datetime" + precisionSQL + " NULL"
}

func (dialector Dialector) getSchemaBytesType(field *schema.Field) string {
	return "blob"
}

func autoRandomType(field *schema.Field) (bool, string) {
	if field.PrimaryKey && field.HasDefaultValue &&
		strings.ToLower(strings.TrimSpace(field.DefaultValue)) == AutoRandomTag {
		field.DefaultValue = ""
		return true, "bigint identity"
	}
	return false, ""
}

var identitySeedRegexp = regexp.MustCompile(`^\d+$`)

func identitySeed(field *schema.Field) string {
	if seed := strings.TrimSpace(field.TagSettings["AUTO_INCREMENT"]); seed != "" {
		if identitySeedRegexp.MatchString(seed) {
			return seed
		}
		return ""
	}
	tag := field.StructField.Tag.Get("gorm")
	if idx := strings.Index(tag, "AUTO_INCREMENT:"); idx >= 0 {
		rest := tag[idx+len("AUTO_INCREMENT:"):]
		if semi := strings.Index(rest, ";"); semi >= 0 {
			rest = rest[:semi]
		}
		rest = strings.TrimSpace(rest)
		if identitySeedRegexp.MatchString(rest) {
			return rest
		}
	}
	return ""
}

func (dialector Dialector) getSchemaIntAndUnitType(field *schema.Field) string {
	if autoRandom, typeString := autoRandomType(field); autoRandom {
		return typeString
	}

	constraint := func(sqlType string) string {
		if field.AutoIncrement {
			if seed := identitySeed(field); seed != "" {
				sqlType += " identity(" + seed + ",1)"
			} else {
				sqlType += " identity"
			}
		}
		return sqlType
	}

	switch {
	case field.Size <= 8:
		return constraint("tinyint")
	case field.Size <= 16:
		return constraint("smallint")
	case field.Size <= 24:
		return constraint("int")
	case field.Size <= 32:
		return constraint("int")
	default:
		return constraint("bigint")
	}
}

func (dialector Dialector) getSchemaCustomType(field *schema.Field) string {
	sqlType := strings.ToLower(string(field.DataType))

	switch sqlType {
	case "mediumint":
		sqlType = "int"
	case "tinyblob", "mediumblob", "longblob", "varbinary", "binary":
		sqlType = "blob"
	}

	if field.AutoIncrement && !strings.Contains(sqlType, " identity") {
		sqlType += " identity"
	}
	return sqlType
}

func (dialector Dialector) SavePoint(tx *gorm.DB, name string) error {
	if err := validateSavePointName(name); err != nil {
		return err
	}
	return tx.Exec("SAVEPOINT " + name).Error
}

func (dialector Dialector) RollbackTo(tx *gorm.DB, name string) error {
	if err := validateSavePointName(name); err != nil {
		return err
	}
	return tx.Exec("ROLLBACK TO SAVEPOINT " + name).Error
}

func validateSavePointName(name string) error {
	if name == "" || len(name) > 128 {
		return fmt.Errorf("xugu: invalid savepoint name")
	}
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			continue
		}
		return fmt.Errorf("xugu: invalid savepoint name %q", name)
	}
	return nil
}

func checkVersion(newVersion, oldVersion string) bool {
	if newVersion == oldVersion {
		return true
	}

	versionTrimmerRegexp := regexp.MustCompile(`^(\d+).*$`)
	newVersions := strings.Split(newVersion, ".")
	oldVersions := strings.Split(oldVersion, ".")
	for idx, nv := range newVersions {
		if len(oldVersions) <= idx {
			return true
		}
		nvi, _ := strconv.Atoi(versionTrimmerRegexp.ReplaceAllString(nv, "$1"))
		ovi, _ := strconv.Atoi(versionTrimmerRegexp.ReplaceAllString(oldVersions[idx], "$1"))
		if nvi == ovi {
			continue
		}
		return nvi > ovi
	}
	return false
}
