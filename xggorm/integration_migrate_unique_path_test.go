//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 在 GORM v1.25.0 + xugu 方言下：uniqueIndex 通过 AutoMigrate -> MigrateColumn（内联 unique 检查）+ CreateIndex 完成，
// 不依赖 GORM v1.25.7+ 父类末尾调用的 MigrateColumnUnique 链路。
func TestIntegration_UniqueIndexPath_OnGORM1250(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUniquePath{})

	m := db.Migrator()
	assert.True(t, m.HasIndex(&integrationUniquePath{}, "uk_unique_path"))
	assert.True(t, m.HasConstraint(&integrationUniquePath{}, "uk_unique_path"))

	require.NoError(t, db.AutoMigrate(&integrationUniquePath{}))
	assert.True(t, m.HasIndex(&integrationUniquePath{}, "uk_unique_path"))
	assert.True(t, m.HasConstraint(&integrationUniquePath{}, "uk_unique_path"))
}
