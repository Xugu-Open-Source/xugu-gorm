//go:build integration && gorm1912

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestIntegration_Create_AutoIncrementID verifies v1.9.12 create callback:
// LastInsertIDOutputInterstitial returns empty so GORM uses driver LastInsertId.
func TestIntegration_Create_AutoIncrementID(t *testing.T) {
	db := openTestDB(t)

	type idRow struct {
		ID      uint   `gorm:"primary_key;AUTO_INCREMENT"`
		Payload string `gorm:"size:64"`
	}

	setupTable(t, db, &idRow{})

	row := idRow{Payload: "gorm1912-lastinsertid"}
	require.NoError(t, db.Create(&row).Error)
	require.NotZero(t, row.ID, "Create must populate identity PK via LastInsertId path")

	var found idRow
	require.NoError(t, db.First(&found, row.ID).Error)
	assert.Equal(t, row.ID, found.ID)
	assert.Equal(t, "gorm1912-lastinsertid", found.Payload)
}
