package blackbox

import (
	"os"
	"testing"

	_ "gitee.com/XuguDB/go-xugu-driver"
	_ "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	"github.com/jinzhu/gorm"
)

func TestPublishedModuleBlankImportRegistration(t *testing.T) {
	dsn := os.Getenv("XUGU_TEST_DSN")
	if dsn == "" {
		t.Fatal("XUGU_TEST_DSN is required for black-box tests")
	}

	db, err := gorm.Open("xugu", dsn)
	if err != nil {
		t.Fatalf("open registered xugu dialect: %v", err)
	}
	var one int
	if err := db.Raw("SELECT 1 FROM DUAL").Row().Scan(&one); err != nil {
		t.Fatalf("query Xugu through published module: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close registered xugu dialect: %v", err)
	}
}
