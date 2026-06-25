# xugu-gorm

虚谷数据库的 [GORM v1](https://github.com/jinzhu/gorm) 方言包（`github.com/jinzhu/gorm v1.9.11`）。

> 本分支 `v1.9.11-xugu` 面向 **jinzhu/gorm**（GORM 第一代）。  
> GORM v2（`gorm.io/gorm`）请使用分支 `v1.25.12-xugu`。

## 模块与包

| 项目 | 路径/名称 |
|------|-----------|
| Go 模块 | `github.com/Xugu-Open-Source/xugu-gorm` |
| 方言包 | `xggorm`（目录 `xggorm/`） |
| SQL 驱动 | [go-xugu-driver](https://gitee.com/XuguDB/go-xugu-driver)（需单独引入） |

## 安装

```bash
go get github.com/Xugu-Open-Source/xugu-gorm/xggorm@v1.9.11-xugu
go get gitee.com/XuguDB/go-xugu-driver@v1.0.12
```

## 使用

```go
package main

import (
	"github.com/jinzhu/gorm"
	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	_ "gitee.com/XuguDB/go-xugu-driver"
)

func main() {
	dsn := "IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
	db, err := xggorm.Open(dsn)
	if err != nil {
		panic(err)
	}
	// dialect 应为 xugu，不能是 common
	_ = db.Dialect().GetName()
}
```

说明：

- blank import `xggorm` 会在 `init()` 中注册 `"xugu"` 方言，也可使用 `xggorm.Open(dsn)`。
- Upsert 请使用 `xggorm.MergeCreate`（GORM v1 无 `clause.OnConflict`）。
- 事务保存点：`xggorm.SavePoint` / `xggorm.RollbackTo`。
- 查数据库列是否存在请用 `db.Dialect().HasColumn(table, col)`，不要用 `scope.HasColumn`（v1 只查结构体字段）。

### Upsert 示例

```go
err := xggorm.MergeCreate(db, &product, xggorm.MergeOptions{
	ConflictColumns: []string{"sku"},
	UpdateColumns:   []string{"stock", "price"},
})
```

## 本地开发

```bash
git clone https://github.com/Xugu-Open-Source/xugu-gorm.git
cd xugu-gorm
git checkout v1.9.11-xugu
go build ./...
go test ./xggorm/ -count=1 -v
```

## 测试

```powershell
# 单元测试
go test ./xggorm/ -count=1 -v

# 集成测试（需 XUGU_TEST_DSN）
$env:XUGU_TEST_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go test ./xggorm/ -tags=integration -count=1 -v
go test ./xggorm/ -tags="integration,gorm1911" -count=1 -v
```

详见 [TESTING.md](./TESTING.md)。

## 示例

见 [examples/v1.9.11-demo](./examples/v1.9.11-demo/)。

## 已知问题

见 [KNOWN_ISSUES.md](./KNOWN_ISSUES.md)。
