//go:build integration && gorm125

package xggorm

import (
	"bytes"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestIntegration_NewOpenAndMigrator(t *testing.T) {
	db := openTestDB(t)
	assert.Equal(t, "xugu", db.Dialector.Name())

	m := xuguMigrator(t, db)
	assert.NotNil(t, m.DB)
	assert.Equal(t, "xugu", m.Dialector.Name())
}

func TestIntegration_OpenWithInjectedConn(t *testing.T) {
	db := openTestDBWithConn(t)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Ping())
}

func TestIntegration_ApplyNowFunc(t *testing.T) {
	d := Dialector{Config: &Config{}}
	cfg := &gorm.Config{}
	require.NoError(t, d.Apply(cfg))
	require.NotNil(t, cfg.NowFunc)

	now := cfg.NowFunc()
	assert.False(t, now.IsZero())
	assert.Equal(t, 0, now.Nanosecond()%int(time.Millisecond))
}

func TestIntegration_NowFuncPrecision(t *testing.T) {
	d := Dialector{Config: &Config{}}
	fn := d.NowFunc(3)
	now := fn()
	assert.Equal(t, 0, now.Nanosecond()%int(time.Millisecond))
}

func TestIntegration_BindVarAndQuote(t *testing.T) {
	db := openTestDB(t)
	d := xuguDialector(t, db)

	stmt := db.Statement
	stmt.DB = db

	var bind bytes.Buffer
	d.BindVarTo(&bind, stmt, 1)
	assert.Equal(t, "?", bind.String())

	var quoted bytes.Buffer
	d.QuoteTo(&quoted, "col_name")
	assert.Equal(t, "`col_name`", quoted.String())

	var dotted bytes.Buffer
	d.QuoteTo(&dotted, "schema.table")
	assert.Contains(t, dotted.String(), "`schema`")
	assert.Contains(t, dotted.String(), "`table`")
}

func TestIntegration_DefaultValueOfViaCreate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationLog{})

	row := integrationLog{Message: "use-default-level"}
	require.NoError(t, db.Select("Message").Create(&row).Error)

	var found integrationLog
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, 1, found.Level)
}

func TestIntegration_ConfigDefaultStringSize(t *testing.T) {
	db := openTestDBWithStringSize(t, 96)
	_ = db.Migrator().DropTable(&integrationDefaultString{})
	t.Cleanup(func() { _ = db.Migrator().DropTable(&integrationDefaultString{}) })
	require.NoError(t, db.AutoMigrate(&integrationDefaultString{}))

	row := integrationDefaultString{Code: "code-" + uniqueSuffix()}
	require.NoError(t, db.Create(&row).Error)
	assert.True(t, db.Migrator().HasTable(&integrationDefaultString{}))
}

func TestIntegration_ClauseBuildersRegistered(t *testing.T) {
	db := openTestDB(t)
	d := xuguDialector(t, db)
	builders := d.ClauseBuilders()
	assert.Contains(t, builders, ClauseOnConflict)
	assert.Contains(t, builders, ClauseValues)
}

func TestIntegration_CreateWithoutOnConflictUsesDefaultCallback(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &integrationUser{})

	user := integrationUser{
		Name: "normal-create", Email: "nc-" + uniqueSuffix() + "@example.com",
		Age: 1, Active: true, Score: 1,
	}
	require.NoError(t, db.Create(&user).Error)
	require.NotZero(t, user.ID)
}
