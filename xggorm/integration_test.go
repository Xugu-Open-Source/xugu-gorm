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
	db, err := Open(os.Getenv("XUGU_TEST_DSN"))
	require.NoError(t, err)
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close Xugu integration database: %v", err)
		}
	})
	WarnIfServerVersionBelowRecommended(db)
	return db
}

func TestIntegration_OpenAndDialectName(t *testing.T) {
	db := openTestDB(t)
	assert.Equal(t, "xugu", db.Dialect().GetName())
}

func TestIntegration_AutoMigrateAndCRUD(t *testing.T) {
	db := openTestDB(t)

	setupTable(t, db, &crudTestLog{})

	row := crudTestLog{Message: "gorm1910-smoke", Level: 1}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found crudTestLog
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, "gorm1910-smoke", found.Message)
}

func TestIntegration_GeneratedKeysAndZeroValues(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &crudTestLog{})

	zero := crudTestLog{}
	normal := crudTestLog{Message: "non-zero", Level: 1}
	require.NoError(t, db.Create(&zero).Error)
	require.NoError(t, db.Create(&normal).Error)
	require.NotZero(t, zero.ID)
	require.NotZero(t, normal.ID)
	assert.NotEqual(t, zero.ID, normal.ID)

	var found crudTestLog
	require.NoError(t, db.First(&found, zero.ID).Error)
	assert.Equal(t, "", found.Message)
	assert.Equal(t, 0, found.Level)
}
