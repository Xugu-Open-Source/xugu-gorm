//go:build integration && gorm120

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// GORM v1.20.x 集成测试骨架。
// 在 v1.20.0-xugu 分支实现编译通过后，在此文件及新的 *_gorm120_* 文件中扩充用例。

func TestIntegration_Gorm120_OpenAndPing(t *testing.T) {
	db := openTestDB(t)

	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Ping())
	assert.Equal(t, "xugu", db.Dialector.Name())
}

func TestIntegration_Gorm120_AutoMigrateAndCRUD(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	row := integrationLog{Message: "gorm120-smoke", Level: 1}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found integrationLog
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, "gorm120-smoke", found.Message)
}
