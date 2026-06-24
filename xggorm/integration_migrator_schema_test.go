//go:build integration

package xggorm

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_AlterColumn_WidenVarchar(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationPendingMsgV1{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationPendingMsgV1{}) })

	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV1{}))
	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV2{}))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingMsgV2{}, "message"))
}

func TestIntegration_AlterColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingMsgV1{})
	m := xuguMigrator(t, db)

	require.NoError(t, db.AutoMigrate(&integrationPendingMsgV2{}))
	require.NoError(t, m.AlterColumn(&integrationPendingMsgV2{}, "Message"))
}

func TestIntegration_AlterColumnComment(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingComment{})
	m := xuguMigrator(t, db)

	require.NoError(t, m.AlterColumnComment(&integrationPendingComment{}, "message"))

	types, err := db.Migrator().ColumnTypes(&integrationPendingComment{})
	require.NoError(t, err)
	for _, ct := range types {
		if strings.EqualFold(ct.Name(), "message") {
			comment, _ := ct.Comment()
			assert.Equal(t, "integration comment", comment)
		}
	}
}

func TestIntegration_AlterColumnComment_EscapedQuote(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingCommentEscaped{})
	m := xuguMigrator(t, db)

	require.NoError(t, m.AlterColumnComment(&integrationPendingCommentEscaped{}, "message"))

	types, err := db.Migrator().ColumnTypes(&integrationPendingCommentEscaped{})
	require.NoError(t, err)
	for _, ct := range types {
		if strings.EqualFold(ct.Name(), "message") {
			comment, ok := ct.Comment()
			require.True(t, ok)
			assert.Equal(t, "O'Reilly integration", comment)
		}
	}
}

func TestIntegration_MigrateColumnCommentDiff(t *testing.T) {
	db := openDefaultTestDB(t)
	_ = db.Migrator().DropTable(&integrationPendingComment{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationPendingComment{}) })

	require.NoError(t, db.AutoMigrate(&integrationPendingComment{}))
	require.NoError(t, db.AutoMigrate(&integrationPendingComment{}))
}

func TestIntegration_RenameIndex(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingRename{})
	m := xuguMigrator(t, db)

	require.NoError(t, m.RenameIndex(&integrationPendingRename{}, "idx_it_pending_rename_name", "idx_it_pending_rename_new"))
	assert.True(t, m.HasIndex(&integrationPendingRename{}, "idx_it_pending_rename_new"))
}

func TestIntegration_RenameColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingRename{})
	m := db.Migrator()

	require.NoError(t, m.RenameColumn(&integrationPendingRename{}, "name", "title"))
	assert.True(t, m.HasColumn(&integrationPendingRename{}, "title"))
}

func TestIntegration_DropConstraint(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingConstraint{})
	m := db.Migrator()
	require.True(t, m.HasIndex(&integrationPendingConstraint{}, "idx_it_pending_code"))

	require.NoError(t, m.DropConstraint(&integrationPendingConstraint{}, "idx_it_pending_code"))
	assert.False(t, m.HasIndex(&integrationPendingConstraint{}, "idx_it_pending_code"))
}

func TestIntegration_DropIndexAndRecreate(t *testing.T) {
	db := setupPendingTable(t, &integrationArticle{})
	m := xuguMigrator(t, db)
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))

	require.NoError(t, m.DropIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.False(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))

	require.NoError(t, m.CreateIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))
}

func TestIntegration_GetIndexes(t *testing.T) {
	db := setupPendingTable(t, &integrationArticle{})
	m := db.Migrator()

	indexes, err := m.GetIndexes(&integrationArticle{})
	require.NoError(t, err)
	require.NotEmpty(t, indexes)

	names := make(map[string]bool, len(indexes))
	for _, idx := range indexes {
		names[idx.Name()] = true
		cols := idx.Columns()
		assert.NotEmpty(t, cols)
	}
	assert.True(t, names["idx_it_article_title"])
}
