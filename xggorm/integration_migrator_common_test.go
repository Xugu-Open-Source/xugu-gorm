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
	tables, err := db.Migrator().GetTables()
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

func TestIntegration_ColumnTypes_Metadata(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	types, err := db.Migrator().ColumnTypes(&integrationUser{})
	require.NoError(t, err)

	for _, ct := range types {
		if strings.EqualFold(ct.Name(), "name") {
			nullable, ok := ct.Nullable()
			require.True(t, ok)
			assert.False(t, nullable)
		}
		if strings.EqualFold(ct.Name(), "remark") {
			nullable, ok := ct.Nullable()
			require.True(t, ok)
			assert.True(t, nullable)
		}
		if strings.EqualFold(ct.Name(), "id") {
			pk, ok := ct.PrimaryKey()
			require.True(t, ok)
			assert.True(t, pk)

			autoInc, ok := ct.AutoIncrement()
			require.True(t, ok)
			assert.True(t, autoInc)

			dbType := ct.DatabaseTypeName()
			assert.True(t, strings.EqualFold(dbType, "BIGINT"), "database type=%q", dbType)
		}
		if strings.EqualFold(ct.Name(), "email") {
			unique, ok := ct.Unique()
			require.True(t, ok)
			assert.True(t, unique)
		}
		if strings.EqualFold(ct.Name(), "name") {
			length, ok := ct.Length()
			require.True(t, ok)
			assert.Equal(t, int64(64), length)
		}
	}
}
