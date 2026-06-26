# xugu-gorm

虚谷数据库 GORM 方言，分支 `v1.20.0-xugu` 适配 **GORM v1.20.0**（`gorm.io/gorm v1.20.0`）。

## 使用

```go
import (
    "gorm.io/gorm"
    _ "gitee.com/XuguDB/go-xugu-driver"

    xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
)

db, err := gorm.Open(xggorm.Open(dsn), &gorm.Config{})
// 或注入已有连接 / 自定义配置：
// db, err := gorm.Open(xggorm.New(xggorm.Config{DSN: dsn}), &gorm.Config{})
```

Upsert 使用 `clause.OnConflict`，方言内部转换为 `MERGE INTO`。

### 扩展 API

以下方法不在 `gorm.Migrator` 接口上，需类型断言：

```go
m := db.Migrator().(xggorm.Migrator)
tables, err := m.GetTables()
```

## 测试

```bash
go test ./xggorm/                              # 单元测试
go test -tags=integration ./xggorm/ -v          # 集成测试（需 XUGU_TEST_DSN）
```

详见 [TESTING.md](TESTING.md)。
