# GORM v1.9.10 + xggorm 演示

## 依赖版本（go.mod 固定）

- `github.com/jinzhu/gorm v1.9.10`
- `github.com/Xugu-Open-Source/xugu-gorm v1.9.10-xugu`
- `gitee.com/XuguDB/go-xugu-driver v1.0.12`

## 运行

```bash
export XUGU_DSN="IP=192.168.2.216;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go mod tidy
go run .
```

演示内容：AutoMigrate 建表、Create、First/Find、Update/Save、Delete。
