package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetTypeAliases(t *testing.T) {
	m := Migrator{Dialector: newTestDialector()}

	assert.Equal(t, []string{"varchar"}, m.GetTypeAliases("char"))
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
