//go:build integration

package xggorm

import (
	"testing"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/require"
)

// mergeTestProduct is used for MERGE INTO upsert integration tests.
type mergeTestProduct struct {
	ID    uint    `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	SKU   string  `gorm:"column:sku;size:64;unique_index"`
	Stock int     `gorm:"column:stock"`
	Price float64 `gorm:"column:price"`
}

func (mergeTestProduct) TableName() string {
	return "xggorm_v1910_products"
}

// txTestLog is used for transaction / savepoint integration tests.
type txTestLog struct {
	ID      uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Message string `gorm:"column:message;size:128"`
	Level   int    `gorm:"column:level"`
}

func (txTestLog) TableName() string {
	return "xggorm_v1910_tx_logs"
}

// schemaProbeModel is used for HasTable / HasColumn integration tests.
type schemaProbeModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Name string `gorm:"column:name;size:32"`
	Code string `gorm:"column:code;size:16"`
}

func (schemaProbeModel) TableName() string {
	return "xggorm_v1910_schema_probe"
}

// migrateBaseModel is the initial shape for additive AutoMigrate tests.
type migrateBaseModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Code string `gorm:"column:code;size:32"`
}

func (migrateBaseModel) TableName() string {
	return "xggorm_v1910_migrate"
}

// migrateExtendedModel adds a column for AutoMigrate add-column tests.
type migrateExtendedModel struct {
	ID     uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Code   string `gorm:"column:code;size:32"`
	Remark string `gorm:"column:remark;size:128"`
}

func (migrateExtendedModel) TableName() string {
	return "xggorm_v1910_migrate"
}

// modifyColumnModel is used for ModifyColumn integration tests.
type modifyColumnModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Note string `gorm:"column:note;size:32"`
}

func (modifyColumnModel) TableName() string {
	return "xggorm_v1910_modify_col"
}

// indexProbeModel is used for index migration integration tests.
type indexProbeModel struct {
	ID    uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Email string `gorm:"column:email;size:64"`
}

func (indexProbeModel) TableName() string {
	return "xggorm_v1910_index_probe"
}

func setupTable(t *testing.T, db *gorm.DB, model interface{}) {
	t.Helper()
	require.NoError(t, db.DropTableIfExists(model).Error)
	require.NoError(t, db.AutoMigrate(model).Error)
	t.Cleanup(func() {
		_ = db.DropTableIfExists(model).Error
	})
}
