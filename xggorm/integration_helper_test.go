//go:build integration

package xggorm

import (
	"database/sql"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"

	_ "gitee.com/XuguDB/go-xugu-driver"
)

func testDSN(t *testing.T) string {
	t.Helper()
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		t.Skip("skip integration test: set XUGU_TEST_DSN, e.g. IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138")
	}
	return dsn
}

func openTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(New(Config{
		DSN:                      testDSN(t),
		DisableDatetimePrecision: true,
	}), &gorm.Config{})
	require.NoError(t, err)
	return db
}

// openDefaultTestDB uses default dialector settings (no workarounds).
// Pending-fix tests should use this helper.
func openDefaultTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(Open(testDSN(t)), &gorm.Config{})
	require.NoError(t, err)
	return db
}

func setupTable(t *testing.T, db *gorm.DB, model interface{}) {
	t.Helper()
	_ = db.Migrator().DropTable(model)
	require.NoError(t, db.AutoMigrate(model))
	t.Cleanup(func() { _ = db.Migrator().DropTable(model) })
}

// setupPendingTable migrates with default dialector; fails until dialect DDL is fixed.
func setupPendingTable(t *testing.T, model interface{}) *gorm.DB {
	t.Helper()
	db := openDefaultTestDB(t)
	setupTable(t, db, model)
	return db
}

func uniqueSuffix() string {
	return fmt.Sprintf("%d", os.Getpid())
}

func xuguMigrator(t *testing.T, db *gorm.DB) Migrator {
	t.Helper()
	m, ok := db.Migrator().(Migrator)
	require.True(t, ok, "Migrator() should return xggorm.Migrator")
	return m
}

func xuguDialector(t *testing.T, db *gorm.DB) *Dialector {
	t.Helper()
	d, ok := db.Dialector.(*Dialector)
	require.True(t, ok)
	return d
}

// integrationUser exercises common column types in CRUD tests.
type integrationUser struct {
	ID     int64   `gorm:"primaryKey;autoIncrement"`
	Name   string  `gorm:"size:64;not null"`
	Email  string  `gorm:"size:128;uniqueIndex"`
	Age    int     `gorm:"not null"`
	Active bool    `gorm:"not null"`
	Score  float64 `gorm:"not null"`
	Remark string  `gorm:"size:256"`
}

func (integrationUser) TableName() string { return "xggorm_it_users" }

// integrationProduct is used for upsert (MERGE INTO) tests.
type integrationProduct struct {
	ID    int64  `gorm:"primaryKey"`
	SKU   string `gorm:"size:32;uniqueIndex"`
	Stock int    `gorm:"not null"`
	Price float64
}

func (integrationProduct) TableName() string { return "xggorm_it_products" }

// integrationLog is a minimal model for migrator-only tests.
type integrationLog struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:256;comment:log message"`
	Level   int    `gorm:"default:1"`
}

func (integrationLog) TableName() string { return "xggorm_it_logs" }

type integrationCatalog struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"size:64;not null"`
}

func (integrationCatalog) TableName() string { return "xggorm_it_catalog" }

type integrationInventory struct {
	ID    int64 `gorm:"primaryKey;autoIncrement"`
	CatID int64 `gorm:"not null"`
	Stock int   `gorm:"not null"`
}

func (integrationInventory) TableName() string { return "xggorm_it_inventory" }

// --- dialect datatype / schema test models ---

// integrationFullTypeUser combines column types that currently break AutoMigrate DDL.
type integrationFullTypeUser struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	Name      string    `gorm:"size:64;not null;index"`
	Email     string    `gorm:"size:128;uniqueIndex"`
	Age       int       `gorm:"default:18"`
	Active    bool      `gorm:"default:true"`
	Score     float64   `gorm:"type:numeric(10,2)"`
	Bio       []byte    `gorm:"size:256"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (integrationFullTypeUser) TableName() string { return "xggorm_it_full_types" }

type integrationPendingDatetime struct {
	ID        int64     `gorm:"primaryKey;autoIncrement"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
	UpdatedAt time.Time `gorm:"autoUpdateTime"`
}

func (integrationPendingDatetime) TableName() string { return "xggorm_it_pending_datetime" }

type integrationPendingNumeric struct {
	ID    int64   `gorm:"primaryKey;autoIncrement"`
	Score float64 `gorm:"type:numeric(10,2)"`
}

func (integrationPendingNumeric) TableName() string { return "xggorm_it_pending_numeric" }

type integrationPendingVarbinary struct {
	ID  int64  `gorm:"primaryKey;autoIncrement"`
	Bio []byte `gorm:"size:256"`
}

func (integrationPendingVarbinary) TableName() string { return "xggorm_it_pending_varbinary" }

type integrationPendingDefaults struct {
	ID     int64 `gorm:"primaryKey;autoIncrement"`
	Age    int   `gorm:"default:18"`
	Active bool  `gorm:"default:true"`
}

func (integrationPendingDefaults) TableName() string { return "xggorm_it_pending_defaults" }

type integrationPendingBlob struct {
	ID     int64  `gorm:"primaryKey;autoIncrement"`
	Small  []byte `gorm:"size:256"`
	Medium []byte `gorm:"size:70000"`
	Large  []byte
}

func (integrationPendingBlob) TableName() string { return "xggorm_it_pending_blob" }

type integrationPendingComment struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128;comment:integration comment"`
}

func (integrationPendingComment) TableName() string { return "xggorm_it_pending_comment" }

type integrationPendingCommentEscaped struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128;comment:O'Reilly integration"`
}

func (integrationPendingCommentEscaped) TableName() string { return "xggorm_it_pending_comment_esc" }

type integrationPendingConstraint struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"size:32;uniqueIndex:idx_it_pending_code;not null"`
}

func (integrationPendingConstraint) TableName() string { return "xggorm_it_pending_constraint" }

type integrationUniquePath struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"size:32;uniqueIndex:uk_unique_path;not null"`
}

func (integrationUniquePath) TableName() string { return "xggorm_it_unique_path" }

// integrationArticle for index/query clause tests.
type integrationArticle struct {
	ID      int64   `gorm:"primaryKey;autoIncrement"`
	Title   string  `gorm:"size:128;index:idx_it_article_title"`
	Content string  `gorm:"size:512"`
	Views   int     `gorm:"not null"`
	Amount  float64 `gorm:"not null"`
}

func (integrationArticle) TableName() string { return "xggorm_it_articles" }

// integrationOrder for Save/FirstOrCreate tests.
type integrationOrder struct {
	ID     int64  `gorm:"primaryKey;autoIncrement"`
	Code   string `gorm:"size:32;uniqueIndex"`
	Status string `gorm:"size:16;not null"`
}

func (integrationOrder) TableName() string { return "xggorm_it_orders" }

// integrationDefaultString exercises DefaultStringSize in Config.
type integrationDefaultString struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"uniqueIndex"`
}

func (integrationDefaultString) TableName() string { return "xggorm_it_default_str" }

type integrationPendingIntSizes struct {
	ID        int64 `gorm:"primaryKey;autoIncrement"`
	TinyCol   int8  `gorm:"type:tinyint"`
	SmallCol  int16 `gorm:"type:smallint"`
	MediumCol int32 `gorm:"type:mediumint"`
	IntCol    int32
	BigCol    int64
}

func (integrationPendingIntSizes) TableName() string { return "xggorm_it_pending_int_sizes" }

type integrationPendingAutoRandom struct {
	ID   int64  `gorm:"primaryKey;default:auto_random()"`
	Name string `gorm:"size:32"`
}

func (integrationPendingAutoRandom) TableName() string { return "xggorm_it_pending_auto_random" }

type integrationPendingClob struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Body string `gorm:"size:70000"`
}

func (integrationPendingClob) TableName() string { return "xggorm_it_pending_clob" }

type integrationPendingFloatTypes struct {
	ID      int64   `gorm:"primaryKey;autoIncrement"`
	F32     float32 `gorm:"type:float"`
	F64     float64
	Numeric float64 `gorm:"type:numeric(12,4);precision:12;scale:4"`
}

func (integrationPendingFloatTypes) TableName() string { return "xggorm_it_pending_float" }

type integrationPendingIdentitySeed struct {
	ID   int64  `gorm:"primaryKey;AUTO_INCREMENT:100"`
	Name string `gorm:"size:32"`
}

func (integrationPendingIdentitySeed) TableName() string { return "xggorm_it_pending_identity" }

type integrationPendingMsgV1 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:64"`
}

func (integrationPendingMsgV1) TableName() string { return "xggorm_it_pending_msg" }

type integrationPendingMsgV2 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128"`
}

func (integrationPendingMsgV2) TableName() string { return "xggorm_it_pending_msg" }

type integrationPendingRename struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Name string `gorm:"size:64;index:idx_it_pending_rename_name"`
}

func (integrationPendingRename) TableName() string { return "xggorm_it_pending_rename" }

// openTestDBWithConn opens via injected sql.DB (exercises Config.Conn path).
func openTestDBWithConn(t *testing.T) *gorm.DB {
	t.Helper()
	conn, err := sql.Open("xugu", testDSN(t))
	require.NoError(t, err)
	db, err := gorm.Open(New(Config{Conn: conn}), &gorm.Config{})
	require.NoError(t, err)
	return db
}

// openTestDBWithStringSize opens with DefaultStringSize config.
func openTestDBWithStringSize(t *testing.T, size uint) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(New(Config{
		DSN:               testDSN(t),
		DefaultStringSize: size,
	}), &gorm.Config{})
	require.NoError(t, err)
	return db
}
