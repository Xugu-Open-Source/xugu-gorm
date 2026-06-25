package xggorm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildMergeSQL_Basic(t *testing.T) {
	d := newTestDialect()
	sql, vars, err := buildMergeSQL(MergeConfig{
		Table:           "users",
		Columns:         []string{"id", "name"},
		Values:          [][]interface{}{{int64(1), "alice"}},
		ConflictColumns: []string{"id"},
		UpdateColumns:   []string{"name"},
	}, d.Quote)
	require.NoError(t, err)

	assert.True(t, strings.HasPrefix(sql, "MERGE INTO"))
	assert.Contains(t, sql, "`users`")
	assert.Contains(t, sql, "FROM DUAL")
	assert.Contains(t, sql, "WHEN MATCHED THEN UPDATE SET")
	assert.Contains(t, sql, "WHEN NOT MATCHED THEN INSERT")
	assert.Len(t, vars, 2)
}

func TestBuildMergeSQL_DoNothing(t *testing.T) {
	d := newTestDialect()
	sql, _, err := buildMergeSQL(MergeConfig{
		Table:           "users",
		Columns:         []string{"id"},
		Values:          [][]interface{}{{int64(1)}},
		ConflictColumns: []string{"id"},
		DoNothing:       true,
	}, d.Quote)
	require.NoError(t, err)
	assert.NotContains(t, sql, "WHEN MATCHED THEN UPDATE")
	assert.Contains(t, sql, "WHEN NOT MATCHED THEN INSERT")
}

func TestBuildMergeSQL_MultiRow(t *testing.T) {
	d := newTestDialect()
	sql, _, err := buildMergeSQL(MergeConfig{
		Table:           "users",
		Columns:         []string{"id"},
		Values:          [][]interface{}{{int64(1)}, {int64(2)}},
		ConflictColumns: []string{"id"},
	}, d.Quote)
	require.NoError(t, err)
	assert.Contains(t, sql, "UNION ALL")
}

func TestBuildMergeSQL_EmptyValues(t *testing.T) {
	_, _, err := buildMergeSQL(MergeConfig{}, newTestDialect().Quote)
	assert.Error(t, err)
}

func TestBuildMergeSQL_NoConflictColumns(t *testing.T) {
	_, _, err := buildMergeSQL(MergeConfig{
		Table:   "users",
		Columns: []string{"id"},
		Values:  [][]interface{}{{1}},
	}, newTestDialect().Quote)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conflict columns")
}

func TestBuildMergeSQL_BatchLimit(t *testing.T) {
	rows := make([][]interface{}, maxMergeBatchRows+1)
	for i := range rows {
		rows[i] = []interface{}{int64(i)}
	}
	_, _, err := buildMergeSQL(MergeConfig{
		Table:           "users",
		Columns:         []string{"id"},
		Values:          rows,
		ConflictColumns: []string{"id"},
	}, newTestDialect().Quote)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "batch size")
}

func TestCurrentDatabaseAndTable(t *testing.T) {
	d := newTestDialect()
	db, table := currentDatabaseAndTable(d, "SYSTEM.users")
	assert.Equal(t, "SYSTEM", db)
	assert.Equal(t, "users", table)
}
