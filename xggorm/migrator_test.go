package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
	"gorm.io/gorm/migrator"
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
