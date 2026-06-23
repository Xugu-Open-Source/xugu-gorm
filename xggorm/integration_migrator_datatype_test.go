//go:build integration

package xggorm

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_MigrateDatetimePrecision(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDatetime{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDatetime{}, "created_at"))
}

func TestIntegration_MigrateNumeric(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingNumeric{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingNumeric{}, "score"))
}

func TestIntegration_MigrateVarbinary(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingVarbinary{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingVarbinary{}, "bio"))
}

func TestIntegration_MigrateColumnDefaults(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDefaults{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDefaults{}, "age"))
}

func TestIntegration_MigrateBlobTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingBlob{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingBlob{}, "small"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingBlob{}, "medium"))
}

func TestIntegration_MigrateFullTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationFullTypeUser{})
	assert.True(t, db.Migrator().HasTable(&integrationFullTypeUser{}))
}

func TestIntegration_CRUDFullTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationFullTypeUser{})

	user := integrationFullTypeUser{
		Name: "full-user", Email: "full-" + uniqueSuffix() + "@example.com",
		Age: 20, Active: true, Score: 88.88, Bio: []byte("bio"),
	}
	require.NoError(t, db.Create(&user).Error)
	require.NotZero(t, user.ID)

	var found integrationFullTypeUser
	require.NoError(t, db.First(&found, user.ID).Error)
	assert.Equal(t, user.Bio, found.Bio)
}

func TestIntegration_ReadWriteTimeColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDatetime{})

	row := integrationPendingDatetime{}
	require.NoError(t, db.Create(&row).Error)
	require.False(t, row.CreatedAt.IsZero())

	var loaded integrationPendingDatetime
	require.NoError(t, db.First(&loaded, row.ID).Error)
	assert.True(t, loaded.CreatedAt.After(time.Now().Add(-time.Minute)))
}

func TestIntegration_MigrateIntSizes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIntSizes{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingIntSizes{}, "medium_col"))
}

func TestIntegration_CRUDIntSizes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIntSizes{})
	row := integrationPendingIntSizes{TinyCol: 1, SmallCol: 2, MediumCol: 3, IntCol: 4, BigCol: 5}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingIntSizes
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, int64(5), found.BigCol)
}

func TestIntegration_MigrateAutoRandom(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingAutoRandom{})
	assert.True(t, db.Migrator().HasTable(&integrationPendingAutoRandom{}))
}

func TestIntegration_CRUDAutoRandom(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingAutoRandom{})
	row := integrationPendingAutoRandom{Name: "ar-" + uniqueSuffix()}
	require.NoError(t, db.Create(&row).Error)
	assert.NotZero(t, row.ID)
}

func TestIntegration_MigrateClob(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingClob{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingClob{}, "body"))
}

func TestIntegration_CRUDClob(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingClob{})
	body := make([]byte, 512)
	for i := range body {
		body[i] = 'x'
	}
	row := integrationPendingClob{Body: string(body)}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingClob
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Len(t, found.Body, 512)
}

func TestIntegration_MigrateFloatTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingFloatTypes{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingFloatTypes{}, "numeric"))
}

func TestIntegration_CRUDFloatTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingFloatTypes{})
	row := integrationPendingFloatTypes{F32: 1.5, F64: 2.5, Numeric: 3.4567}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingFloatTypes
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.InDelta(t, 3.4567, found.Numeric, 0.0001)
}

func TestIntegration_MigrateIdentitySeed(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIdentitySeed{})
	assert.True(t, db.Migrator().HasTable(&integrationPendingIdentitySeed{}))
}

func TestIntegration_CRUDIdentitySeed(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIdentitySeed{})
	row := integrationPendingIdentitySeed{Name: "seed"}
	require.NoError(t, db.Create(&row).Error)
	require.GreaterOrEqual(t, row.ID, int64(100))
}

func TestIntegration_ColumnTypesWithDefaults(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDefaults{})

	types, err := db.Migrator().ColumnTypes(&integrationPendingDefaults{})
	require.NoError(t, err)
	assert.NotEmpty(t, types)
}
