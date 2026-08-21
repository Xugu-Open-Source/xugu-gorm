//go:build integration

package xggorm

import (
	"testing"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_TypeRoundTrip(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &typeRoundTripModel{})

	occurred := time.Date(2026, time.July, 31, 12, 34, 56, 123000000, time.UTC)
	row := typeRoundTripModel{
		Enabled:  true,
		Count:    42,
		Score:    12.5,
		Payload:  []byte{0, 1, 2, 255},
		Occurred: occurred,
	}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found typeRoundTripModel
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.True(t, found.Enabled)
	assert.Equal(t, int64(42), found.Count)
	assert.InDelta(t, 12.5, found.Score, 0.001)
	assert.Equal(t, row.Payload, found.Payload)
	assert.WithinDuration(t, occurred, found.Occurred, time.Millisecond)
}

func TestIntegration_NullableTypeRoundTrip(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &nullableRoundTripModel{})

	name := "present"
	count := int64(7)
	occurred := time.Date(2026, time.July, 31, 12, 34, 56, 0, time.UTC)
	present := nullableRoundTripModel{OptionalName: &name, OptionalCount: &count, OptionalAt: &occurred}
	missing := nullableRoundTripModel{}
	require.NoError(t, db.Create(&present).Error)
	require.NoError(t, db.Create(&missing).Error)

	var foundPresent, foundMissing nullableRoundTripModel
	require.NoError(t, db.First(&foundPresent, present.ID).Error)
	require.NoError(t, db.First(&foundMissing, missing.ID).Error)
	require.NotNil(t, foundPresent.OptionalName)
	require.NotNil(t, foundPresent.OptionalCount)
	require.NotNil(t, foundPresent.OptionalAt)
	assert.Equal(t, name, *foundPresent.OptionalName)
	assert.Equal(t, count, *foundPresent.OptionalCount)
	assert.WithinDuration(t, occurred, *foundPresent.OptionalAt, time.Millisecond)
	assert.Nil(t, foundMissing.OptionalName)
	assert.Nil(t, foundMissing.OptionalCount)
	assert.Nil(t, foundMissing.OptionalAt)
}

func TestIntegration_QueryAssociationAndBatchUpdate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &QueryTestOrder{})
	setupTable(t, db, &QueryTestUser{})

	users := []QueryTestUser{
		{Name: "alpha", Active: true},
		{Name: "bravo", Active: true},
		{Name: "charlie", Active: false},
	}
	for index := range users {
		require.NoError(t, db.Create(&users[index]).Error)
		require.NotZero(t, users[index].ID)
	}

	orders := []QueryTestOrder{
		{UserID: users[0].ID, Amount: 10},
		{UserID: users[0].ID, Amount: 20},
		{UserID: users[1].ID, Amount: 30},
	}
	for index := range orders {
		require.NoError(t, db.Create(&orders[index]).Error)
	}

	var page []QueryTestUser
	require.NoError(t, db.Where("active = ?", true).Order("id ASC").Limit(1).Offset(1).Find(&page).Error)
	require.Len(t, page, 1)
	assert.Equal(t, "bravo", page[0].Name)

	var loaded QueryTestUser
	require.NoError(t, db.Preload("Orders").Where("name = ?", "alpha").First(&loaded).Error)
	require.Len(t, loaded.Orders, 2)

	var count int
	require.NoError(t, db.Model(&QueryTestOrder{}).Where("amount >= ?", 20).Count(&count).Error)
	assert.Equal(t, 2, count)

	updated := db.Model(&QueryTestUser{}).Where("active = ?", true).Update("active", false)
	require.NoError(t, updated.Error)
	assert.Equal(t, int64(2), updated.RowsAffected)

	deleted := db.Delete(&users[2])
	require.NoError(t, deleted.Error)
	var visible int
	require.NoError(t, db.Model(&QueryTestUser{}).Where("name = ?", "charlie").Count(&visible).Error)
	assert.Equal(t, 0, visible)
	var unscoped int
	require.NoError(t, db.Unscoped().Model(&QueryTestUser{}).Where("name = ?", "charlie").Count(&unscoped).Error)
	assert.Equal(t, 1, unscoped)
}

func TestIntegration_JoinAndAggregate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &QueryTestOrder{})
	setupTable(t, db, &QueryTestUser{})

	users := []QueryTestUser{{Name: "alpha"}, {Name: "bravo"}}
	for index := range users {
		require.NoError(t, db.Create(&users[index]).Error)
	}
	for _, order := range []QueryTestOrder{
		{UserID: users[0].ID, Amount: 10},
		{UserID: users[0].ID, Amount: 15},
		{UserID: users[1].ID, Amount: 20},
	} {
		require.NoError(t, db.Create(&order).Error)
	}

	type aggregate struct {
		Name  string
		Total float64
	}
	usersTable := QueryTestUser{}.TableName()
	ordersTable := QueryTestOrder{}.TableName()
	rows, err := db.Table(usersTable+" u").
		Select("u.name, SUM(o.amount) AS total").
		Joins("JOIN "+ordersTable+" o ON o.user_id = u.id").
		Where("o.amount >= ?", 10).
		Group("u.name").
		Order("u.name ASC").
		Rows()
	require.NoError(t, err)
	defer rows.Close()

	var totals []aggregate
	for rows.Next() {
		var total aggregate
		require.NoError(t, rows.Scan(&total.Name, &total.Total))
		totals = append(totals, total)
	}
	require.NoError(t, rows.Err())
	require.Equal(t, []aggregate{{Name: "alpha", Total: 25}, {Name: "bravo", Total: 20}}, totals)
}

func TestIntegration_BatchUpdateAndExpressionUpdate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &QueryTestOrder{})
	setupTable(t, db, &QueryTestUser{})

	user := QueryTestUser{Name: "batch-owner"}
	require.NoError(t, db.Create(&user).Error)
	for _, order := range []QueryTestOrder{
		{UserID: user.ID, Amount: 5},
		{UserID: user.ID, Amount: 10},
	} {
		require.NoError(t, db.Create(&order).Error)
	}

	updated := db.Model(&QueryTestOrder{}).
		Where("user_id = ?", user.ID).
		UpdateColumn("amount", gorm.Expr("amount + ?", 2))
	require.NoError(t, updated.Error)
	assert.Equal(t, int64(2), updated.RowsAffected)

	var total float64
	require.NoError(t, db.Model(&QueryTestOrder{}).Where("user_id = ?", user.ID).Select("SUM(amount)").Row().Scan(&total))
	assert.Equal(t, 19.0, total)
}

func TestIntegration_MergeCreate_MultiColumnConflict(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeMultiKeyProduct{})

	seed := mergeMultiKeyProduct{SKU: "SKU-001", Region: "east", Stock: 5}
	require.NoError(t, db.Create(&seed).Error)

	updated := mergeMultiKeyProduct{SKU: "SKU-001", Region: "east", Stock: 12}
	require.NoError(t, MergeCreate(db, &updated, MergeOptions{
		ConflictColumns: []string{"sku", "region"},
		UpdateColumns:   []string{"stock"},
	}))

	var found mergeMultiKeyProduct
	require.NoError(t, db.Where("sku = ? AND region = ?", "SKU-001", "east").First(&found).Error)
	assert.Equal(t, seed.ID, found.ID)
	assert.Equal(t, 12, found.Stock)
}
