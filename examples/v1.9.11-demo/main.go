package main

import (
	"fmt"
	"os"

	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	_ "gitee.com/XuguDB/go-xugu-driver"
)

func main() {
	dsn := os.Getenv("XUGU_DSN")
	if dsn == "" {
		dsn = "IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
	}

	db, err := xggorm.Open(dsn)
	if err != nil {
		fmt.Printf("open failed: %v\n", err)
		os.Exit(1)
	}
	defer db.Close()

	fmt.Printf("dialect: %s\n", db.Dialect().GetName())
	fmt.Printf("database: %s\n", db.Dialect().CurrentDatabase())

	type DemoLog struct {
		ID      uint   `gorm:"primary_key;AUTO_INCREMENT"`
		Message string `gorm:"size:128"`
	}

	if err := db.AutoMigrate(&DemoLog{}).Error; err != nil {
		fmt.Printf("migrate failed: %v\n", err)
		os.Exit(1)
	}

	row := DemoLog{Message: "hello from v1.9.11-xugu demo"}
	if err := db.Create(&row).Error; err != nil {
		fmt.Printf("create failed: %v\n", err)
		os.Exit(1)
	}

	var found DemoLog
	if err := db.First(&found, row.ID).Error; err != nil {
		fmt.Printf("read failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("created id=%d message=%q\n", found.ID, found.Message)

	_ = db.DropTableIfExists(&DemoLog{})
	fmt.Println("demo ok")
}
