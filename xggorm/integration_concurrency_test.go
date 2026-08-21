//go:build integration

package xggorm

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIntegration_ConcurrentTransactionsAndUnsupportedForUpdate(t *testing.T) {
	db := openTestDB(t)
	setupTable(t, db, &txTestLog{})

	otherDB := openTestDB(t)
	start := make(chan struct{})
	errs := make(chan error, 2)
	var wg sync.WaitGroup
	for index, connection := range []*gorm.DB{db, otherDB} {
		wg.Add(1)
		go func(index int, connection *gorm.DB) {
			defer wg.Done()
			tx := connection.Begin()
			if tx.Error != nil {
				errs <- tx.Error
				return
			}
			<-start
			if err := tx.Create(&txTestLog{Message: fmt.Sprintf("concurrent-%d", index), Level: index}).Error; err != nil {
				_ = tx.Rollback().Error
				errs <- err
				return
			}
			errs <- tx.Commit().Error
		}(index, connection)
	}
	close(start)
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	var count int
	require.NoError(t, db.Model(&txTestLog{}).Count(&count).Error)
	assert.Equal(t, 2, count)

	tx := db.Begin()
	require.NoError(t, tx.Error)
	var existing txTestLog
	require.NoError(t, db.Order("id ASC").First(&existing).Error)
	var locked txTestLog
	lockErr := tx.LogMode(false).Set("gorm:query_option", "FOR UPDATE").First(&locked, existing.ID).Error
	require.Error(t, lockErr, "XuGu accepted FOR UPDATE; update the documented capability boundary")
	assert.NotEqual(t, gorm.ErrRecordNotFound, lockErr, "FOR UPDATE must be tested against an existing row")
	assert.Contains(t, strings.ToLower(lockErr.Error()), "syntax", "expected a server syntax/capability error")
	require.NoError(t, tx.Rollback().Error)
}
