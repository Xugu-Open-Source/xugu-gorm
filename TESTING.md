# xggorm 测试说明（v1.20.5-xugu）

本分支适配 `gorm.io/gorm v1.20.5`。

## Build Tag

| Tag | 含义 |
|-----|------|
| *(无)* | 单元测试，不连库 |
| `integration` | 集成测试，需环境变量 `XUGU_TEST_DSN` |

```bash
# 仅单元测试
go test ./xggorm/

# 集成测试（需虚谷库）
export XUGU_TEST_DSN="IP=192.168.2.216;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go test -tags=integration ./xggorm/ -v
```

## 测试文件

| 文件 | 说明 |
|------|------|
| `merge_test.go` | MERGE SQL 生成 |
| `dialector_test.go` | 方言基础 API |
| `datatype_test.go` | 类型映射 |
| `migrator_test.go` | Migrator 纯逻辑 |
| `integration_*_test.go` | 连库 CRUD / Upsert / 迁移 / 事务 |

## GORM v1.20.5 注意

- `ColumnTypes` 返回 `[]gorm.ColumnType`（`xuguColumnType` 实现）；元数据主要来自 `all_columns`，并合并驱动 `*sql.ColumnType`。
- 建表时列注释内联 `COMMENT '...'`；迁移改注释走 `COMMENT ON COLUMN`。
- `GetTables()` 等扩展方法需 `db.Migrator().(xggorm.Migrator)` 类型断言。
