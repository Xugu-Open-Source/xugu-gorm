//go:build integration && gorm1911

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_Gorm1911_SmokeCRUD(t *testing.T) {
	db := openTestDB(t)

	type logRow struct {
		ID      uint   `gorm:"primary_key;AUTO_INCREMENT"`
		Message string `gorm:"size:128"`
		Level   int
	}

	setupTable(t, db, &logRow{})

	row := logRow{Message: "gorm1911-smoke", Level: 1}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found logRow
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, "gorm1911-smoke", found.Message)

	require.NoError(t, db.Model(&found).Update("level", 2).Error)
	var updated logRow
	require.NoError(t, db.First(&updated, row.ID).Error)
	assert.Equal(t, 2, updated.Level)

	require.NoError(t, db.Delete(&updated).Error)
	var count int
	require.NoError(t, db.Model(&logRow{}).Count(&count).Error)
	assert.Equal(t, 0, count)
}
