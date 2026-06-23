//go:build integration && gorm125

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestIntegration_UpsertOnPrimaryKeyOnly(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	require.NoError(t, db.Create(&integrationProduct{ID: 100, SKU: "PK-100", Stock: 1, Price: 1}).Error)

	require.NoError(t, db.Clauses(clause.OnConflict{
		DoUpdates: clause.AssignmentColumns([]string{"stock", "price"}),
	}).Create(&integrationProduct{ID: 100, SKU: "PK-100", Stock: 9, Price: 9}).Error)

	var found integrationProduct
	require.NoError(t, db.First(&found, 100).Error)
	assert.Equal(t, 9, found.Stock)
	assert.InDelta(t, 9.0, found.Price, 0.01)
}

func TestIntegration_UpsertAssignmentValues(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	require.NoError(t, db.Create(&integrationProduct{ID: 101, SKU: "AV-101", Stock: 2, Price: 2}).Error)

	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "sku"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"stock": 50,
			"price": 5.5,
		}),
	}).Create(&integrationProduct{ID: 101, SKU: "AV-101", Stock: 0, Price: 0}).Error)

	var found integrationProduct
	require.NoError(t, db.Where("sku = ?", "AV-101").First(&found).Error)
	assert.Equal(t, 50, found.Stock)
	assert.InDelta(t, 5.5, found.Price, 0.01)
}

func TestIntegration_UpsertRowsAffected(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	tx := db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sku"}},
		DoUpdates: clause.AssignmentColumns([]string{"stock"}),
	}).Create(&integrationProduct{ID: 102, SKU: "RA-102", Stock: 3, Price: 1})
	require.NoError(t, tx.Error)
	assert.GreaterOrEqual(t, tx.RowsAffected, int64(1))
}

func TestIntegration_UpsertExcludedColumnReference(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	require.NoError(t, db.Create(&integrationProduct{ID: 103, SKU: "EX-103", Stock: 4, Price: 4}).Error)

	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "sku"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"stock": clause.Column{Table: "excluded", Name: "stock"},
			"price": clause.Column{Table: "excluded", Name: "price"},
		}),
	}).Create(&integrationProduct{ID: 103, SKU: "EX-103", Stock: 40, Price: 40}).Error)

	var found integrationProduct
	require.NoError(t, db.Where("sku = ?", "EX-103").First(&found).Error)
	assert.Equal(t, 40, found.Stock)
}
