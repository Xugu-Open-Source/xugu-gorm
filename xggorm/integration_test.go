//go:build integration

package xggorm

import (
	"os"
	"testing"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		t.Skip("XUGU_TEST_DSN not set")
	}
	db, err := Open(dsn)
	require.NoError(t, err)
	WarnIfServerVersionBelowRecommended(db)
	return db
}

func TestIntegration_OpenAndDialectName(t *testing.T) {
	db := openTestDB(t)
	assert.Equal(t, "xugu", db.Dialect().GetName())
}

func TestIntegration_AutoMigrateAndCRUD(t *testing.T) {
	db := openTestDB(t)

	type logRow struct {
		ID      uint   `gorm:"primary_key;AUTO_INCREMENT"`
		Message string `gorm:"size:128"`
		Level   int
	}

	setupTable(t, db, &logRow{})

	row := logRow{Message: "integration-smoke", Level: 1}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found logRow
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, "integration-smoke", found.Message)
}
