package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm/schema"
	"reflect"
)

func TestDataTypeOf_Bool(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Bool}
	assert.Equal(t, "boolean", d.DataTypeOf(f))
}

func TestDataTypeOf_IntSizes(t *testing.T) {
	d := newTestDialector()

	cases := []struct {
		size     int
		expected string
	}{
		{8, "tinyint"},
		{16, "smallint"},
		{24, "int"},
		{32, "int"},
		{64, "bigint"},
	}
	for _, tc := range cases {
		f := &schema.Field{DataType: schema.Int, Size: tc.size}
		assert.Equal(t, tc.expected, d.DataTypeOf(f), "size=%d", tc.size)
	}
}

func TestDataTypeOf_IntAutoIncrement(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{
		DataType:      schema.Int,
		Size:          32,
		AutoIncrement: true,
	}
	assert.Equal(t, "int identity", d.DataTypeOf(f))
}

func TestDataTypeOf_StringVarchar(t *testing.T) {
	d := Dialector{Config: &Config{DefaultStringSize: 64}}
	f := &schema.Field{DataType: schema.String, Size: 32}
	assert.Equal(t, "varchar(32)", d.DataTypeOf(f))
}

func TestDataTypeOf_StringClob(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.String, Size: 70000}
	assert.Equal(t, "clob", d.DataTypeOf(f))
}

func TestDataTypeOf_Float(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Float, Size: 32}
	assert.Equal(t, "float", d.DataTypeOf(f))

	f64 := &schema.Field{DataType: schema.Float, Size: 64}
	assert.Equal(t, "double", d.DataTypeOf(f64))
}

func TestDataTypeOf_FloatNumeric(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Float, Precision: 10, Scale: 2}
	assert.Equal(t, "numeric(10, 2)", d.DataTypeOf(f))
}

func TestDataTypeOf_Time(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Time, NotNull: true}
	assert.Equal(t, "datetime(3)", d.DataTypeOf(f))

	nullable := &schema.Field{DataType: schema.Time}
	assert.Equal(t, "datetime(3) NULL", d.DataTypeOf(nullable))
}

func TestDataTypeOf_Bytes(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Bytes, Size: 256}
	assert.Equal(t, "blob", d.DataTypeOf(f))
}

func TestAutoRandomType(t *testing.T) {
	f := &schema.Field{
		DataType:         schema.Int,
		PrimaryKey:       true,
		HasDefaultValue:  true,
		DefaultValue:     AutoRandomTag,
	}
	ok, sqlType := autoRandomType(f)
	assert.True(t, ok)
	assert.Equal(t, "bigint identity", sqlType)
	assert.Empty(t, f.DefaultValue)
}

func TestDataTypeOf_AutoRandom(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{
		DataType:        schema.Int,
		PrimaryKey:      true,
		HasDefaultValue: true,
		DefaultValue:    AutoRandomTag,
	}
	assert.Equal(t, "bigint identity", d.DataTypeOf(f))
}

func TestDataTypeOf_Uint(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{DataType: schema.Uint, Size: 32}
	assert.Equal(t, "int", d.DataTypeOf(f))

	f64 := &schema.Field{DataType: schema.Uint, Size: 64}
	assert.Equal(t, "bigint", d.DataTypeOf(f64))
}

func TestDataTypeOf_StringDefaultSizeWithIndex(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{
		DataType:    schema.String,
		Size:        0,
		TagSettings: map[string]string{"INDEX": "idx_name"},
	}
	assert.Equal(t, "varchar(191)", d.DataTypeOf(f))
}

func TestDataTypeOf_Time_DisablePrecision(t *testing.T) {
	d := Dialector{Config: &Config{DisableDatetimePrecision: true, DefaultDatetimePrecision: intPtr(3)}}
	f := &schema.Field{DataType: schema.Time, NotNull: true}
	assert.Equal(t, "datetime", d.DataTypeOf(f))
}

func TestDataTypeOf_IntIdentitySeed(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{
		DataType:      schema.Int,
		Size:          32,
		AutoIncrement: true,
		StructField: reflect.StructField{
			Tag: `gorm:"primaryKey;AUTO_INCREMENT:100"`,
		},
	}
	assert.Equal(t, "int identity(100,1)", d.DataTypeOf(f))
}

func TestDataTypeOf_IntIdentityPlain(t *testing.T) {
	d := newTestDialector()
	f := &schema.Field{
		DataType:      schema.Int,
		Size:          32,
		AutoIncrement: true,
		StructField: reflect.StructField{
			Tag: `gorm:"primaryKey;autoIncrement"`,
		},
	}
	assert.Equal(t, "int identity", d.DataTypeOf(f))
}

func TestIdentitySeed(t *testing.T) {
	f := &schema.Field{
		TagSettings: map[string]string{"AUTO_INCREMENT": "100"},
		StructField: reflect.StructField{Tag: `gorm:"primaryKey;AUTO_INCREMENT:200"`},
	}
	assert.Equal(t, "100", identitySeed(f))

	f2 := &schema.Field{
		StructField: reflect.StructField{Tag: `gorm:"primaryKey;AUTO_INCREMENT:100"`},
	}
	assert.Equal(t, "100", identitySeed(f2))

	assert.Empty(t, identitySeed(&schema.Field{}))
}

func TestGetSchemaCustomType(t *testing.T) {
	d := newTestDialector()

	cases := []struct {
		dataType string
		expected string
	}{
		{"mediumint", "int"},
		{"varbinary", "blob"},
		{"binary", "blob"},
		{"mediumblob", "blob"},
		{"longblob", "blob"},
	}
	for _, tc := range cases {
		f := &schema.Field{DataType: schema.DataType(tc.dataType)}
		assert.Equal(t, tc.expected, d.DataTypeOf(f), "dataType=%s", tc.dataType)
	}

	customAI := &schema.Field{
		DataType:      schema.DataType("myserial"),
		AutoIncrement: true,
	}
	assert.Equal(t, "myserial identity", d.DataTypeOf(customAI))
}

func intPtr(n int) *int { return &n }
