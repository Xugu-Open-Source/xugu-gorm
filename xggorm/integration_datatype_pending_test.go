//go:build integration

package xggorm

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Pending DDL/dialect fixes — tests use default dialector and must not be skipped.
// They may fail until xggorm maps types correctly for Xugu.

func TestIntegration_Pending_MigrateDatetimePrecision(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDatetime{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDatetime{}, "created_at"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDatetime{}, "updated_at"))
}

func TestIntegration_Pending_MigrateNumeric(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingNumeric{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasColumn(&integrationPendingNumeric{}, "score"))
}

func TestIntegration_Pending_MigrateVarbinary(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingVarbinary{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasColumn(&integrationPendingVarbinary{}, "bio"))
}

func TestIntegration_Pending_MigrateColumnDefaults(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDefaults{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDefaults{}, "age"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingDefaults{}, "active"))
}

func TestIntegration_Pending_MigrateBlobTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingBlob{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasColumn(&integrationPendingBlob{}, "small"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingBlob{}, "medium"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingBlob{}, "large"))
}

func TestIntegration_Pending_MigrateFullTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationFullTypeUser{})
	require.NotNil(t, db)
	assert.True(t, db.Migrator().HasTable(&integrationFullTypeUser{}))
}

func TestIntegration_Pending_CRUDFullTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationFullTypeUser{})

	user := integrationFullTypeUser{
		Name:   "pending-user",
		Email:  "pending-" + uniqueSuffix() + "@example.com",
		Age:    20,
		Active: true,
		Score:  88.88,
		Bio:    []byte("bio-bytes"),
	}
	require.NoError(t, db.Create(&user).Error)
	require.NotZero(t, user.ID)
	assert.False(t, user.CreatedAt.IsZero())
	assert.False(t, user.UpdatedAt.IsZero())

	var found integrationFullTypeUser
	require.NoError(t, db.First(&found, user.ID).Error)
	assert.Equal(t, user.Name, found.Name)
	assert.Equal(t, user.Email, found.Email)
	assert.Equal(t, user.Age, found.Age)
	assert.Equal(t, user.Active, found.Active)
	assert.InDelta(t, user.Score, found.Score, 0.01)
	assert.Equal(t, user.Bio, found.Bio)

	require.NoError(t, db.Model(&found).Update("name", "pending-updated").Error)
	require.NoError(t, db.First(&found, user.ID).Error)
	assert.Equal(t, "pending-updated", found.Name)
	assert.True(t, found.UpdatedAt.After(user.UpdatedAt) || found.UpdatedAt.Equal(user.UpdatedAt))
}

func TestIntegration_Pending_ReadWriteTimeColumn(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingDatetime{})

	row := integrationPendingDatetime{}
	require.NoError(t, db.Create(&row).Error)
	require.False(t, row.CreatedAt.IsZero())

	before := time.Now().Add(-time.Minute)
	var loaded integrationPendingDatetime
	require.NoError(t, db.First(&loaded, row.ID).Error)
	assert.True(t, loaded.CreatedAt.After(before))
}

func TestIntegration_Pending_MigrateIntSizes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIntSizes{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingIntSizes{}, "tiny_col"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingIntSizes{}, "medium_col"))
}

func TestIntegration_Pending_CRUDIntSizes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIntSizes{})
	row := integrationPendingIntSizes{TinyCol: 1, SmallCol: 2, MediumCol: 3, IntCol: 4, BigCol: 5}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingIntSizes
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, int8(1), found.TinyCol)
	assert.Equal(t, int64(5), found.BigCol)
}

func TestIntegration_Pending_MigrateAutoRandom(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingAutoRandom{})
	assert.True(t, db.Migrator().HasTable(&integrationPendingAutoRandom{}))
}

func TestIntegration_Pending_CRUDAutoRandom(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingAutoRandom{})
	row := integrationPendingAutoRandom{Name: "ar-" + uniqueSuffix()}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID)

	var found integrationPendingAutoRandom
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, row.ID, found.ID)
}

func TestIntegration_Pending_MigrateClob(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingClob{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingClob{}, "body"))
}

func TestIntegration_Pending_CRUDClob(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingClob{})
	body := make([]byte, 1024)
	for i := range body {
		body[i] = 'x'
	}
	row := integrationPendingClob{Body: string(body)}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingClob
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Len(t, found.Body, 1024)
}

func TestIntegration_Pending_MigrateFloatTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingFloatTypes{})
	assert.True(t, db.Migrator().HasColumn(&integrationPendingFloatTypes{}, "f32"))
	assert.True(t, db.Migrator().HasColumn(&integrationPendingFloatTypes{}, "numeric"))
}

func TestIntegration_Pending_CRUDFloatTypes(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingFloatTypes{})
	row := integrationPendingFloatTypes{F32: 1.5, F64: 2.5, Numeric: 3.4567}
	require.NoError(t, db.Create(&row).Error)

	var found integrationPendingFloatTypes
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.InDelta(t, 1.5, float64(found.F32), 0.01)
	assert.InDelta(t, 3.4567, found.Numeric, 0.0001)
}

func TestIntegration_Pending_MigrateIdentitySeed(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIdentitySeed{})
	assert.True(t, db.Migrator().HasTable(&integrationPendingIdentitySeed{}))
}

func TestIntegration_Pending_CRUDIdentitySeed(t *testing.T) {
	db := setupPendingTable(t, &integrationPendingIdentitySeed{})
	row := integrationPendingIdentitySeed{Name: "id-seed"}
	require.NoError(t, db.Create(&row).Error)
	require.GreaterOrEqual(t, row.ID, int64(100))
}

