//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_MergeCreate_Insert(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	product := mergeTestProduct{SKU: "SKU-INSERT-001", Stock: 10, Price: 9.99}
	require.NoError(t, MergeCreate(db, &product, MergeOptions{
		ConflictColumns: []string{"sku"},
		UpdateColumns:   []string{"stock", "price"},
	}))

	var found mergeTestProduct
	require.NoError(t, db.Where("sku = ?", "SKU-INSERT-001").First(&found).Error)
	assert.NotZero(t, found.ID)
	assert.Equal(t, 10, found.Stock)
	assert.InDelta(t, 9.99, found.Price, 0.001)
}

func TestIntegration_MergeCreate_Update(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	seed := mergeTestProduct{SKU: "SKU-UPDATE-001", Stock: 5, Price: 1.0}
	require.NoError(t, db.Create(&seed).Error)
	require.NotZero(t, seed.ID)

	updated := mergeTestProduct{SKU: "SKU-UPDATE-001", Stock: 20, Price: 2.5}
	require.NoError(t, MergeCreate(db, &updated, MergeOptions{
		ConflictColumns: []string{"sku"},
		UpdateColumns:   []string{"stock", "price"},
	}))

	var found mergeTestProduct
	require.NoError(t, db.Where("sku = ?", "SKU-UPDATE-001").First(&found).Error)
	assert.Equal(t, seed.ID, found.ID)
	assert.Equal(t, 20, found.Stock)
	assert.InDelta(t, 2.5, found.Price, 0.001)
}

func TestIntegration_MergeCreate_DoNothing(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	seed := mergeTestProduct{SKU: "SKU-DONOTHING-001", Stock: 8, Price: 3.0}
	require.NoError(t, db.Create(&seed).Error)

	noop := mergeTestProduct{SKU: "SKU-DONOTHING-001", Stock: 99, Price: 99.9}
	require.NoError(t, MergeCreate(db, &noop, MergeOptions{
		ConflictColumns: []string{"sku"},
		DoNothing:       true,
	}))

	var found mergeTestProduct
	require.NoError(t, db.Where("sku = ?", "SKU-DONOTHING-001").First(&found).Error)
	assert.Equal(t, seed.ID, found.ID)
	assert.Equal(t, 8, found.Stock)
	assert.InDelta(t, 3.0, found.Price, 0.001)
}

func TestIntegration_MergeCreate_DefaultConflictOnPrimaryKey(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	seed := mergeTestProduct{SKU: "SKU-PK-001", Stock: 1, Price: 1.0}
	require.NoError(t, db.Create(&seed).Error)

	updated := mergeTestProduct{ID: seed.ID, SKU: "SKU-PK-001", Stock: 7, Price: 7.7}
	require.NoError(t, MergeCreate(db, &updated, MergeOptions{
		UpdateColumns: []string{"stock", "price"},
	}))

	var found mergeTestProduct
	require.NoError(t, db.First(&found, seed.ID).Error)
	assert.Equal(t, 7, found.Stock)
	assert.InDelta(t, 7.7, found.Price, 0.001)
}

func TestIntegration_MergeCreate_InTransaction(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	tx := db.Begin()
	require.NoError(t, tx.Error)

	product := mergeTestProduct{SKU: "SKU-TX-001", Stock: 3, Price: 4.5}
	require.NoError(t, MergeCreate(tx, &product, MergeOptions{
		ConflictColumns: []string{"sku"},
		UpdateColumns:   []string{"stock", "price"},
	}))
	require.NoError(t, tx.Commit().Error)

	var found mergeTestProduct
	require.NoError(t, db.Where("sku = ?", "SKU-TX-001").First(&found).Error)
	assert.Equal(t, 3, found.Stock)
}

func TestIntegration_MergeCreate_InvalidConflictColumn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	product := mergeTestProduct{SKU: "SKU-INVALID-CONFLICT", Stock: 1, Price: 1.0}
	err := MergeCreate(db.LogMode(false), &product, MergeOptions{
		ConflictColumns: []string{"missing_column"},
		UpdateColumns:   []string{"stock"},
	})
	assert.Error(t, err)

	var count int
	require.NoError(t, db.Model(&mergeTestProduct{}).Where("sku = ?", product.SKU).Count(&count).Error)
	assert.Equal(t, 0, count)
}
