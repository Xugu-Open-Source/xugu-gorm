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

func TestIntegration_SavePoint_RollbackTo(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &txTestLog{})

	tx := db.Begin()
	require.NoError(t, tx.Error)

	kept := txTestLog{Message: "savepoint-kept", Level: 1}
	require.NoError(t, tx.Create(&kept).Error)
	require.NoError(t, SavePoint(tx, "sp1"))

	discarded := txTestLog{Message: "savepoint-discarded", Level: 2}
	require.NoError(t, tx.Create(&discarded).Error)
	require.NoError(t, RollbackTo(tx, "sp1"))

	require.NoError(t, tx.Commit().Error)

	var keptCount, discardedCount int
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "savepoint-kept").Count(&keptCount).Error)
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "savepoint-discarded").Count(&discardedCount).Error)
	assert.Equal(t, 1, keptCount)
	assert.Equal(t, 0, discardedCount)
}

func TestIntegration_SavePoint_RollbackToThenContinue(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &txTestLog{})

	tx := db.Begin()
	require.NoError(t, tx.Error)

	require.NoError(t, SavePoint(tx, "sp1"))
	require.NoError(t, tx.Create(&txTestLog{Message: "wip", Level: 1}).Error)
	require.NoError(t, RollbackTo(tx, "sp1"))

	after := txTestLog{Message: "after-rollback", Level: 2}
	require.NoError(t, tx.Create(&after).Error)
	require.NoError(t, tx.Commit().Error)

	var wipCount, afterCount int
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "wip").Count(&wipCount).Error)
	require.NoError(t, db.Model(&txTestLog{}).Where("message = ?", "after-rollback").Count(&afterCount).Error)
	assert.Equal(t, 0, wipCount)
	assert.Equal(t, 1, afterCount)
}
