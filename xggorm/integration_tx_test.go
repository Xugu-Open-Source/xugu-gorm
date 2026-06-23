//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_TransactionCommit(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	err := db.Transaction(func(tx *gorm.DB) error {
		return tx.Create(&integrationUser{
			Name:   "tx-user",
			Email:  "tx-" + uniqueSuffix() + "@example.com",
			Age:    1,
			Active: true,
			Score:  1,
		}).Error
	})
	require.NoError(t, err)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("name = ?", "tx-user").Count(&count).Error)
	assert.Equal(t, int64(1), count)
}

func TestIntegration_TransactionRollback(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&integrationUser{
			Name:   "rollback-user",
			Email:  "rollback-" + uniqueSuffix() + "@example.com",
			Age:    1,
			Active: true,
			Score:  1,
		}).Error; err != nil {
			return err
		}
		return assert.AnError
	})
	require.Error(t, err)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("name = ?", "rollback-user").Count(&count).Error)
	assert.Equal(t, int64(0), count)
}

func TestIntegration_SavePointRollback(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	d := db.Dialector.(*Dialector)
	email := "sp-" + uniqueSuffix() + "@example.com"

	tx := db.Begin()
	require.NoError(t, tx.Error)

	require.NoError(t, tx.Create(&integrationUser{
		Name: "sp-user", Email: email, Age: 1, Active: true, Score: 1,
	}).Error)
	require.NoError(t, d.SavePoint(tx, "sp1"))

	require.NoError(t, tx.Create(&integrationUser{
		Name:   "sp-user-2",
		Email:  "sp2-" + uniqueSuffix() + "@example.com",
		Age:    1,
		Active: true,
		Score:  1,
	}).Error)
	require.NoError(t, d.RollbackTo(tx, "sp1"))
	require.NoError(t, tx.Commit().Error)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("email = ?", email).Count(&count).Error)
	assert.Equal(t, int64(1), count)

	var count2 int64
	require.NoError(t, db.Model(&integrationUser{}).Where("name = ?", "sp-user-2").Count(&count2).Error)
	assert.Equal(t, int64(0), count2)
}
