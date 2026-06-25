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

func TestLastInsertIDOutputInterstitial(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "", d.LastInsertIDOutputInterstitial("users", "`id`", []string{"`name`"}))
	assert.Equal(t, "", d.LastInsertIDOutputInterstitial("users", "`id`", nil))
}

func TestLastInsertIDReturningSuffix(t *testing.T) {
	d := newTestDialect()
	assert.Equal(t, "", d.LastInsertIDReturningSuffix("users", "id"))
}

func TestLimitAndOffsetSQL(t *testing.T) {
	d := newTestDialect()
	sql, err := d.LimitAndOffsetSQL(10, 5)
	require.NoError(t, err)
	assert.Equal(t, " LIMIT 10 OFFSET 5", sql)

	sql, err = d.LimitAndOffsetSQL(3, nil)
	require.NoError(t, err)
	assert.Equal(t, " LIMIT 3", sql)

	_, err = d.LimitAndOffsetSQL("bad", nil)
	assert.Error(t, err)
}

func TestCheckVersion(t *testing.T) {
	assert.True(t, checkVersion("1.25.12", "1.20.0"))
	assert.True(t, checkVersion("1.20.0", "1.20.0"))
	assert.False(t, checkVersion("1.20.0", "1.25.12"))
	assert.True(t, checkVersion("2.0.0", "1.9.9"))
}

func TestParseServerVersion(t *testing.T) {
	assert.Equal(t, "12.0.0", parseServerVersion("XuguDB 12.0.0"))
	assert.Equal(t, "12.10.13", parseServerVersion("XuguDB 12.10.13 build xxx"))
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
