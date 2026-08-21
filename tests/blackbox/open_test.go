package blackbox

import (
	"os"
	"testing"

	_ "gitee.com/XuguDB/go-xugu-driver"
	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
)

func TestPublishedModuleOpen(t *testing.T) {
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		t.Fatal("XUGU_TEST_DSN is required for black-box tests")
	}

	db, err := xggorm.Open(dsn)
	if err != nil {
		t.Fatalf("open xggorm public helper: %v", err)
	}
	defer db.Close()
	if db.Dialect().GetName() != "xugu" {
		t.Fatalf("unexpected dialect: %s", db.Dialect().GetName())
	}
	var one int
	if err := db.Raw("SELECT 1 FROM DUAL").Row().Scan(&one); err != nil {
		t.Fatalf("query Xugu through published module: %v", err)
	}
}
