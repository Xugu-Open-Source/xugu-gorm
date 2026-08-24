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

func TestBuildMergeSQL_RowLengthMismatch(t *testing.T) {
	_, _, err := buildMergeSQL(MergeConfig{
		Table:           "users",
		Columns:         []string{"id", "name"},
		Values:          [][]interface{}{{int64(1)}},
		ConflictColumns: []string{"id"},
	}, newTestDialect().Quote)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "has 1 values for 2 columns")
}

func TestBuildMergeSQL_RejectsInvalidConfiguration(t *testing.T) {
	base := MergeConfig{
		Table:           "users",
		Columns:         []string{"id", "name"},
		Values:          [][]interface{}{{1, "alice"}},
		ConflictColumns: []string{"id"},
		UpdateColumns:   []string{"name"},
	}
	cases := []struct {
		name   string
		mutate func(*MergeConfig)
		quote  func(string) string
	}{
		{"nil quote", func(*MergeConfig) {}, nil},
		{"empty table", func(cfg *MergeConfig) { cfg.Table = " " }, newTestDialect().Quote},
		{"empty source column", func(cfg *MergeConfig) { cfg.Columns[1] = "" }, newTestDialect().Quote},
		{"duplicate source column", func(cfg *MergeConfig) { cfg.Columns[1] = "ID" }, newTestDialect().Quote},
		{"missing conflict source", func(cfg *MergeConfig) { cfg.ConflictColumns = []string{"missing"} }, newTestDialect().Quote},
		{"duplicate conflict column", func(cfg *MergeConfig) { cfg.ConflictColumns = []string{"id", "ID"} }, newTestDialect().Quote},
		{"missing update source", func(cfg *MergeConfig) { cfg.UpdateColumns = []string{"missing"} }, newTestDialect().Quote},
		{"duplicate update column", func(cfg *MergeConfig) { cfg.UpdateColumns = []string{"name", "NAME"} }, newTestDialect().Quote},
		{"contradictory do nothing", func(cfg *MergeConfig) { cfg.DoNothing = true }, newTestDialect().Quote},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg := base
			cfg.Columns = append([]string(nil), base.Columns...)
			cfg.ConflictColumns = append([]string(nil), base.ConflictColumns...)
			cfg.UpdateColumns = append([]string(nil), base.UpdateColumns...)
			tc.mutate(&cfg)
			sql, vars, err := buildMergeSQL(cfg, tc.quote)
			assert.Error(t, err)
			assert.Empty(t, sql)
			assert.Nil(t, vars)
		})
	}
}

func TestMergeCreate_NilDatabase(t *testing.T) {
	err := MergeCreate(nil, struct{}{}, MergeOptions{ConflictColumns: []string{"id"}})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "database is nil")
}

func TestCurrentSchemaAndTable(t *testing.T) {
	for _, tc := range []struct {
		qualified string
		schema    interface{}
		table     string
	}{
		{"users", nil, "users"},
		{"APP.users", "APP", "users"},
		{"SYSTEM.APP.users", "APP", "users"},
	} {
		schema, table := currentSchemaAndTable(tc.qualified)
		assert.Equal(t, tc.schema, schema)
		assert.Equal(t, tc.table, table)
	}
}
