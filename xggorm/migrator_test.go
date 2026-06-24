package xggorm

import (
	"database/sql"
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

func TestGetTypeAliases(t *testing.T) {
	m := Migrator{Dialector: newTestDialector()}

	assert.Equal(t, []string{"varchar"}, m.GetTypeAliases("char"))
	assert.Equal(t, []string{"boolean"}, m.GetTypeAliases("bool"))
	assert.Nil(t, m.GetTypeAliases("unknown_type"))
}

func TestGroupByIndexName(t *testing.T) {
	list := []*Index{
		{IndexName: "idx_a", ColumnName: "id"},
		{IndexName: "idx_a", ColumnName: "name"},
		{IndexName: "idx_b", ColumnName: "email"},
	}
	m, names := groupByIndexName(list)
	assert.Equal(t, []string{"idx_a", "idx_b"}, names)
	assert.Len(t, m["idx_a"], 2)
	assert.Len(t, m["idx_b"], 1)
}

func TestAlterColumnComment_QuoteSQLStringLiteral(t *testing.T) {
	assert.Equal(t, "'plain'", quoteSQLStringLiteral("plain"))
	assert.Equal(t, "'it''s ok'", quoteSQLStringLiteral("it's ok"))
	assert.Equal(t, "'a;b--'", quoteSQLStringLiteral("a;b--"))
}

func TestParseIndexKeys(t *testing.T) {
	assert.Equal(t, []string{"id"}, parseIndexKeys(`"id"`))
	assert.Equal(t, []string{"id", "name"}, parseIndexKeys(`"id","name"`))
	assert.Nil(t, parseIndexKeys(""))
}

func TestFullDataTypeOf_CommentAndNotNull(t *testing.T) {
	d := newTestDialector()
	db := &gorm.DB{Config: &gorm.Config{Dialector: d}}
	m := Migrator{
		Dialector: d,
		Migrator: migrator.Migrator{
			Config: migrator.Config{DB: db, Dialector: d},
		},
	}
	field := &schema.Field{
		DataType: schema.String,
		Size:     64,
		NotNull:  true,
		TagSettings: map[string]string{
			"COMMENT": "hello",
		},
	}
	expr := m.FullDataTypeOf(field)
	assert.Contains(t, expr.SQL, "NOT NULL")
	assert.Contains(t, expr.SQL, "COMMENT 'hello'")
}

func TestColumnTypeLength_NilSQLColumnType(t *testing.T) {
	ct := migrator.ColumnType{LengthValue: sql.NullInt64{Int64: 64, Valid: true}}
	length, ok := columnTypeLength(ct)
	assert.True(t, ok)
	assert.Equal(t, int64(64), length)

	empty := migrator.ColumnType{}
	length, ok = columnTypeLength(empty)
	assert.False(t, ok)
	assert.Equal(t, int64(0), length)
}

func TestCurrentSchema_ParseQualifiedName(t *testing.T) {
	d := newTestDialector()
	db := &gorm.DB{Config: &gorm.Config{Dialector: d}}
	m := Migrator{
		Dialector: d,
		Migrator: migrator.Migrator{
			Config: migrator.Config{DB: db, Dialector: d},
		},
	}

	stmt := &gorm.Statement{DB: db, Table: "my_table"}
	schemaName, table := m.CurrentSchema(stmt, "SYSTEM.my_table")
	assert.Equal(t, "SYSTEM", schemaName)
	assert.Equal(t, "my_table", table)
}
