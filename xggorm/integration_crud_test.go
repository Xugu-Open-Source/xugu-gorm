//go:build integration

package xggorm

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_CreateAndFirst(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{
		Name:   "alice",
		Email:  "alice@example.com",
		Age:    25,
		Active: true,
		Score:  98.5,
		Remark: "hello",
	}
	require.NoError(t, db.Create(&user).Error)
	require.NotZero(t, user.ID)

	var found integrationUser
	require.NoError(t, db.First(&found, user.ID).Error)
	assert.Equal(t, "alice", found.Name)
	assert.Equal(t, "alice@example.com", found.Email)
	assert.Equal(t, 25, found.Age)
	assert.True(t, found.Active)
	assert.InDelta(t, 98.5, found.Score, 0.01)
	assert.Equal(t, "hello", found.Remark)
}

func TestIntegration_FindWhereAndCount(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	users := []integrationUser{
		{Name: "bob", Email: "bob@example.com", Age: 30, Active: true, Score: 1},
		{Name: "carol", Email: "carol@example.com", Age: 30, Active: true, Score: 2},
		{Name: "dave", Email: "dave@example.com", Age: 40, Active: false, Score: 3},
	}
	require.NoError(t, db.Create(&users).Error)

	var result []integrationUser
	require.NoError(t, db.Where("age = ?", 30).Order("name").Find(&result).Error)
	require.Len(t, result, 2)
	assert.Equal(t, "bob", result[0].Name)
	assert.Equal(t, "carol", result[1].Name)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("age = ?", 30).Count(&count).Error)
	assert.Equal(t, int64(2), count)
}

func TestIntegration_Update(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "eve", Email: "eve@example.com", Age: 20, Active: true, Score: 1}
	require.NoError(t, db.Create(&user).Error)

	require.NoError(t, db.Model(&user).Update("name", "eve-updated").Error)

	var found integrationUser
	require.NoError(t, db.First(&found, user.ID).Error)
	assert.Equal(t, "eve-updated", found.Name)
}

func TestIntegration_UpdatesAndSelect(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "frank", Email: "frank@example.com", Age: 20, Active: true, Score: 1}
	require.NoError(t, db.Create(&user).Error)

	require.NoError(t, db.Model(&user).Updates(map[string]interface{}{
		"name": "frank-updated",
		"age":  22,
	}).Error)

	var found integrationUser
	require.NoError(t, db.Select("name", "age").First(&found, user.ID).Error)
	assert.Equal(t, "frank-updated", found.Name)
	assert.Equal(t, 22, found.Age)
}

func TestIntegration_Delete(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "grace", Email: "grace@example.com", Age: 20, Active: true, Score: 1}
	require.NoError(t, db.Create(&user).Error)

	require.NoError(t, db.Delete(&user).Error)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Count(&count).Error)
	assert.Equal(t, int64(0), count)
}

func TestIntegration_BatchCreate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	batch := make([]integrationUser, 5)
	for i := range batch {
		batch[i] = integrationUser{
			Name:   "batch-user",
			Email:  fmt.Sprintf("batch%d-%s@example.com", i, uniqueSuffix()),
			Age:    10 + i,
			Active: true,
			Score:  float64(i),
		}
	}
	require.NoError(t, db.CreateInBatches(batch, 2).Error)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Count(&count).Error)
	assert.Equal(t, int64(5), count)
}

func TestIntegration_NotFound(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	var user integrationUser
	err := db.First(&user, 999999).Error
	assert.ErrorIs(t, err, gorm.ErrRecordNotFound)
}

func TestIntegration_WhereIn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	users := []integrationUser{
		{Name: "in-a", Email: "ina-" + uniqueSuffix() + "@example.com", Age: 10, Active: true, Score: 1},
		{Name: "in-b", Email: "inb-" + uniqueSuffix() + "@example.com", Age: 20, Active: true, Score: 2},
		{Name: "in-c", Email: "inc-" + uniqueSuffix() + "@example.com", Age: 30, Active: true, Score: 3},
	}
	require.NoError(t, db.Create(&users).Error)

	var result []integrationUser
	require.NoError(t, db.Where("age IN ?", []int{10, 30}).Order("age").Find(&result).Error)
	require.Len(t, result, 2)
	assert.Equal(t, 10, result[0].Age)
	assert.Equal(t, 30, result[1].Age)
}

func TestIntegration_WhereNull(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	require.NoError(t, db.Create(&integrationUser{
		Name: "has-remark", Email: "hr-" + uniqueSuffix() + "@example.com",
		Age: 1, Active: true, Score: 1, Remark: "x",
	}).Error)
	require.NoError(t, db.Create(&integrationUser{
		Name: "no-remark", Email: "nr-" + uniqueSuffix() + "@example.com",
		Age: 1, Active: true, Score: 1,
	}).Error)

	var count int64
	require.NoError(t, db.Model(&integrationUser{}).Where("remark IS NULL OR remark = ?", "").Count(&count).Error)
	assert.GreaterOrEqual(t, count, int64(1))
}

func TestIntegration_CreateSelectSkipDefault(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	row := integrationLog{Message: "select-only"}
	require.NoError(t, db.Select("Message").Create(&row).Error)

	var found integrationLog
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, 1, found.Level)
}
