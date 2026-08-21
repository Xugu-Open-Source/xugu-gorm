//go:build integration

package xggorm

import (
	"testing"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/stretchr/testify/require"
)

var integrationTablePrefix string

func integrationTable(suffix string) string {
	return integrationTablePrefix + "_" + suffix
}

// mergeTestProduct is used for MERGE INTO upsert integration tests.
type mergeTestProduct struct {
	ID    uint    `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	SKU   string  `gorm:"column:sku;size:64;unique_index"`
	Stock int     `gorm:"column:stock"`
	Price float64 `gorm:"column:price"`
}

func (mergeTestProduct) TableName() string {
	return integrationTable("products")
}

// txTestLog is used for transaction / savepoint integration tests.
type txTestLog struct {
	ID      uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Message string `gorm:"column:message;size:128"`
	Level   int    `gorm:"column:level"`
}

func (txTestLog) TableName() string {
	return integrationTable("tx_logs")
}

// schemaProbeModel is used for HasTable / HasColumn integration tests.
type schemaProbeModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Name string `gorm:"column:name;size:32"`
	Code string `gorm:"column:code;size:16"`
}

func (schemaProbeModel) TableName() string {
	return integrationTable("schema_probe")
}

// migrateBaseModel is the initial shape for additive AutoMigrate tests.
type migrateBaseModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Code string `gorm:"column:code;size:32"`
}

func (migrateBaseModel) TableName() string {
	return integrationTable("migrate")
}

// migrateExtendedModel adds a column for AutoMigrate add-column tests.
type migrateExtendedModel struct {
	ID     uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Code   string `gorm:"column:code;size:32"`
	Remark string `gorm:"column:remark;size:128"`
}

func (migrateExtendedModel) TableName() string {
	return integrationTable("migrate")
}

// modifyColumnModel is used for ModifyColumn integration tests.
type modifyColumnModel struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Note string `gorm:"column:note;size:32"`
}

func (modifyColumnModel) TableName() string {
	return integrationTable("modify_col")
}

// indexProbeModel is used for index migration integration tests.
type indexProbeModel struct {
	ID    uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Email string `gorm:"column:email;size:64"`
}

func (indexProbeModel) TableName() string {
	return integrationTable("index_probe")
}

type crudTestLog struct {
	ID      uint   `gorm:"primary_key;AUTO_INCREMENT"`
	Message string `gorm:"size:128"`
	Level   int
}

type QueryTestUser struct {
	ID        uint             `gorm:"primary_key;AUTO_INCREMENT"`
	Name      string           `gorm:"size:64;index"`
	Active    bool             `gorm:"column:active"`
	DeletedAt *time.Time       `gorm:"index"`
	Orders    []QueryTestOrder `gorm:"foreignkey:UserID"`
}

func (QueryTestUser) TableName() string {
	return integrationTable("query_users")
}

type QueryTestOrder struct {
	ID     uint    `gorm:"primary_key;AUTO_INCREMENT"`
	UserID uint    `gorm:"column:user_id;index"`
	Amount float64 `gorm:"column:amount"`
}

func (QueryTestOrder) TableName() string {
	return integrationTable("query_orders")
}

type typeRoundTripModel struct {
	ID       uint      `gorm:"primary_key;AUTO_INCREMENT"`
	Enabled  bool      `gorm:"column:enabled"`
	Count    int64     `gorm:"column:count"`
	Score    float64   `gorm:"column:score"`
	Payload  []byte    `gorm:"column:payload"`
	Occurred time.Time `gorm:"column:occurred"`
}

func (typeRoundTripModel) TableName() string {
	return integrationTable("type_round_trip")
}

type nullableRoundTripModel struct {
	ID            uint       `gorm:"primary_key;AUTO_INCREMENT"`
	OptionalName  *string    `gorm:"column:optional_name;size:64"`
	OptionalCount *int64     `gorm:"column:optional_count"`
	OptionalAt    *time.Time `gorm:"column:optional_at"`
}

func (nullableRoundTripModel) TableName() string {
	return integrationTable("nullable_round_trip")
}

type mergeMultiKeyProduct struct {
	ID     uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	SKU    string `gorm:"column:sku;size:32"`
	Region string `gorm:"column:region;size:16"`
	Stock  int    `gorm:"column:stock"`
}

func (mergeMultiKeyProduct) TableName() string {
	return integrationTable("merge_multi_key")
}

func (crudTestLog) TableName() string {
	return integrationTable("crud_logs")
}

func setupTable(t *testing.T, db *gorm.DB, model interface{}) {
	t.Helper()
	t.Cleanup(func() {
		_ = db.DropTableIfExists(model).Error
	})
	require.NoError(t, db.DropTableIfExists(model).Error)
	require.NoError(t, db.AutoMigrate(model).Error)
}
