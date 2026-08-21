//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_AutoMigrate_AddColumn(t *testing.T) {
	db := openTestDB(t)

	require.NoError(t, db.DropTableIfExists(&migrateBaseModel{}).Error)
	require.NoError(t, db.AutoMigrate(&migrateBaseModel{}).Error)
	t.Cleanup(func() { _ = db.DropTableIfExists(&migrateBaseModel{}).Error })

	scope := db.NewScope(&migrateExtendedModel{})
	table := scope.TableName()
	assert.True(t, scope.Dialect().HasColumn(table, "code"))
	assert.False(t, scope.Dialect().HasColumn(table, "remark"))

	require.NoError(t, db.AutoMigrate(&migrateExtendedModel{}).Error)
	assert.True(t, scope.Dialect().HasColumn(table, "remark"))

	row := migrateExtendedModel{Code: "M001", Remark: "added-column"}
	require.NoError(t, db.Create(&row).Error)

	var found migrateExtendedModel
	require.NoError(t, db.Where("code = ?", "M001").First(&found).Error)
	assert.Equal(t, "added-column", found.Remark)
}

func TestIntegration_ModifyColumn_WidenVarchar(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &modifyColumnModel{})

	seed := modifyColumnModel{Note: "short-note"}
	require.NoError(t, db.Create(&seed).Error)

	scope := db.NewScope(&modifyColumnModel{})
	field, ok := scope.FieldByName("Note")
	require.True(t, ok)

	// Simulate widening varchar(32) -> varchar(128) via explicit type change.
	widerType := "varchar(128)"
	require.NoError(t, db.Model(&modifyColumnModel{}).ModifyColumn(field.DBName, widerType).Error)

	longNote := modifyColumnModel{ID: seed.ID, Note: "this-is-a-much-longer-note-than-32-chars-should-still-fit"}
	require.NoError(t, db.Save(&longNote).Error)

	var found modifyColumnModel
	require.NoError(t, db.First(&found, seed.ID).Error)
	assert.Equal(t, longNote.Note, found.Note)
}

func TestIntegration_ModifyColumn_UsingDialectDataType(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &modifyColumnModel{})

	type widerNoteModel struct {
		ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
		Note string `gorm:"column:note;size:128"`
	}

	scope := db.NewScope(&widerNoteModel{})
	field, ok := scope.FieldByName("Note")
	require.True(t, ok)

	newType := db.Dialect().DataTypeOf(field.StructField)
	require.NoError(t, db.Model(&modifyColumnModel{}).ModifyColumn("note", newType).Error)

	row := modifyColumnModel{Note: "widened-by-dialect-datatype-of-helper"}
	require.NoError(t, db.Create(&row).Error)
	assert.NotZero(t, row.ID)
}

func TestIntegration_AddAndRemoveIndex(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &indexProbeModel{})

	indexName := integrationTable("idx_email")
	scope := db.NewScope(&indexProbeModel{})

	require.NoError(t, db.Model(&indexProbeModel{}).AddIndex(indexName, "email").Error)
	assert.True(t, scope.Dialect().HasIndex(scope.TableName(), indexName))

	require.NoError(t, db.Model(&indexProbeModel{}).RemoveIndex(indexName).Error)
	assert.False(t, scope.Dialect().HasIndex(scope.TableName(), indexName))
}

func TestIntegration_DropColumn(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &schemaProbeModel{})

	scope := db.NewScope(&schemaProbeModel{})
	table := scope.TableName()
	require.True(t, scope.Dialect().HasColumn(table, "code"))

	require.NoError(t, db.Model(&schemaProbeModel{}).DropColumn("code").Error)
	assert.False(t, scope.Dialect().HasColumn(table, "code"))
	assert.True(t, scope.Dialect().HasColumn(table, "name"))
}
