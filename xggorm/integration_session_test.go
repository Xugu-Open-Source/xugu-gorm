//go:build integration

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_SessionDryRun(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	var sql string
	tx := db.Session(&gorm.Session{DryRun: true}).Create(&integrationUser{
		Name: "dry", Email: "dry@example.com", Age: 1, Active: true, Score: 1,
	})
	require.NoError(t, tx.Error)
	sql = tx.Statement.SQL.String()
	assert.Contains(t, sql, "INSERT")
}

func TestIntegration_SessionSkipHooks(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "hook", Email: "hook-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1}
	require.NoError(t, db.Session(&gorm.Session{SkipHooks: true}).Create(&user).Error)
	assert.NotZero(t, user.ID)
}

func TestIntegration_DBResolverStatementReuse(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{Name: "stmt", Email: "stmt-" + uniqueSuffix() + "@example.com", Age: 1, Active: true, Score: 1}
	require.NoError(t, db.Create(&user).Error)

	var n int64
	require.NoError(t, db.Model(&integrationUser{}).Where("id = ?", user.ID).Count(&n).Error)
	assert.Equal(t, int64(1), n)
}

func TestIntegration_ChainScopes(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	require.NoError(t, db.Create(&integrationArticle{Title: "s1", Content: "c", Views: 1, Amount: 1}).Error)
	require.NoError(t, db.Create(&integrationArticle{Title: "s2", Content: "c", Views: 5, Amount: 5}).Error)

	scope := func(minViews int) func(*gorm.DB) *gorm.DB {
		return func(tx *gorm.DB) *gorm.DB {
			return tx.Where("views >= ?", minViews)
		}
	}

	var rows []integrationArticle
	require.NoError(t, db.Scopes(scope(3)).Find(&rows).Error)
	require.Len(t, rows, 1)
	assert.Equal(t, 5, rows[0].Views)
}
