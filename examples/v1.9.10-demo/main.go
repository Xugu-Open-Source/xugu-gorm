package main

import (
	"fmt"
	"log"
	"os"

	"github.com/jinzhu/gorm"
	_ "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	_ "gitee.com/XuguDB/go-xugu-driver"
)

// DemoUser 演示用表，固定表名避免与其他测试冲突。
type DemoUser struct {
	ID   uint   `gorm:"column:id;primary_key;AUTO_INCREMENT"`
	Name string `gorm:"column:name;size:64;not null"`
	Age  int    `gorm:"column:age"`
}

func (DemoUser) TableName() string {
	return "xggorm_demo_users"
}

func main() {
	dsn := os.Getenv("XUGU_DSN")
	if dsn == "" {
		dsn = "IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
	}

	db, err := gorm.Open("xugu", dsn)
	if err != nil {
		log.Fatalf("open: %v", err)
	}
	defer db.Close()

	if db.Dialect().GetName() != "xugu" {
		log.Fatalf("dialect=%q, want xugu (check blank import of xggorm)", db.Dialect().GetName())
	}
	fmt.Println("dialect:", db.Dialect().GetName())

	if err := migrate(db); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	if err := runCRUD(db); err != nil {
		log.Fatalf("crud: %v", err)
	}
}

func migrate(db *gorm.DB) error {
	fmt.Println("\n==> AutoMigrate (create table if not exists)")
	if err := db.DropTableIfExists(&DemoUser{}).Error; err != nil {
		return err
	}
	if err := db.AutoMigrate(&DemoUser{}).Error; err != nil {
		return err
	}
	if !db.HasTable(&DemoUser{}) {
		return fmt.Errorf("table %s not found after migrate", (&DemoUser{}).TableName())
	}
	fmt.Println("table ready:", (&DemoUser{}).TableName())
	return nil
}

func runCRUD(db *gorm.DB) error {
	fmt.Println("\n==> Create")
	alice := DemoUser{Name: "alice", Age: 20}
	bob := DemoUser{Name: "bob", Age: 25}
	if err := db.Create(&alice).Error; err != nil {
		return fmt.Errorf("create alice: %w", err)
	}
	if err := db.Create(&bob).Error; err != nil {
		return fmt.Errorf("create bob: %w", err)
	}
	fmt.Printf("created: id=%d name=%s age=%d\n", alice.ID, alice.Name, alice.Age)
	fmt.Printf("created: id=%d name=%s age=%d\n", bob.ID, bob.Name, bob.Age)

	fmt.Println("\n==> Read (First / Find)")
	var one DemoUser
	if err := db.First(&one, alice.ID).Error; err != nil {
		return fmt.Errorf("first: %w", err)
	}
	fmt.Printf("first: id=%d name=%s age=%d\n", one.ID, one.Name, one.Age)

	var adults []DemoUser
	if err := db.Where("age >= ?", 21).Order("id asc").Find(&adults).Error; err != nil {
		return fmt.Errorf("find: %w", err)
	}
	fmt.Printf("where age>=21: count=%d\n", len(adults))
	for _, u := range adults {
		fmt.Printf("  - id=%d name=%s age=%d\n", u.ID, u.Name, u.Age)
	}

	fmt.Println("\n==> Update")
	if err := db.Model(&alice).Update("age", 22).Error; err != nil {
		return fmt.Errorf("update: %w", err)
	}
	if err := db.First(&alice, alice.ID).Error; err != nil {
		return err
	}
	fmt.Printf("after update: id=%d name=%s age=%d\n", alice.ID, alice.Name, alice.Age)

	alice.Name = "alice-renamed"
	if err := db.Save(&alice).Error; err != nil {
		return fmt.Errorf("save: %w", err)
	}
	fmt.Printf("after save: id=%d name=%s age=%d\n", alice.ID, alice.Name, alice.Age)

	fmt.Println("\n==> Delete")
	if err := db.Delete(&bob).Error; err != nil {
		return fmt.Errorf("delete bob: %w", err)
	}
	var count int
	if err := db.Model(&DemoUser{}).Count(&count).Error; err != nil {
		return err
	}
	fmt.Printf("remaining rows: %d\n", count)

	fmt.Println("\n==> Delete (Where)")
	if err := db.Where("id = ?", alice.ID).Delete(&DemoUser{}).Error; err != nil {
		return fmt.Errorf("delete alice: %w", err)
	}
	if err := db.Model(&DemoUser{}).Count(&count).Error; err != nil {
		return err
	}
	fmt.Printf("remaining rows after cleanup: %d\n", count)

	return nil
}
