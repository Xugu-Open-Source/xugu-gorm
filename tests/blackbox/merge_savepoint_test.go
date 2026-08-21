package blackbox

import (
	"fmt"
	"os"
	"testing"

	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	"github.com/jinzhu/gorm"
)

type blackBoxProduct struct {
	ID    uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	SKU   string `gorm:"column:sku;size:64;unique_index"`
	Stock int    `gorm:"column:stock"`
}

func (blackBoxProduct) TableName() string {
	return blackBoxTable("products")
}

type blackBoxSavepointLog struct {
	ID      uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Message string `gorm:"column:message;size:64"`
}

func (blackBoxSavepointLog) TableName() string {
	return blackBoxTable("savepoints")
}

func blackBoxTable(suffix string) string {
	return fmt.Sprintf("%s_%s", blackBoxTablePrefix, suffix)
}

func openBlackBoxDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		t.Fatal("XUGU_TEST_DSN is required for black-box tests")
	}

	db, err := xggorm.Open(dsn)
	if err != nil {
		t.Fatalf("open xggorm public helper: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close Xugu database: %v", err)
		}
	})
	return db
}

func setupBlackBoxTable(t *testing.T, db *gorm.DB, model interface{}) {
	t.Helper()
	t.Cleanup(func() {
		if err := db.DropTableIfExists(model).Error; err != nil {
			t.Errorf("clean up black-box table: %v", err)
		}
	})
	if err := db.DropTableIfExists(model).Error; err != nil {
		t.Fatalf("drop existing black-box table: %v", err)
	}
	if err := db.AutoMigrate(model).Error; err != nil {
		t.Fatalf("migrate black-box table: %v", err)
	}
}

func TestPublishedModuleMergeCreateUpdate(t *testing.T) {
	db := openBlackBoxDB(t)
	setupBlackBoxTable(t, db, &blackBoxProduct{})

	seed := blackBoxProduct{SKU: "blackbox-upsert", Stock: 1}
	if err := db.Create(&seed).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if err := xggorm.MergeCreate(db, &blackBoxProduct{SKU: seed.SKU, Stock: 2}, xggorm.MergeOptions{
		ConflictColumns: []string{"sku"},
		UpdateColumns:   []string{"stock"},
	}); err != nil {
		t.Fatalf("upsert product with MergeCreate: %v", err)
	}

	var found blackBoxProduct
	if err := db.Where("sku = ?", seed.SKU).First(&found).Error; err != nil {
		t.Fatalf("query merged product: %v", err)
	}
	if found.ID != seed.ID || found.Stock != 2 {
		t.Fatalf("unexpected merged product: got ID=%d stock=%d, want ID=%d stock=2", found.ID, found.Stock, seed.ID)
	}
}

func TestPublishedModuleSavePointRollbackTo(t *testing.T) {
	db := openBlackBoxDB(t)
	setupBlackBoxTable(t, db, &blackBoxSavepointLog{})

	tx := db.Begin()
	if tx.Error != nil {
		t.Fatalf("begin transaction: %v", tx.Error)
	}
	if err := tx.Create(&blackBoxSavepointLog{Message: "kept"}).Error; err != nil {
		t.Fatalf("create row before savepoint: %v", err)
	}
	if err := xggorm.SavePoint(tx, "blackbox_sp"); err != nil {
		t.Fatalf("create savepoint: %v", err)
	}
	if err := tx.Create(&blackBoxSavepointLog{Message: "discarded"}).Error; err != nil {
		t.Fatalf("create row after savepoint: %v", err)
	}
	if err := xggorm.RollbackTo(tx, "blackbox_sp"); err != nil {
		t.Fatalf("rollback to savepoint: %v", err)
	}
	if err := tx.Commit().Error; err != nil {
		t.Fatalf("commit transaction: %v", err)
	}

	var kept, discarded int
	if err := db.Model(&blackBoxSavepointLog{}).Where("message = ?", "kept").Count(&kept).Error; err != nil {
		t.Fatalf("count kept rows: %v", err)
	}
	if err := db.Model(&blackBoxSavepointLog{}).Where("message = ?", "discarded").Count(&discarded).Error; err != nil {
		t.Fatalf("count discarded rows: %v", err)
	}
	if kept != 1 || discarded != 0 {
		t.Fatalf("unexpected savepoint rows: kept=%d discarded=%d, want kept=1 discarded=0", kept, discarded)
	}
}
