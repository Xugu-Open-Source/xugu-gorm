//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_OpenAndPing(t *testing.T) {
	db := openTestDB(t)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Ping())

	assert.Equal(t, "xugu", db.Dialector.Name())
}

func TestIntegration_ExplainSQL(t *testing.T) {
	db := openTestDB(t)
	d := db.Dialector.(*Dialector)

	sql := d.Explain("SELECT * FROM users WHERE id = ?", 1)
	assert.Contains(t, sql, "SELECT")
	assert.Contains(t, sql, "1")
}

func TestIntegration_OpenWithConn(t *testing.T) {
	db := openTestDBWithConn(t)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Ping())
	assert.Equal(t, "xugu", db.Dialector.Name())
}
