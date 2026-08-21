//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_HasTable(t *testing.T) {
	db := openTestDB(t)

	require.False(t, db.HasTable(&schemaProbeModel{}))
	setupTable(t, db, &schemaProbeModel{})
	assert.True(t, db.HasTable(&schemaProbeModel{}))
	assert.True(t, db.HasTable(integrationTable("schema_probe")))
}

func TestIntegration_HasColumn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &schemaProbeModel{})

	scope := db.NewScope(&schemaProbeModel{})
	table := scope.TableName()
	assert.True(t, scope.HasColumn("Name"))
	assert.True(t, scope.HasColumn("code"))
	assert.True(t, scope.Dialect().HasColumn(table, "name"))
	assert.False(t, scope.Dialect().HasColumn(table, "missing_col"))
}

func TestIntegration_CurrentDatabase(t *testing.T) {
	db := openTestDB(t)
	name := db.Dialect().CurrentDatabase()
	assert.NotEmpty(t, name)
}

func TestIntegration_HasIndex_UniqueIndexFromTag(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &mergeTestProduct{})

	scope := db.NewScope(&mergeTestProduct{})
	// unique_index on sku creates an index during AutoMigrate
	found := false
	for _, field := range scope.GetStructFields() {
		if field.DBName != "sku" {
			continue
		}
		if name, ok := field.TagSettingsGet("UNIQUE_INDEX"); ok {
			if name == "" || name == "UNIQUE_INDEX" {
				name = scope.Dialect().BuildKeyName("uix", scope.TableName(), field.DBName)
			}
			assert.True(t, scope.Dialect().HasIndex(scope.TableName(), name))
			found = true
		}
	}
	assert.True(t, found, "sku should have unique_index tag")
}

func TestIntegration_AddAndRemoveForeignKey(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &QueryTestUser{})
	setupTable(t, db, &QueryTestOrder{})

	usersTable := QueryTestUser{}.TableName()
	ordersTable := QueryTestOrder{}.TableName()
	foreignKeyDest := usersTable + "(id)"
	foreignKeyName := db.NewScope(&QueryTestOrder{}).Dialect().BuildKeyName(ordersTable, "user_id", foreignKeyDest, "foreign")
	require.NoError(t, db.Model(&QueryTestOrder{}).AddForeignKey("user_id", foreignKeyDest, "RESTRICT", "RESTRICT").Error)
	assert.True(t, db.NewScope(&QueryTestOrder{}).Dialect().HasForeignKey(ordersTable, foreignKeyName))

	invalidOrder := QueryTestOrder{UserID: 999999, Amount: 1}
	assert.Error(t, db.LogMode(false).Create(&invalidOrder).Error)

	require.NoError(t, db.Model(&QueryTestOrder{}).RemoveForeignKey("user_id", foreignKeyDest).Error)
	assert.False(t, db.NewScope(&QueryTestOrder{}).Dialect().HasForeignKey(ordersTable, foreignKeyName))
}
