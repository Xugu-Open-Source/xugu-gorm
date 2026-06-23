# xugu-gorm

虚谷数据库的 [GORM v2](https://gorm.io) 方言包（`gorm.io/gorm`）。

## 模块与包

| 项目 | 路径/名称 |
|------|-----------|
| Go 模块 | `github.com/Xugu-Open-Source/xugu-gorm` |
| 方言包 | `xggorm`（目录 `xggorm/`） |
| SQL 驱动 | [go-xugu-driver](https://gitee.com/XuguDB/go-xugu-driver)（需单独引入） |

## 安装

按你项目使用的 **GORM 框架版本** 选择对应 tag（分支与 tag 一一对应，见 [TESTING.md](./TESTING.md)）：

```bash
# GORM v1.25.12（当前主分支 v1.25.12-xugu）
go get github.com/Xugu-Open-Source/xugu-gorm/xggorm@v1.25.12-xugu

# GORM v1.20.x（分支 v1.20.0-xugu）
go get github.com/Xugu-Open-Source/xugu-gorm/xggorm@v1.20.0-xugu

go get gitee.com/XuguDB/go-xugu-driver@latest
```

⚠️ 请勿对生产环境使用 `@latest` 或 `main`，除非你明确知道当前默认指向哪个 GORM 版本。

## 使用

```go
package main

import (
	"gorm.io/gorm"

	xggorm "github.com/Xugu-Open-Source/xugu-gorm/xggorm"
	_ "gitee.com/XuguDB/go-xugu-driver" // 注册 database/sql 驱动名 "xugu"
)

func main() {
	dsn := "IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
	db, err := gorm.Open(xggorm.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	// ...
}
```

说明：

- import 路径为 `github.com/Xugu-Open-Source/xugu-gorm/xggorm`，建议别名 `xggorm`，与包名一致。
- 本机 Linux 且 `IP=localhost` 时，驱动会自动尝试 UDS（`/tmp/.s.XGSQL.<port>`），不存在则回退 TCP。
- 依赖 GORM 版本见根目录 `go.mod`（当前 `gorm.io/gorm v1.25.12`）。

## 本地开发

```bash
git clone https://github.com/Xugu-Open-Source/xugu-gorm.git
cd xugu-gorm
go build ./...
```

## 测试

见 [TESTING.md](./TESTING.md)。快速命令：

```powershell
.\scripts\test-unit.ps1          # 单元测试
.\scripts\test-integration.ps1     # 公共集成（需 XUGU_TEST_DSN）
.\scripts\test-gorm125.ps1       # 公共 + GORM 1.25 专属
.\scripts\test-gorm120.ps1       # 公共 + GORM 1.20 骨架
```

## 已知问题

见 [KNOWN_ISSUES.md](./KNOWN_ISSUES.md)。
