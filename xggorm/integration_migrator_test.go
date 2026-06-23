//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_AutoMigrateAndHasTable(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	m := db.Migrator()
	assert.True(t, m.HasTable(&integrationLog{}))
	assert.True(t, m.HasTable("xggorm_it_logs"))
}

func TestIntegration_HasColumn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	m := db.Migrator()
	assert.True(t, m.HasColumn(&integrationLog{}, "message"))
	assert.True(t, m.HasColumn(&integrationLog{}, "Message"))
	assert.False(t, m.HasColumn(&integrationLog{}, "not_exist_col"))
}

func TestIntegration_ColumnTypes(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	types, err := db.Migrator().ColumnTypes(&integrationUser{})
	require.NoError(t, err)
	require.NotEmpty(t, types)

	names := make(map[string]bool, len(types))
	for _, ct := range types {
		names[ct.Name()] = true
	}
	assert.True(t, names["name"] || names["NAME"])
	assert.True(t, names["email"] || names["EMAIL"])
}

func TestIntegration_GetTables(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	tables, err := db.Migrator().GetTables()
	require.NoError(t, err)
	assert.Contains(t, tables, "xggorm_it_logs")
}

func TestIntegration_DropTable(t *testing.T) {
	db := openTestDB(t)

	_ = db.Migrator().DropTable(&integrationLog{})
	require.NoError(t, db.AutoMigrate(&integrationLog{}))
	require.True(t, db.Migrator().HasTable(&integrationLog{}))

	require.NoError(t, db.Migrator().DropTable(&integrationLog{}))
	assert.False(t, db.Migrator().HasTable(&integrationLog{}))
}

type integrationLogV1 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128"`
}

func (integrationLogV1) TableName() string { return "xggorm_it_logs" }

type integrationLogV2 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128"`
	Level   int    `gorm:"default:1"`
}

func (integrationLogV2) TableName() string { return "xggorm_it_logs" }

func TestIntegration_AddColumnViaMigrate(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationLogV1{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationLogV1{}) })

	require.NoError(t, db.AutoMigrate(&integrationLogV1{}))
	assert.True(t, db.Migrator().HasColumn(&integrationLogV1{}, "message"))
	assert.False(t, db.Migrator().HasColumn(&integrationLogV1{}, "level"))

	require.NoError(t, db.AutoMigrate(&integrationLogV2{}))
	assert.True(t, db.Migrator().HasColumn(&integrationLogV2{}, "level"))
}
