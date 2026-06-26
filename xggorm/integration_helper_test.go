//go:build integration

package xggorm

// 集成测试 build tag 说明见仓库根目录 TESTING.md。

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

func setupTable(t *testing.T, db *gorm.DB, model interface{}) {
	t.Helper()
	_ = db.Migrator().DropTable(model)
	require.NoError(t, db.AutoMigrate(model))
	t.Cleanup(func() { _ = db.Migrator().DropTable(model) })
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

type integrationProduct struct {
	ID    int64  `gorm:"primaryKey"`
	SKU   string `gorm:"size:32;uniqueIndex"`
	Stock int    `gorm:"not null"`
	Price float64
}

func (integrationProduct) TableName() string { return "xggorm_it_products" }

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

type integrationArticle struct {
	ID      int64   `gorm:"primaryKey;autoIncrement"`
	Title   string  `gorm:"size:128;index:idx_it_article_title"`
	Content string  `gorm:"size:512"`
	Views   int     `gorm:"not null"`
	Amount  float64 `gorm:"not null"`
}

func (integrationArticle) TableName() string { return "xggorm_it_articles" }

type integrationOrder struct {
	ID     int64  `gorm:"primaryKey;autoIncrement"`
	Code   string `gorm:"size:32;uniqueIndex"`
	Status string `gorm:"size:16;not null"`
}

func (integrationOrder) TableName() string { return "xggorm_it_orders" }

type integrationPendingConstraint struct {
	ID   int64  `gorm:"primaryKey;autoIncrement"`
	Code string `gorm:"size:32;uniqueIndex:idx_it_pending_code;not null"`
}

func (integrationPendingConstraint) TableName() string { return "xggorm_it_pending_constraint" }

func openTestDBWithConn(t *testing.T) *gorm.DB {
	t.Helper()
	conn, err := sql.Open("xugu", testDSN(t))
	require.NoError(t, err)
	db, err := gorm.Open(New(Config{Conn: conn}), &gorm.Config{})
	require.NoError(t, err)
	return db
}

type integrationLogV1 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128"`
}

func (integrationLogV1) TableName() string { return "xggorm_it_logs" }

type integrationLogV2 struct {
	ID      int64  `gorm:"primaryKey;autoIncrement"`
	Message string `gorm:"size:128"`
	Level   int    `gorm:"default:1"`
}

func (integrationLogV2) TableName() string { return "xggorm_it_logs" }

// integrationFullTypeUser for broader type coverage when DB is available.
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
