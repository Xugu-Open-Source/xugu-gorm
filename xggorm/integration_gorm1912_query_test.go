//go:build integration && gorm1912

package xggorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_LimitAndOffsetSQL(t *testing.T) {
	db := openTestDB(t)

	type pageRow struct {
		ID   uint `gorm:"primary_key;AUTO_INCREMENT"`
		Sort int
	}

	setupTable(t, db, &pageRow{})

	for i := 1; i <= 5; i++ {
		require.NoError(t, db.Create(&pageRow{Sort: i}).Error)
	}

	var rows []pageRow
	require.NoError(t, db.Order("sort desc").Limit(2).Offset(1).Find(&rows).Error)
	require.Len(t, rows, 2)
	assert.Equal(t, 4, rows[0].Sort)
	assert.Equal(t, 3, rows[1].Sort)
}
