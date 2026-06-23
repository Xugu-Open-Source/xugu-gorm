//go:build integration

package xggorm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Pending migrator fixes — tests assert correct behavior after dialect/SQL fixes.

func TestIntegration_Pending_CurrentDatabase(t *testing.T) {
	db := openDefaultTestDB(t)
	name := db.Migrator().CurrentDatabase()
	assert.NotEmpty(t, name)
	// DSN uses DB=SYSTEM
	assert.True(t, strings.EqualFold(name, "SYSTEM"), "current database=%q", name)
}

func TestIntegration_Pending_HasIndex(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingConstraint{})

	m := db.Migrator()
	assert.True(t, m.HasIndex(&integrationPendingConstraint{}, "idx_it_pending_code"),
		"HasIndex should find unique index by name")
	assert.True(t, m.HasIndex(&integrationPendingConstraint{}, "Code"),
		"HasIndex should resolve index from field name")
}

func TestIntegration_Pending_HasConstraint(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingConstraint{})

	m := db.Migrator()
	assert.True(t, m.HasConstraint(&integrationPendingConstraint{}, "idx_it_pending_code"),
		"HasConstraint should detect unique constraint/index")
}

func TestIntegration_Pending_AlterColumnComment(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingComment{})

	m := db.Migrator().(Migrator)
	require.NoError(t, m.AlterColumnComment(&integrationPendingComment{}, "message"))

	types, err := db.Migrator().ColumnTypes(&integrationPendingComment{})
	require.NoError(t, err)

	var comment string
	for _, ct := range types {
		if strings.EqualFold(ct.Name(), "message") {
			comment, _ = ct.Comment()
			break
		}
	}
	assert.Equal(t, "integration comment", comment)
}

func TestIntegration_Pending_ColumnTypesWithDefaults(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDefaults{})

	types, err := db.Migrator().ColumnTypes(&integrationPendingDefaults{})
	require.NoError(t, err)
	require.NotEmpty(t, types)

	colMap := make(map[string]bool, len(types))
	for _, ct := range types {
		colMap[strings.ToLower(ct.Name())] = true
	}
	assert.True(t, colMap["age"])
	assert.True(t, colMap["active"])
}

func TestIntegration_Pending_DropConstraint(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingConstraint{})

	m := db.Migrator()
	require.True(t, m.HasIndex(&integrationPendingConstraint{}, "idx_it_pending_code"))

	require.NoError(t, m.DropConstraint(&integrationPendingConstraint{}, "idx_it_pending_code"))
	assert.False(t, m.HasIndex(&integrationPendingConstraint{}, "idx_it_pending_code"))
}

func TestIntegration_Pending_DropIndexAndRecreate(t *testing.T) {
	db := setupPendingTable(t, &integrationArticle{})
	m := xuguMigrator(t, db)
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))

	require.NoError(t, m.DropIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.False(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))

	require.NoError(t, m.CreateIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))
}

func TestIntegration_Pending_AlterColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingMsgV1{})
	m := xuguMigrator(t, db)

	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV2{}))
	require.NoError(t, m.AlterColumn(&integrationPendingMsgV2{}, "Message"))
	assert.True(t, m.HasColumn(&integrationPendingMsgV2{}, "message"))
}

func TestIntegration_Pending_MigrateColumnResize(t *testing.T) {
	db := openDefaultTestDB(t)
	_ = db.Migrator().DropTable(&integrationPendingMsgV1{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationPendingMsgV1{}) })

	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV1{}))
	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV2{}))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingMsgV2{}, "message"))
}

func TestIntegration_Pending_RenameIndex(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingRename{})
	m := xuguMigrator(t, db)

	require.NoError(t, m.RenameIndex(&integrationPendingRename{}, "idx_it_pending_rename_name", "idx_it_pending_rename_new"))
	assert.True(t, m.HasIndex(&integrationPendingRename{}, "idx_it_pending_rename_new"))
	assert.False(t, m.HasIndex(&integrationPendingRename{}, "idx_it_pending_rename_name"))
}

func TestIntegration_Pending_RenameColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingRename{})
	m := db.Migrator()

	require.NoError(t, m.RenameColumn(&integrationPendingRename{}, "name", "title"))
	assert.True(t, m.HasColumn(&integrationPendingRename{}, "title"))
	assert.False(t, m.HasColumn(&integrationPendingRename{}, "name"))
}

func TestIntegration_Pending_MigrateColumnCommentDiff(t *testing.T) {
	db := openDefaultTestDB(t)
	_ = db.Migrator().DropTable(&integrationPendingComment{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationPendingComment{}) })

	require.NoError(t, db.AutoMigrate(&integrationPendingComment{}))
	// trigger smart migrate comment sync via second migrate
	require.NoError(t, db.AutoMigrate(&integrationPendingComment{}))
}

