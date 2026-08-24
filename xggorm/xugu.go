package xggorm

import (
	"fmt"
	"log"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	_ "gitee.com/XuguDB/go-xugu-driver"
	"github.com/jinzhu/gorm"
)

const (
	AutoRandomTag            = "auto_random()" // TiDB tag; mapped to Xugu identity on migrate
	minServerVersion         = "12.0.0"
	defaultDatetimePrecision = 3
	defaultStringSize        = 191
)

var serverVersionRegexp = regexp.MustCompile(`(?:^|[^0-9])(\d+\.\d+(?:\.\d+)?)(?:[^0-9]|$)`)
var savepointNameRegexp = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Config holds optional dialect defaults.
type Config struct {
	DefaultStringSize        uint
	DefaultDatetimePrecision int
	DisableDatetimePrecision bool
}

func defaultConfig() Config {
	return Config{DefaultDatetimePrecision: defaultDatetimePrecision}
}

type xugu struct {
	db     gorm.SQLCommon
	config Config
	gorm.DefaultForeignKeyNamer
}

func init() {
	gorm.RegisterDialect("xugu", &xugu{config: defaultConfig()})
}

// Open connects to Xugu with the registered "xugu" dialect.
func Open(dsn string) (*gorm.DB, error) {
	return gorm.Open("xugu", dsn)
}

func (xugu) GetName() string {
	return "xugu"
}

func (s *xugu) SetDB(db gorm.SQLCommon) {
	s.db = db
}

func (xugu) BindVar(i int) string {
	return "?"
}

func (xugu) Quote(key string) string {
	if key == "" {
		return "``"
	}

	var (
		buf                strings.Builder
		underQuoted        bool
		selfQuoted         bool
		continuousBacktick int8
		shiftDelimiter     int8
	)

	for _, v := range []byte(key) {
		switch v {
		case '`':
			continuousBacktick++
			if continuousBacktick == 2 {
				buf.WriteString("``")
				continuousBacktick = 0
			}
		case '.':
			if continuousBacktick > 0 || !selfQuoted {
				shiftDelimiter = 0
				underQuoted = false
				continuousBacktick = 0
				buf.WriteByte('`')
			}
			buf.WriteByte(v)
			continue
		default:
			if shiftDelimiter-continuousBacktick <= 0 && !underQuoted {
				buf.WriteByte('`')
				underQuoted = true
				if selfQuoted = continuousBacktick > 0; selfQuoted {
					continuousBacktick--
				}
			}
			for ; continuousBacktick > 0; continuousBacktick-- {
				buf.WriteString("``")
			}
			buf.WriteByte(v)
		}
		shiftDelimiter++
	}

	if continuousBacktick > 0 && !selfQuoted {
		buf.WriteString("``")
	}
	if underQuoted || !selfQuoted {
		buf.WriteByte('`')
	}
	return buf.String()
}

func (s *xugu) fieldCanAutoIncrement(field *gorm.StructField) bool {
	if value, ok := field.TagSettingsGet("AUTO_INCREMENT"); ok {
		return strings.ToLower(value) != "false"
	}
	return field.IsPrimaryKey
}

func (s *xugu) DataTypeOf(field *gorm.StructField) string {
	if field == nil {
		panic("invalid nil field for xugu SQL type")
	}
	dataValue, sqlType, size, additionalType := gorm.ParseFieldStructForDialect(field, s)

	if _, ok := field.TagSettingsGet("AUTO_INCREMENT"); ok {
		if _, hasIndex := field.TagSettingsGet("INDEX"); !hasIndex && !field.IsPrimaryKey {
			field.TagSettingsDelete("AUTO_INCREMENT")
		}
	}

	if sqlType == "" {
		if autoRandom, mapped := autoRandomType(field); autoRandom {
			sqlType = mapped
		} else {
			sqlType = s.inferSQLType(dataValue, field, size)
		}
	} else {
		sqlType = s.normalizeCustomType(strings.ToLower(sqlType), field)
	}

	additionalType = s.normalizeAdditionalType(field, additionalType)
	if strings.TrimSpace(additionalType) == "" {
		return sqlType
	}
	return fmt.Sprintf("%v %v", sqlType, additionalType)
}

func (s *xugu) inferSQLType(dataValue reflect.Value, field *gorm.StructField, size int) string {
	switch dataValue.Kind() {
	case reflect.Bool:
		return "boolean"
	case reflect.Int8:
		return s.withIdentity(field, "tinyint")
	case reflect.Int16:
		return s.withIdentity(field, "smallint")
	case reflect.Int, reflect.Int32:
		return s.withIdentity(field, "int")
	case reflect.Int64:
		return s.withIdentity(field, "bigint")
	case reflect.Uint8:
		return s.withIdentity(field, "tinyint")
	case reflect.Uint, reflect.Uint16, reflect.Uint32, reflect.Uintptr:
		return s.withIdentity(field, "int")
	case reflect.Uint64:
		return s.withIdentity(field, "bigint")
	case reflect.Float32:
		return "float"
	case reflect.Float64:
		return "double"
	case reflect.String:
		return s.stringSQLType(field, size)
	case reflect.Struct:
		if _, ok := dataValue.Interface().(time.Time); ok {
			return s.timeSQLType(field)
		}
	default:
		if gorm.IsByteArrayOrSlice(dataValue) {
			return "blob"
		}
	}
	panic(fmt.Sprintf("invalid sql type %s (%s) for xugu", dataValue.Type().Name(), dataValue.Kind().String()))
}

func (s *xugu) withIdentity(field *gorm.StructField, sqlType string) string {
	if !s.fieldCanAutoIncrement(field) {
		return sqlType
	}
	if seed := identitySeed(field); seed != "" {
		return sqlType + " identity(" + seed + ",1)"
	}
	return sqlType + " identity"
}

func (s *xugu) stringSQLType(field *gorm.StructField, size int) string {
	if _, hasSize := field.TagSettingsGet("SIZE"); !hasSize {
		size = 0
	}
	if size == 0 {
		if s.config.DefaultStringSize > 0 {
			size = int(s.config.DefaultStringSize)
		} else {
			_, hasIndex := field.TagSettingsGet("INDEX")
			_, hasUnique := field.TagSettingsGet("UNIQUE")
			if field.IsPrimaryKey || field.HasDefaultValue || hasIndex || hasUnique {
				size = defaultStringSize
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

func (s *xugu) timeSQLType(field *gorm.StructField) string {
	precision := ""
	if !s.config.DisableDatetimePrecision {
		p := s.config.DefaultDatetimePrecision
		if ptag, ok := field.TagSettingsGet("PRECISION"); ok {
			if n, err := strconv.Atoi(ptag); err == nil {
				p = n
			}
		}
		if p > 0 {
			precision = fmt.Sprintf("(%d)", p)
		}
	} else if ptag, ok := field.TagSettingsGet("PRECISION"); ok {
		precision = fmt.Sprintf("(%s)", ptag)
	}

	if _, notNull := field.TagSettingsGet("NOT NULL"); notNull || field.IsPrimaryKey {
		return "datetime" + precision
	}
	return "datetime" + precision + " NULL"
}

func autoRandomType(field *gorm.StructField) (bool, string) {
	if !field.IsPrimaryKey || !field.HasDefaultValue {
		return false, ""
	}
	if defaultVal, ok := field.TagSettingsGet("DEFAULT"); ok &&
		strings.EqualFold(strings.TrimSpace(defaultVal), AutoRandomTag) {
		field.TagSettingsDelete("DEFAULT")
		return true, "bigint identity"
	}
	return false, ""
}

func identitySeed(field *gorm.StructField) string {
	if seed, ok := field.TagSettingsGet("AUTO_INCREMENT"); ok && seed != "" &&
		!strings.EqualFold(seed, "AUTO_INCREMENT") {
		return strings.TrimSpace(seed)
	}
	tag := field.Struct.Tag
	if idx := strings.Index(string(tag), "AUTO_INCREMENT:"); idx >= 0 {
		rest := string(tag)[idx+len("AUTO_INCREMENT:"):]
		if semi := strings.Index(rest, ";"); semi >= 0 {
			rest = rest[:semi]
		}
		return strings.Trim(strings.TrimSpace(rest), `"`)
	}
	return ""
}

func (s *xugu) normalizeCustomType(sqlType string, field *gorm.StructField) string {
	switch sqlType {
	case "mediumint":
		sqlType = "int"
	case "tinyblob", "mediumblob", "longblob", "varbinary", "binary":
		sqlType = "blob"
	case "char", "string":
		sqlType = "varchar"
	case "bool", "boolen":
		sqlType = "boolean"
	case "uint":
		sqlType = "bigint"
	}
	if s.fieldCanAutoIncrement(field) && !strings.Contains(sqlType, " identity") {
		if seed := identitySeed(field); seed != "" {
			sqlType += " identity(" + seed + ",1)"
		} else {
			sqlType += " identity"
		}
	}
	return sqlType
}

func (s *xugu) normalizeAdditionalType(field *gorm.StructField, additionalType string) string {
	parts := strings.Fields(additionalType)
	out := make([]string, 0, len(parts))
	for i := 0; i < len(parts); i++ {
		token := parts[i]
		switch strings.ToUpper(token) {
		case "DEFAULT":
			if i+1 < len(parts) {
				defVal := parts[i+1]
				if dataValue, _, _, _ := gorm.ParseFieldStructForDialect(field, s); dataValue.Kind() == reflect.Bool {
					switch strings.ToLower(defVal) {
					case "0", "false":
						out = append(out, "DEFAULT", "False")
					case "1", "true":
						out = append(out, "DEFAULT", "True")
					default:
						out = append(out, "DEFAULT", defVal)
					}
				} else if !strings.EqualFold(defVal, "(-)") {
					out = append(out, "DEFAULT", defVal)
				}
				i++
			}
		case "COMMENT":
			if i+1 < len(parts) {
				out = append(out, "COMMENT", quoteSQLStringLiteral(parts[i+1]))
				i++
			}
		default:
			out = append(out, token)
		}
	}
	return strings.Join(out, " ")
}

// gorm v1 emits index and constraint names unquoted, and XuGu folds unquoted
// identifiers to upper case in the catalog. Compare index and constraint names
// case-insensitively so lookups by the original mixed-case name still match.
func (s xugu) HasIndex(tableName string, indexName string) bool {
	schema, table := currentSchemaAndTable(tableName)
	return s.metadataExists("index", `SELECT count(*) FROM all_indexes i JOIN all_tables t ON t.db_id = i.db_id AND t.table_id = i.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(i.index_name) = UPPER(?)`, schema, table, indexName)
}

func (s xugu) metadataExists(kind, query string, args ...interface{}) bool {
	var count int
	if s.db == nil {
		log.Printf("xugu metadata %s check failed: database is nil", kind)
		return false
	}
	if err := s.db.QueryRow(query, args...).Scan(&count); err != nil {
		log.Printf("xugu metadata %s check failed: %v", kind, err)
		return false
	}
	return count > 0
}

func (s xugu) RemoveIndex(tableName string, indexName string) error {
	table := s.Quote(tableName)
	index := s.Quote(indexName)
	if _, err := s.db.Exec(fmt.Sprintf("DROP INDEX %s.%s", table, index)); err == nil {
		return nil
	}
	if _, err := s.db.Exec(fmt.Sprintf("ALTER TABLE %s DROP INDEX %s", table, index)); err == nil {
		return nil
	}
	_, err := s.db.Exec(fmt.Sprintf("DROP INDEX %s", index))
	return err
}

func (s xugu) HasForeignKey(tableName string, foreignKeyName string) bool {
	schema, table := currentSchemaAndTable(tableName)
	return s.metadataExists("foreign key", `SELECT count(*) FROM all_constraints c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND UPPER(c.cons_name) = UPPER(?)`, schema, table, foreignKeyName)
}

func (s xugu) HasTable(tableName string) bool {
	schema, table := currentSchemaAndTable(tableName)
	return s.metadataExists("table", `SELECT count(*) FROM all_tables t JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ?`, schema, table)
}

func (s xugu) HasColumn(tableName string, columnName string) bool {
	schema, table := currentSchemaAndTable(tableName)
	return s.metadataExists("column", `SELECT count(*) FROM all_columns c JOIN all_tables t ON t.db_id = c.db_id AND t.table_id = c.table_id JOIN all_schemas sc ON sc.db_id = t.db_id AND sc.schema_id = t.schema_id WHERE sc.db_id = (SELECT d.db_id FROM all_databases d WHERE d.db_name = DATABASE() LIMIT 1) AND sc.schema_name = COALESCE(?, CURRENT_SCHEMA()) AND t.table_name = ? AND c.col_name = ?`, schema, table, columnName)
}

func (s xugu) ModifyColumn(tableName string, columnName string, typ string) error {
	_, err := s.db.Exec(fmt.Sprintf("ALTER TABLE %s ALTER COLUMN %s %s", s.Quote(tableName), s.Quote(columnName), typ))
	return err
}

func (s xugu) CurrentDatabase() (name string) {
	s.db.QueryRow("select current_database").Scan(&name)
	return
}

func (xugu) LimitAndOffsetSQL(limit, offset interface{}) (sql string) {
	if limit != nil {
		if parsedLimit, err := strconv.ParseInt(fmt.Sprint(limit), 0, 0); err == nil && parsedLimit >= 0 {
			sql += fmt.Sprintf(" LIMIT %d", parsedLimit)
			if offset != nil {
				if parsedOffset, err := strconv.ParseInt(fmt.Sprint(offset), 0, 0); err == nil && parsedOffset >= 0 {
					sql += fmt.Sprintf(" OFFSET %d", parsedOffset)
				}
			}
		}
	}
	return
}

func (xugu) SelectFromDummyTable() string {
	return "FROM DUAL"
}

func (xugu) LastInsertIDReturningSuffix(tableName, columnName string) string {
	return ""
}

func (xugu) DefaultValueStr() string {
	return "VALUES()"
}

func (xugu) NormalizeIndexAndColumn(indexName, columnName string) (string, string) {
	return indexName, columnName
}

// currentSchemaAndTable splits a qualified table name. Unqualified names yield
// a nil schema so metadata SQL of the form COALESCE(?, CURRENT_SCHEMA()) falls
// back to the session's current schema; an empty-string binding is not NULL
// and would make the schema_name predicate never match.
func currentSchemaAndTable(tableName string) (interface{}, string) {
	parts := strings.Split(tableName, ".")
	switch len(parts) {
	case 1:
		return nil, parts[0]
	case 2:
		return parts[0], parts[1]
	default:
		return parts[len(parts)-2], parts[len(parts)-1]
	}
}

func quoteSQLStringLiteral(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func parseServerVersion(raw string) (string, error) {
	match := serverVersionRegexp.FindStringSubmatch(strings.TrimSpace(raw))
	if len(match) < 2 {
		return "", fmt.Errorf("xugu server version %q is malformed", raw)
	}
	parts := strings.Split(match[1], ".")
	if len(parts) == 2 {
		parts = append(parts, "0")
	}
	for _, part := range parts {
		if _, err := strconv.ParseUint(part, 10, 32); err != nil {
			return "", fmt.Errorf("xugu server version %q is malformed: %w", raw, err)
		}
	}
	return strings.Join(parts, "."), nil
}

// checkVersion reports whether newVersion is newer than or equal to oldVersion.
func checkVersion(newVersion, oldVersion string) (bool, error) {
	newParts, err := numericVersionParts(newVersion)
	if err != nil {
		return false, err
	}
	oldParts, err := numericVersionParts(oldVersion)
	if err != nil {
		return false, err
	}
	for index := range newParts {
		if newParts[index] != oldParts[index] {
			return newParts[index] > oldParts[index], nil
		}
	}
	return true, nil
}

func numericVersionParts(version string) ([3]uint64, error) {
	var result [3]uint64
	parts := strings.Split(version, ".")
	if len(parts) < 2 || len(parts) > 3 {
		return result, fmt.Errorf("xugu version %q must contain two or three numeric segments", version)
	}
	for index, part := range parts {
		if part == "" {
			return result, fmt.Errorf("xugu version %q contains an empty segment", version)
		}
		value, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return result, fmt.Errorf("xugu version %q is malformed: %w", version, err)
		}
		result[index] = value
	}
	return result, nil
}

// SavePoint creates a named savepoint in the current transaction.
func SavePoint(db *gorm.DB, name string) error {
	if err := validateSavepointName(name); err != nil {
		return err
	}
	if db == nil {
		return fmt.Errorf("xugu savepoint database is nil")
	}
	return db.Exec("SAVEPOINT " + name).Error
}

// RollbackTo rolls back to a named savepoint.
func RollbackTo(db *gorm.DB, name string) error {
	if err := validateSavepointName(name); err != nil {
		return err
	}
	if db == nil {
		return fmt.Errorf("xugu savepoint database is nil")
	}
	return db.Exec("ROLLBACK TO SAVEPOINT " + name).Error
}

func validateSavepointName(name string) error {
	if !savepointNameRegexp.MatchString(name) {
		return fmt.Errorf("xugu savepoint name %q is invalid", name)
	}
	return nil
}

// WarnIfServerVersionBelowRecommended logs a warning when the server is older than minServerVersion.
func WarnIfServerVersionBelowRecommended(db *gorm.DB) {
	if db == nil {
		return
	}
	var raw string
	if err := db.DB().QueryRow("select version()").Scan(&raw); err != nil {
		return
	}
	version, err := parseServerVersion(raw)
	if err != nil {
		log.Printf("xugu server version check failed: %v", err)
		return
	}
	meetsMinimum, err := checkVersion(version, minServerVersion)
	if err != nil {
		log.Printf("xugu server version comparison failed: %v", err)
		return
	}
	if !meetsMinimum {
		log.Printf("xugu server %s is below recommended %s", version, minServerVersion)
	}
}
