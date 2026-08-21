package xggorm

import (
	"reflect"
	"testing"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOpenRegistersDialect(t *testing.T) {
	dialect, ok := gorm.GetDialect("xugu")
	require.True(t, ok)
	assert.Equal(t, "xugu", dialect.GetName())
}

func TestBindVar(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "?", d.BindVar(1))
}

func TestQuote(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "`user_name`", d.Quote("user_name"))
	assert.Equal(t, "`SYSTEM`.`users`", d.Quote("SYSTEM.users"))
	assert.Equal(t, "`a``b`", d.Quote("a``b"))
}

func TestSelectFromDummyTable(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "FROM DUAL", d.SelectFromDummyTable())
}

func TestDefaultValueStr(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "VALUES()", d.DefaultValueStr())
}

func TestLimitAndOffsetSQL(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, " LIMIT 10 OFFSET 20", d.LimitAndOffsetSQL(10, 20))
	assert.Equal(t, " LIMIT 10", d.LimitAndOffsetSQL(10, -1))
	assert.Equal(t, "", d.LimitAndOffsetSQL(-1, 20))
	assert.Equal(t, "", d.LimitAndOffsetSQL("invalid", 20))
}

func TestCheckVersion(t *testing.T) {
	for _, tc := range []struct {
		current string
		minimum string
		want    bool
	}{
		{"12.10.13", "12.0.0", true},
		{"12.0.0", "12.0", true},
		{"11.9.9", "12.0.0", false},
	} {
		got, err := checkVersion(tc.current, tc.minimum)
		require.NoError(t, err)
		assert.Equal(t, tc.want, got)
	}
	for _, malformed := range []string{"", "12", "12.x.0", "12.0.0.1"} {
		_, err := checkVersion(malformed, "12.0.0")
		assert.Error(t, err, malformed)
	}
}

func TestParseServerVersion(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
	}{
		{"XuguDB 12.0.0", "12.0.0"},
		{"XuguDB 12.10.13 build xxx", "12.10.13"},
		{" 12.3 ", "12.3.0"},
	} {
		got, err := parseServerVersion(tc.raw)
		require.NoError(t, err)
		assert.Equal(t, tc.want, got)
	}
	for _, malformed := range []string{"", "XuguDB", "release 12", "12.x"} {
		_, err := parseServerVersion(malformed)
		assert.Error(t, err, malformed)
	}
}

func TestDataTypeOf_Bool(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(false), nil)
	assert.Equal(t, "boolean", d.DataTypeOf(field))
}

func TestDataTypeOf_IntKinds(t *testing.T) {
	d := newTestDialect()

	cases := []struct {
		typ      reflect.Type
		expected string
	}{
		{reflect.TypeOf(int8(0)), "tinyint"},
		{reflect.TypeOf(int16(0)), "smallint"},
		{reflect.TypeOf(int32(0)), "int"},
		{reflect.TypeOf(int(0)), "int"},
		{reflect.TypeOf(int64(0)), "bigint"},
	}
	for _, tc := range cases {
		field := testStructField(tc.typ, nil)
		assert.Equal(t, tc.expected, d.DataTypeOf(field), "type=%v", tc.typ)
	}
}

func TestDataTypeOf_IntIdentity(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(int32(0)), map[string]string{
		"AUTO_INCREMENT": "AUTO_INCREMENT",
	}, func(sf *gorm.StructField) {
		sf.IsPrimaryKey = true
	})
	assert.Equal(t, "int identity", d.DataTypeOf(field))
}

func TestDataTypeOf_StringVarchar(t *testing.T) {
	d := &xugu{config: Config{DefaultStringSize: 64}}
	field := testStructField(reflect.TypeOf(""), map[string]string{"SIZE": "32"})
	assert.Equal(t, "varchar(32)", d.DataTypeOf(field))
}

func TestDataTypeOf_StringClob(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(""), map[string]string{"SIZE": "70000"})
	assert.Equal(t, "clob", d.DataTypeOf(field))
}

func TestDataTypeOf_Float(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "float", d.DataTypeOf(testStructField(reflect.TypeOf(float32(0)), nil)))
	assert.Equal(t, "double", d.DataTypeOf(testStructField(reflect.TypeOf(float64(0)), nil)))
}

func TestDataTypeOf_Time(t *testing.T) {
	d := newTestDialect()
	notNull := testStructField(reflect.TypeOf(time.Time{}), map[string]string{"NOT NULL": ""})
	assert.Equal(t, "datetime(3)", d.DataTypeOf(notNull))

	nullable := testStructField(reflect.TypeOf(time.Time{}), nil)
	assert.Equal(t, "datetime(3) NULL", d.DataTypeOf(nullable))
}

func TestDataTypeOf_Bytes(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf([]byte(nil)), map[string]string{"SIZE": "256"})
	assert.Equal(t, "blob", d.DataTypeOf(field))
}

func TestAutoRandomType(t *testing.T) {
	field := testStructField(reflect.TypeOf(int64(0)), map[string]string{
		"DEFAULT": AutoRandomTag,
	}, func(sf *gorm.StructField) {
		sf.IsPrimaryKey = true
		sf.HasDefaultValue = true
	})
	ok, sqlType := autoRandomType(field)
	assert.True(t, ok)
	assert.Equal(t, "bigint identity", sqlType)
}

func TestDataTypeOf_CustomType(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(int(0)), map[string]string{"TYPE": "mediumint"})
	assert.Equal(t, "int", d.DataTypeOf(field))
}

func TestDataTypeOf_StringDefaultSizeWithIndex(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(""), map[string]string{"INDEX": "idx_name"})
	assert.Equal(t, "varchar(191)", d.DataTypeOf(field))
}

func TestDataTypeOf_TimeDisablePrecision(t *testing.T) {
	d := &xugu{config: Config{DisableDatetimePrecision: true, DefaultDatetimePrecision: 3}}
	field := testStructField(reflect.TypeOf(time.Time{}), map[string]string{"NOT NULL": ""})
	assert.Equal(t, "datetime", d.DataTypeOf(field))
}

func TestDataTypeOf_IntIdentitySeed(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(int32(0)), map[string]string{
		"AUTO_INCREMENT": "AUTO_INCREMENT",
	}, func(sf *gorm.StructField) {
		sf.IsPrimaryKey = true
		sf.Struct = reflect.StructField{
			Type: reflect.TypeOf(int32(0)),
			Tag:  `gorm:"primaryKey;AUTO_INCREMENT:100"`,
		}
	})
	assert.Equal(t, "int identity(100,1)", d.DataTypeOf(field))
}

func TestQuoteSQLStringLiteral(t *testing.T) {
	assert.Equal(t, "'plain'", quoteSQLStringLiteral("plain"))
	assert.Equal(t, "'it''s ok'", quoteSQLStringLiteral("it's ok"))
}

func TestIdentitySeed(t *testing.T) {
	field := testStructField(reflect.TypeOf(int(0)), map[string]string{"AUTO_INCREMENT": "100"})
	field.Struct = reflect.StructField{
		Type: reflect.TypeOf(int(0)),
		Tag:  `gorm:"primaryKey;AUTO_INCREMENT:200"`,
	}
	assert.Equal(t, "100", identitySeed(field))
}

func TestDataTypeOf_CommentQuoted(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(""), map[string]string{
		"SIZE":    "64",
		"COMMENT": "hello",
	})
	assert.Contains(t, d.DataTypeOf(field), "COMMENT 'hello'")
}

func TestSavepointNameValidation(t *testing.T) {
	for _, name := range []string{"sp1", "_sp", "sp_1"} {
		assert.NoError(t, validateSavepointName(name), name)
	}
	for _, name := range []string{"", "1sp", "sp-name", "sp; DROP TABLE users"} {
		assert.Error(t, validateSavepointName(name), name)
	}
}

func TestSavepointHelpersRejectInvalidNamesBeforeExecution(t *testing.T) {
	assert.Error(t, SavePoint(nil, "sp; DROP TABLE users"))
	assert.Error(t, RollbackTo(nil, "sp; DROP TABLE users"))
	assert.Error(t, SavePoint(nil, "sp1"))
	assert.Error(t, RollbackTo(nil, "sp1"))
}

func TestDataTypeOfUnsupportedValuePanics(t *testing.T) {
	d := newTestDialect()
	field := testStructField(reflect.TypeOf(struct{}{}), nil)
	assert.Panics(t, func() { d.DataTypeOf(field) })
	assert.Panics(t, func() { d.DataTypeOf(nil) })
}

func TestQuoteEdgeCases(t *testing.T) {
	d := newTestDialect()

	assert.Equal(t, "``", d.Quote(""))
	assert.Equal(t, "`SYSTEM`.`audit`.`events`", d.Quote("SYSTEM.audit.events"))
	assert.Equal(t, "`users`", d.Quote("`users`"))
	assert.Equal(t, "`a``b`", d.Quote("a`b"))
}

func TestDataTypeOf_UnsignedAndPointerKinds(t *testing.T) {
	d := newTestDialect()

	cases := []struct {
		typ      reflect.Type
		expected string
	}{
		{reflect.TypeOf(uint8(0)), "tinyint"},
		{reflect.TypeOf(uint16(0)), "int"},
		{reflect.TypeOf(uint32(0)), "int"},
		{reflect.TypeOf(uint(0)), "int"},
		{reflect.TypeOf(uintptr(0)), "int"},
		{reflect.TypeOf(uint64(0)), "bigint"},
		{reflect.TypeOf((*int64)(nil)), "bigint"},
	}
	for _, tc := range cases {
		assert.Equal(t, tc.expected, d.DataTypeOf(testStructField(tc.typ, nil)), "type=%v", tc.typ)
	}
}

func TestDataTypeOf_IdentityConfiguration(t *testing.T) {
	d := newTestDialect()

	primaryKeyWithoutAutoIncrement := testStructField(reflect.TypeOf(int64(0)), map[string]string{
		"AUTO_INCREMENT": "false",
	}, func(sf *gorm.StructField) {
		sf.IsPrimaryKey = true
	})
	assert.Equal(t, "bigint", d.DataTypeOf(primaryKeyWithoutAutoIncrement))

	nonPrimaryKeyAutoIncrement := testStructField(reflect.TypeOf(int32(0)), map[string]string{
		"AUTO_INCREMENT": "AUTO_INCREMENT",
	})
	assert.Equal(t, "int", d.DataTypeOf(nonPrimaryKeyAutoIncrement))
	_, retained := nonPrimaryKeyAutoIncrement.TagSettingsGet("AUTO_INCREMENT")
	assert.False(t, retained)
}

func TestDataTypeOf_CustomTypeMappings(t *testing.T) {
	d := newTestDialect()

	cases := []struct {
		name     string
		typ      reflect.Type
		custom   string
		expected string
	}{
		{"tinyblob", reflect.TypeOf([]byte(nil)), "tinyblob", "blob"},
		{"mediumblob", reflect.TypeOf([]byte(nil)), "mediumblob", "blob"},
		{"longblob", reflect.TypeOf([]byte(nil)), "longblob", "blob"},
		{"varbinary", reflect.TypeOf([]byte(nil)), "varbinary", "blob"},
		{"binary", reflect.TypeOf([]byte(nil)), "binary", "blob"},
		{"char", reflect.TypeOf(""), "char", "varchar"},
		{"string", reflect.TypeOf(""), "string", "varchar"},
		{"bool", reflect.TypeOf(false), "bool", "boolean"},
		{"boolen", reflect.TypeOf(false), "boolen", "boolean"},
		{"uint", reflect.TypeOf(uint(0)), "uint", "bigint"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			field := testStructField(tc.typ, map[string]string{"TYPE": tc.custom})
			assert.Equal(t, tc.expected, d.DataTypeOf(field))
		})
	}
}

func TestNormalizeAdditionalType_DefaultAndComment(t *testing.T) {
	d := newTestDialect()
	booleanField := testStructField(reflect.TypeOf(false), nil)
	stringField := testStructField(reflect.TypeOf(""), nil)

	assert.Equal(t, "DEFAULT False", d.normalizeAdditionalType(booleanField, "DEFAULT 0"))
	assert.Equal(t, "DEFAULT True", d.normalizeAdditionalType(booleanField, "DEFAULT true"))
	assert.Equal(t, "DEFAULT pending", d.normalizeAdditionalType(stringField, "DEFAULT pending"))
	assert.Empty(t, d.normalizeAdditionalType(stringField, "DEFAULT (-)"))
	assert.Equal(t, "NOT NULL COMMENT 'it''s'", d.normalizeAdditionalType(stringField, "NOT NULL COMMENT it's"))
}

func TestLimitAndOffsetSQL_NilAndZeroValues(t *testing.T) {
	d := newTestDialect()

	assert.Empty(t, d.LimitAndOffsetSQL(nil, nil))
	assert.Empty(t, d.LimitAndOffsetSQL(nil, 10))
	assert.Equal(t, " LIMIT 0", d.LimitAndOffsetSQL(0, nil))
	assert.Equal(t, " LIMIT 0 OFFSET 0", d.LimitAndOffsetSQL(0, 0))
}

func TestDialectGeneratedSQLFragments(t *testing.T) {
	d := newTestDialect()

	assert.Empty(t, d.LastInsertIDReturningSuffix("users", "id"))
	index, column := d.NormalizeIndexAndColumn("idx_users_name", "name")
	assert.Equal(t, "idx_users_name", index)
	assert.Equal(t, "name", column)
}
