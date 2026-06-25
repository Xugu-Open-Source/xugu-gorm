//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_Transaction_Commit(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &txTestLog{})

	tx := db.Begin()
	require.NoError(t, tx.Error)

	row := txTestLog{Message: "tx-commit", Level: 1}
	require.NoError(t, tx.Create(&row).Error)
	require.NoError(t, tx.Commit().Error)

	var count int
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "tx-commit").Count(&count).Error)
	assert.Equal(t, 1, count)
}

func TestIntegration_Transaction_Rollback(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &txTestLog{})

	tx := db.Begin()
	require.NoError(t, tx.Error)

	row := txTestLog{Message: "tx-rollback", Level: 2}
	require.NoError(t, tx.Create(&row).Error)
	require.NoError(t, tx.Rollback().Error)

	var count int
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "tx-rollback").Count(&count).Error)
	assert.Equal(t, 0, count)
}
