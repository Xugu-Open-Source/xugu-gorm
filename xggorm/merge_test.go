package xggorm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

func TestBuildMergeIntoSQL_Basic(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	stmt.Schema = &schema.Schema{
		PrioritizedPrimaryField: &schema.Field{DBName: "id"},
	}

	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}, {Name: "name"}},
		Values:  [][]interface{}{{int64(1), "alice"}},
	}
	onConflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name"}),
	}

	require.NoError(t, d.buildMergeIntoSQL(stmt, values, onConflict))

	sql := stmt.SQL.String()
	assert.True(t, strings.HasPrefix(sql, "MERGE INTO"))
	assert.Contains(t, sql, "`users`")
	assert.Contains(t, sql, "FROM DUAL")
	assert.Contains(t, sql, "WHEN MATCHED THEN UPDATE SET")
	assert.Contains(t, sql, "WHEN NOT MATCHED THEN INSERT")
	assert.NotEmpty(t, stmt.Vars)
}

func TestBuildMergeIntoSQL_DoNothing(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")

	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}},
		Values:  [][]interface{}{{int64(1)}},
	}
	onConflict := clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoNothing: true,
	}

	require.NoError(t, d.buildMergeIntoSQL(stmt, values, onConflict))

	sql := stmt.SQL.String()
	assert.NotContains(t, sql, "WHEN MATCHED THEN UPDATE")
	assert.Contains(t, sql, "WHEN NOT MATCHED THEN INSERT")
}

func TestBuildMergeIntoSQL_MultiRow(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")

	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}},
		Values: [][]interface{}{
			{int64(1)},
			{int64(2)},
		},
	}
	onConflict := clause.OnConflict{
		Columns: []clause.Column{{Name: "id"}},
	}

	require.NoError(t, d.buildMergeIntoSQL(stmt, values, onConflict))
	assert.Contains(t, stmt.SQL.String(), "UNION ALL")
}

func TestBuildMergeIntoSQL_EmptyValues(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	err := d.buildMergeIntoSQL(stmt, clause.Values{}, clause.OnConflict{})
	assert.ErrorIs(t, err, gorm.ErrInvalidData)
}

func TestBuildMergeIntoSQL_NoConflictColumns(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}},
		Values:  [][]interface{}{{1}},
	}
	err := d.buildMergeIntoSQL(stmt, values, clause.OnConflict{})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "conflict columns")
}

func TestBuildMergeIntoSQL_BatchLimit(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	rows := make([][]interface{}, maxMergeBatchRows+1)
	for i := range rows {
		rows[i] = []interface{}{int64(i)}
	}
	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}},
		Values:  rows,
	}
	err := d.buildMergeIntoSQL(stmt, values, clause.OnConflict{Columns: []clause.Column{{Name: "id"}}})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "batch size")
}

func TestParseServerVersion(t *testing.T) {
	assert.Equal(t, "12.0.0", parseServerVersion("XuguDB 12.0.0"))
	assert.Equal(t, "12.10.13", parseServerVersion("XuguDB 12.10.13 build xxx"))
}

func TestBuildMergeIntoSQL_PrimaryKeyConflict(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	stmt.Schema = &schema.Schema{
		PrimaryFields: []*schema.Field{{DBName: "id"}},
	}

	values := clause.Values{
		Columns: []clause.Column{{Name: "id"}, {Name: "name"}},
		Values:  [][]interface{}{{int64(1), "pk-conflict"}},
	}

	require.NoError(t, d.buildMergeIntoSQL(stmt, values, clause.OnConflict{}))

	sql := stmt.SQL.String()
	assert.Contains(t, sql, "`T`.`id` = `S`.`id`")
}
