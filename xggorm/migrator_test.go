package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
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

func TestAlterColumnComment_QuoteSQLStringLiteral(t *testing.T) {
	assert.Equal(t, "'plain'", quoteSQLStringLiteral("plain"))
	assert.Equal(t, "'it''s ok'", quoteSQLStringLiteral("it's ok"))
	assert.Equal(t, "'a;b--'", quoteSQLStringLiteral("a;b--"))
}

func TestFieldComment_PrefersTagSettings(t *testing.T) {
	f := &schema.Field{
		Comment: "ignored",
		TagSettings: map[string]string{
			"COMMENT": "from tag",
		},
	}
	assert.Equal(t, "from tag", fieldComment(f))
}

func TestColumnDefinitionForCreate_InlinePKAndComment(t *testing.T) {
	d := newTestDialector()
	db := &gorm.DB{Config: &gorm.Config{Dialector: d}}
	m := Migrator{
		Dialector: d,
		Migrator: migrator.Migrator{
			Config: migrator.Config{DB: db, Dialector: d},
		},
	}
	field := &schema.Field{
		DataType:      schema.Int,
		Size:          32,
		PrimaryKey:    true,
		AutoIncrement: true,
		TagSettings:   map[string]string{"COMMENT": "主键"},
	}
	expr := m.columnDefinitionForCreate(field, true)
	assert.Contains(t, expr.SQL, "identity")
	assert.Contains(t, expr.SQL, "PRIMARY KEY")
	assert.Contains(t, expr.SQL, "COMMENT '主键'")
}

func TestBuildXuguConstraint_ForeignKey(t *testing.T) {
	constraint := &schema.Constraint{
		Name:            "fk_user",
		ForeignKeys:     []*schema.Field{{DBName: "user_id"}},
		ReferenceSchema: &schema.Schema{Table: "users"},
		References:      []*schema.Field{{DBName: "id"}},
		OnDelete:        "CASCADE",
	}
	sql, vars := buildXuguConstraint(constraint)
	assert.Contains(t, sql, "FOREIGN KEY")
	assert.Contains(t, sql, "REFERENCES")
	assert.Contains(t, sql, "ON DELETE CASCADE")
	require.Len(t, vars, 4)
}

func TestXuguColumnType_NullableFromMeta(t *testing.T) {
	ct := xuguColumnType{
		name:    "name",
		hasMeta: true,
		meta:    columnMeta{notNull: true, hasNotNull: true},
	}
	nullable, ok := ct.Nullable()
	assert.True(t, ok)
	assert.False(t, nullable)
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
	assert.NotContains(t, expr.SQL, "COMMENT")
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

func TestGuessConstraintAndTable_NilSchema(t *testing.T) {
	stmt := &gorm.Statement{Table: "t1"}
	c, chk, table := guessConstraintAndTable(stmt, "any")
	assert.Nil(t, c)
	assert.Nil(t, chk)
	assert.Equal(t, "t1", table)
}

func TestIdentitySeed_Invalid(t *testing.T) {
	f := &schema.Field{
		TagSettings: map[string]string{"AUTO_INCREMENT": "1;drop"},
	}
	assert.Empty(t, identitySeed(f))
}

func TestValidateSavePointName(t *testing.T) {
	assert.NoError(t, validateSavePointName("sp1"))
	assert.NoError(t, validateSavePointName("sp0x1a2b3c"))
	assert.Error(t, validateSavePointName(""))
	assert.Error(t, validateSavePointName("sp;drop"))
}

func TestColumnMetaCacheKey(t *testing.T) {
	db := &gorm.DB{}
	k1 := columnMetaCacheKey(db, "users")
	k2 := columnMetaCacheKey(db, "orders")
	assert.NotEqual(t, k1, k2)
	assert.Contains(t, k1, "users")
}

func TestCurrentTable(t *testing.T) {
	stmt := &gorm.Statement{Table: "xggorm_it_logs"}
	assert.Equal(t, "xggorm_it_logs", currentTable(stmt).Name)
}
