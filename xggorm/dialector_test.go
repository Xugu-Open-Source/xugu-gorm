package xggorm

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

func TestOpenAndName(t *testing.T) {
	d := Open("IP=127.0.0.1;DB=SYSTEM;Port=5138")
	assert.Equal(t, "xugu", d.Name())

	cfg := d.(*Dialector).Config
	require.NotNil(t, cfg)
	assert.Equal(t, "IP=127.0.0.1;DB=SYSTEM;Port=5138", cfg.DSN)
}

func TestBindVarTo(t *testing.T) {
	d := newTestDialector()
	stmt := newTestStatement(t, "users")
	var buf bytes.Buffer
	d.BindVarTo(&buf, stmt, 1)
	assert.Equal(t, "?", buf.String())
}

func TestQuoteTo(t *testing.T) {
	d := newTestDialector()
	var buf bytes.Buffer
	d.QuoteTo(&buf, "user_name")
	assert.Equal(t, "`user_name`", buf.String())
}

func TestApplySetsNowFunc(t *testing.T) {
	d := newTestDialector()
	cfg := &gorm.Config{}
	require.NoError(t, d.Apply(cfg))
	require.NotNil(t, cfg.NowFunc)

	now := cfg.NowFunc()
	assert.False(t, now.IsZero())
	assert.Equal(t, 0, now.Nanosecond()%int(time.Millisecond))
}

func TestClauseOnConflictBuilderNoOp(t *testing.T) {
	d := newTestDialector()
	builders := d.ClauseBuilders()
	require.Contains(t, builders, ClauseOnConflict)

	var buf testClauseBuilder
	builders[ClauseOnConflict](clause.Clause{
		Expression: clause.OnConflict{Columns: []clause.Column{{Name: "id"}}},
	}, &buf)
	assert.Empty(t, buf.String())
}

func TestClauseValuesEmptyColumns(t *testing.T) {
	d := newTestDialector()
	builders := d.ClauseBuilders()

	var buf testClauseBuilder
	builders[ClauseValues](clause.Clause{
		Expression: clause.Values{Columns: []clause.Column{}},
	}, &buf)
	assert.Equal(t, "VALUES()", buf.String())
}

func TestCheckVersion(t *testing.T) {
	assert.True(t, checkVersion("1.25.12", "1.20.0"))
	assert.True(t, checkVersion("1.20.0", "1.20.0"))
	assert.False(t, checkVersion("1.20.0", "1.25.12"))
}

func TestExplain(t *testing.T) {
	d := newTestDialector()
	sql := d.Explain("SELECT * FROM users WHERE id = ?", 1)
	assert.True(t, strings.Contains(sql, "SELECT"))
}

func TestDefaultValueOf(t *testing.T) {
	d := newTestDialector()
	expr := d.DefaultValueOf(&schema.Field{})
	cl, ok := expr.(clause.Expr)
	require.True(t, ok)
	assert.Equal(t, "DEFAULT", cl.SQL)
}

func TestQuoteTo_BacktickAndDot(t *testing.T) {
	d := newTestDialector()

	var col bytes.Buffer
	d.QuoteTo(&col, "user_name")
	assert.Equal(t, "`user_name`", col.String())

	var dotted bytes.Buffer
	d.QuoteTo(&dotted, "SYSTEM.users")
	assert.Equal(t, "`SYSTEM`.`users`", dotted.String())

	var escaped bytes.Buffer
	d.QuoteTo(&escaped, "a``b")
	assert.Equal(t, "`a``b`", escaped.String())
}

func TestCheckVersion_EdgeCases(t *testing.T) {
	assert.True(t, checkVersion("1.25.12", "1.25.0"))
	assert.True(t, checkVersion("2.0.0", "1.9.9"))
	assert.False(t, checkVersion("1.25.0", "1.25.12"))
	assert.False(t, checkVersion("1.20.0-beta", "1.20.0"))
	assert.True(t, checkVersion("1.20.1", "1.20.0"))
}
