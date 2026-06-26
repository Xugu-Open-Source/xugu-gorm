//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/clause"
)

func TestIntegration_UpsertInsert(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	product := integrationProduct{ID: 1, SKU: "SKU-001-" + uniqueSuffix(), Stock: 10, Price: 9.99}
	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sku"}},
		DoUpdates: clause.AssignmentColumns([]string{"stock", "price"}),
	}).Create(&product).Error)

	var found integrationProduct
	require.NoError(t, db.Where("sku = ?", product.SKU).First(&found).Error)
	assert.Equal(t, 10, found.Stock)
	assert.InDelta(t, 9.99, found.Price, 0.01)
}

func TestIntegration_UpsertUpdate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	sku := "SKU-002-" + uniqueSuffix()
	require.NoError(t, db.Create(&integrationProduct{
		ID: 2, SKU: sku, Stock: 5, Price: 1.0,
	}).Error)

	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sku"}},
		DoUpdates: clause.AssignmentColumns([]string{"stock", "price"}),
	}).Create(&integrationProduct{
		ID: 2, SKU: sku, Stock: 20, Price: 2.5,
	}).Error)

	var found integrationProduct
	require.NoError(t, db.Where("sku = ?", sku).First(&found).Error)
	assert.Equal(t, 20, found.Stock)
	assert.InDelta(t, 2.5, found.Price, 0.01)
}

func TestIntegration_UpsertDoNothing(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	sku := "SKU-003-" + uniqueSuffix()
	require.NoError(t, db.Create(&integrationProduct{
		ID: 3, SKU: sku, Stock: 8, Price: 3.0,
	}).Error)

	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sku"}},
		DoNothing: true,
	}).Create(&integrationProduct{
		ID: 3, SKU: sku, Stock: 99, Price: 99.0,
	}).Error)

	var found integrationProduct
	require.NoError(t, db.Where("sku = ?", sku).First(&found).Error)
	assert.Equal(t, 8, found.Stock)
	assert.InDelta(t, 3.0, found.Price, 0.01)
}

func TestIntegration_UpsertBatch(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationProduct{})

	sfx := uniqueSuffix()
	products := []integrationProduct{
		{ID: 10, SKU: "SKU-B01-" + sfx, Stock: 1, Price: 1.0},
		{ID: 11, SKU: "SKU-B02-" + sfx, Stock: 2, Price: 2.0},
	}
	require.NoError(t, db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "sku"}},
		DoUpdates: clause.AssignmentColumns([]string{"stock", "price"}),
	}).Create(&products).Error)

	var count int64
	require.NoError(t, db.Model(&integrationProduct{}).Count(&count).Error)
	assert.Equal(t, int64(2), count)
}
