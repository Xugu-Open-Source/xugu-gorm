# xggorm 测试说明

本仓库通过 **Git 分支/tag** 区分 GORM 框架版本（见 README），测试通过 **build tag** 区分用例适用范围。

## 依赖版本

| 分支 / tag | `gorm.io/gorm` | 测试 tag |
|------------|----------------|----------|
| `v1.25.12-xugu` | v1.25.12 | 显式加 `gorm125` |
| `v1.20.0-xugu` | v1.20.x | 显式加 `gorm120` |

## Build Tag 约定

| Tag | 含义 |
|-----|------|
| *(无)* | 单元测试，不连库，与 GORM 次版本无关 |
| `integration` | 集成测试，需要环境变量 `XUGU_TEST_DSN` |
| `gorm125` | 仅 GORM v1.25.x 用例（Migrator 高级 API 等） |
| `gorm120` | 仅 GORM v1.20.x 用例（该分支实现就绪后扩充） |

### 文件分类

```
xggorm/
├── *_test.go                          # 单元测试（无 tag）
├── integration_helper_test.go         # integration — 公共 helper
├── integration_{connect,crud,...}_test.go   # integration — 两版共用
├── integration_migrator_common_test.go  # integration — 迁移主路径
├── integration_migrator_datatype_test.go    # integration — 方言类型 DDL/CRUD
├── integration_migrator_schema_test.go      # integration — Alter/Rename/Drop
├── integration_{dialector,upsert_extended,migrator_extended}_test.go
│                                      # integration + gorm125 — 仅 1.25
└── integration_gorm120_test.go        # integration + gorm120 — 仅 1.20
```

### Tag 表达式

| 分类 | build tag 行 |
|------|----------------|
| 公共集成 | `//go:build integration` |
| GORM 1.25 专属 | `//go:build integration && gorm125` |
| GORM 1.20 专属 | `//go:build integration && gorm120` |

未指定 `gorm120` / `gorm125` 时：

- `go test ./xggorm/` → **仅单元测试**
- `go test -tags=integration` → **单元测试 + 公共集成**（不含版本专属用例）

完整覆盖某 GORM 版本须显式传入对应 tag，例如 `-tags="integration,gorm125"`。

## 环境变量

```bash
# 必填（集成测试）
export XUGU_TEST_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
```

## 运行命令

### 脚本（推荐）

```powershell
# Windows
.\scripts\test-unit.ps1
.\scripts\test-integration.ps1   # 公共集成（不含版本专属）
.\scripts\test-gorm125.ps1
.\scripts\test-gorm120.ps1
.\scripts\test-all.ps1
```

```bash
# Linux / macOS
./scripts/test-unit.sh
./scripts/test-integration.sh
./scripts/test-gorm125.sh
./scripts/test-gorm120.sh
```

### 手动

```bash
# 单元测试
go test ./xggorm/ -count=1 -v

# 公共集成（两版共用，需 XUGU_TEST_DSN）
go test ./xggorm/ -tags=integration -count=1 -v

# 公共 + GORM 1.25 专属
go test ./xggorm/ -tags="integration,gorm125" -count=1 -v

# 公共 + GORM 1.20 专属
go test ./xggorm/ -tags="integration,gorm120" -count=1 -v
```

## 版本-用例矩阵

| 用例 | 单元 | 集成公共 | gorm125 | gorm120 |
|------|:----:|:--------:|:-------:|:-------:|
| DataTypeOf / MERGE SQL | ✅ | — | — | — |
| Open / Ping / CRUD | — | ✅ | — | — |
| Upsert (MERGE) | — | ✅ | — | — |
| 事务 / SavePoint | — | ✅ | — | — |
| Dialector Config / Conn | — | — | ✅ | — |
| Migrator 高级（DropIndex…） | — | — | ✅ | — |
| Upsert 扩展场景 | — | — | ✅ | — |
| 方言类型 DDL/CRUD | — | ✅ | — | — |
| Alter/Rename/Drop 索引约束 | — | ✅ | — | — |
| 1.20 冒烟 | — | — | — | 🔲 待扩充 |

## CI 矩阵建议

```yaml
strategy:
  matrix:
    include:
      - gorm_version: "v1.25.12"
        tags: "integration,gorm125"
      - gorm_version: "v1.20.12"
        tags: "integration,gorm120"
steps:
  - run: go get gorm.io/gorm@${{ matrix.gorm_version }}
  - run: go test ./xggorm/ -tags=${{ matrix.tags }} -count=1
    env:
      XUGU_TEST_DSN: ${{ secrets.XUGU_TEST_DSN }}
```

## 在 v1.20.0-xugu 分支上扩充测试

1. 将 `go.mod` 中 `gorm.io/gorm` 改为 `v1.20.12`
2. 修复编译后运行 `scripts/test-gorm120.ps1`
3. 在 `integration_gorm120_test.go` 及新文件中补充 `//go:build integration && gorm120` 用例
4. 能两版共用的逻辑放在 `//go:build integration` 公共文件中，避免重复
