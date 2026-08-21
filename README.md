# xugu-gorm

虚谷数据库的 [GORM v1](https://github.com/jinzhu/gorm) 方言包（`github.com/jinzhu/gorm v1.9.10`）。

> 本候选仅面向 **github.com/jinzhu/gorm v1.9.10**（GORM 第一代），不包含或声明 GORM v2 语义。

## 模块与包

| 项目 | 路径/名称 |
|------|-----------|
| Go 模块 | `github.com/Xugu-Open-Source/xugu-gorm` |
| 方言包 | `xggorm`（目录 `xggorm/`） |
| SQL 驱动 | [go-xugu-driver](https://gitee.com/XuguDB/go-xugu-driver)（需单独引入） |

## 安装

```bash
go get github.com/Xugu-Open-Source/xugu-gorm/xggorm@v1.9.10-xugu
go get gitee.com/XuguDB/go-xugu-driver@latest
```

## 使用

```go
package main

import (
	"os"

	_ "gitee.com/XuguDB/go-xugu-driver"
	"github.com/jinzhu/gorm"
	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
)

func main() {
	dsn := os.Getenv("XUGU_DSN")
	db, err := xggorm.Open(dsn)
	if err != nil {
		panic(err)
	}
	// ...
}
```

说明：

- blank import `xggorm` 会在 `init()` 中注册 `"xugu"` 方言，也可使用 `xggorm.Open(dsn)`。
- Upsert 请使用 `xggorm.MergeCreate`（GORM v1 无 `clause.OnConflict`）。
- 事务保存点：`xggorm.SavePoint` / `xggorm.RollbackTo`。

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
git checkout v1.9.10-xugu
go build ./...
go test ./xggorm/ -count=1 -v
```

## 测试

```powershell
# 单元测试
go test ./xggorm/ -count=1 -v

# 集成测试（需 XUGU_TEST_DSN）
$env:XUGU_TEST_DSN="<Xugu DSN>"
go test ./... -tags=integration -count=1 -v

# 黑盒消费者测试（候选必须是完整 commit SHA）
$env:XUGU_GORM_CANDIDATE_SHA="<full 40-character candidate SHA>"
.\scripts\test-blackbox.ps1
```

## 已知问题

见 [KNOWN_ISSUES.md](./KNOWN_ISSUES.md)。
