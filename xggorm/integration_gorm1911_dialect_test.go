//go:build integration && gorm1911

package xggorm

import (
	"testing"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_DialectRegistered(t *testing.T) {
	db := openTestDB(t)
	assert.Equal(t, "xugu", db.Dialect().GetName())
	assert.NotEqual(t, "common", db.Dialect().GetName())

	dialect, ok := gorm.GetDialect("xugu")
	require.True(t, ok, "xugu dialect must be registered via blank import")
	assert.Equal(t, "xugu", dialect.GetName())
}

func TestIntegration_OpenViaGormOpen(t *testing.T) {
	db := openTestDB(t)
	// xggorm.Open wraps gorm.Open("xugu", dsn); dialect must not fall back to common.
	assert.Equal(t, "xugu", db.Dialect().GetName())
}
