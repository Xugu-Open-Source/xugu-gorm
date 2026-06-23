//go:build integration && gorm125

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_Migrator_CreateTable(t *testing.T) {
	db := openTestDB(t)
	m := xuguMigrator(t, db)
	_ = m.DropTable(&integrationOrder{})

	require.NoError(t, m.CreateTable(&integrationOrder{}))
	assert.True(t, m.HasTable(&integrationOrder{}))
	t.Cleanup(func() { _ = m.DropTable(&integrationOrder{}) })
}

func TestIntegration_Migrator_HasIndexFromAutoMigrate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationArticle{})

	m := xuguMigrator(t, db)
	assert.True(t, m.HasIndex(&integrationArticle{}, "idx_it_article_title"))
	assert.True(t, m.HasIndex(&integrationArticle{}, "Title"))
}

type integrationOrderExt struct {
	ID     int64  `gorm:"primaryKey;autoIncrement"`
	Code   string `gorm:"size:32;uniqueIndex"`
	Status string `gorm:"size:16;not null"`
	Remark string `gorm:"size:64"`
}

func (integrationOrderExt) TableName() string { return "xggorm_it_orders" }

func TestIntegration_Migrator_AddAndDropColumn(t *testing.T) {
	db := openTestDB(t)
	_ = db.Migrator().DropTable(&integrationOrder{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationOrder{}) })

	require.NoError(t, db.AutoMigrate(&integrationOrder{}))
	m := xuguMigrator(t, db)
	assert.False(t, m.HasColumn(&integrationOrder{}, "remark"))

	require.NoError(t, m.Migrator.AddColumn(&integrationOrderExt{}, "Remark"))
	assert.True(t, m.HasColumn(&integrationOrderExt{}, "remark"))

	require.NoError(t, m.Migrator.DropColumn(&integrationOrderExt{}, "Remark"))
	assert.False(t, m.HasColumn(&integrationOrderExt{}, "remark"))
}

func TestIntegration_Migrator_ColumnTypeMetadata(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	types, err := db.Migrator().ColumnTypes(&integrationUser{})
	require.NoError(t, err)
	require.NotEmpty(t, types)

	for _, ct := range types {
		_ = ct.DatabaseTypeName()
		_, _ = ct.Length()
		_, _, _ = ct.DecimalSize()
		_, _ = ct.Nullable()
		_, _ = ct.Unique()
		_, _ = ct.PrimaryKey()
		_, _ = ct.DefaultValue()
		_, _ = ct.Comment()
	}
}

func TestIntegration_Migrator_GetTypeAliases(t *testing.T) {
	m := Migrator{Dialector: Dialector{Config: &Config{}}}
	assert.Equal(t, []string{"varchar"}, m.GetTypeAliases("char"))
	assert.Nil(t, m.GetTypeAliases("unknown"))
}

func TestIntegration_Migrator_CurrentSchema(t *testing.T) {
	db := openTestDB(t)
	m := xuguMigrator(t, db)
	stmt := &gorm.Statement{DB: db, Table: "xggorm_it_users"}
	dbName, table := m.CurrentSchema(stmt, "xggorm_it_users")
	assert.NotEmpty(t, dbName)
	assert.Equal(t, "xggorm_it_users", table)

	schema, table2 := m.CurrentSchema(stmt, "SYSTEM.xggorm_it_users")
	assert.Equal(t, "SYSTEM", schema)
	assert.Equal(t, "xggorm_it_users", table2)
}
