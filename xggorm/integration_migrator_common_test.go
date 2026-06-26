//go:build integration

package xggorm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_AutoMigrate_Idempotent(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationLog{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationLog{}) })

	require.NoError(t, db.AutoMigrate(&integrationLog{}))
	require.NoError(t, db.AutoMigrate(&integrationLog{}))
	assert.True(t, db.Migrator().HasTable(&integrationLog{}))
}

func TestIntegration_AutoMigrate_MultiModels(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationCatalog{}, &integrationInventory{})
	t.Cleanup(func() {
		_ = db.Migrator().DropTable(&integrationInventory{}, &integrationCatalog{})
	})

	require.NoError(t, db.AutoMigrate(&integrationCatalog{}, &integrationInventory{}))
	tables, err := xuguMigrator(t, db).GetTables()
	require.NoError(t, err)
	assert.Contains(t, tables, "xggorm_it_catalog")
	assert.Contains(t, tables, "xggorm_it_inventory")
}

func TestIntegration_CurrentDatabase(t *testing.T) {
	db := openTestDB(t)
	name := db.Migrator().CurrentDatabase()
	assert.NotEmpty(t, name)
	assert.True(t, strings.EqualFold(name, "SYSTEM"), "current database=%q", name)
}

func TestIntegration_HasIndex_FromTag(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	m := db.Migrator()
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.True(t, m.HasIndex(&integrationArticle{}, "Title"))
}

func TestIntegration_HasConstraint_UniqueIndex(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationPendingConstraint{})

	m := db.Migrator()
	assert.True(t, m.HasConstraint(&integrationPendingConstraint{}, "idx_it_pending_code"))
}

func TestIntegration_Migrate_DefaultValue(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	row := integrationLog{Message: "default-level"}
	require.NoError(t, db.Select("Message").Create(&row).Error)

	var found integrationLog
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, 1, found.Level)
}

func TestIntegration_Migrate_NotNull(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	err := db.Omit("Name").Create(&integrationUser{
		Email: "nn-" + uniqueSuffix() + "@example.com",
		Age:   1, Active: true, Score: 1,
	}).Error
	assert.Error(t, err)
}

func TestIntegration_Migrate_IdentityAutoIncrement(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{
		Name: "identity", Email: "id-" + uniqueSuffix() + "@example.com",
		Age: 1, Active: true, Score: 1,
	}
	require.NoError(t, db.Create(&user).Error)
	assert.NotZero(t, user.ID)
}

func TestIntegration_Migrator_CreateTableThenMigrate(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationOrder{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationOrder{}) })

	require.NoError(t, db.Migrator().CreateTable(&integrationOrder{}))
	assert.True(t, db.Migrator().HasTable(&integrationOrder{}))
	require.NoError(t, db.AutoMigrate(&integrationOrder{}))
	assert.True(t, db.Migrator().HasColumn(&integrationOrder{}, "code"))
}

// GORM v1.20.5 ColumnTypes 返回 gorm.ColumnType；驱动对 nullable/length 的报告因版本而异，此处做冒烟验证。
func TestIntegration_ColumnTypes_DriverMetadata(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	types, err := db.Migrator().ColumnTypes(&integrationUser{})
	require.NoError(t, err)
	require.NotEmpty(t, types)

	m := xuguMigrator(t, db)
	foundName, foundEmail := false, false
	for _, ct := range types {
		if ct == nil {
			continue
		}
		name := strings.ToLower(ct.Name())
		assert.NotEmpty(t, ct.DatabaseTypeName())

		switch name {
		case "name":
			foundName = true
			_, ok := ct.Nullable()
			assert.True(t, ok, "driver should report nullable for name")
		case "email":
			foundEmail = true
			assert.True(t, m.HasIndex(&integrationUser{}, "email") || m.HasIndex(&integrationUser{}, "Email"))
		}
	}
	assert.True(t, foundName)
	assert.True(t, foundEmail)
}

func TestIntegration_FullTypeAutoMigrate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationFullTypeUser{})

	row := integrationFullTypeUser{
		Name:  "full-type",
		Email: "ft-" + uniqueSuffix() + "@example.com",
	}
	require.NoError(t, db.Create(&row).Error)
	assert.NotZero(t, row.ID)
}
