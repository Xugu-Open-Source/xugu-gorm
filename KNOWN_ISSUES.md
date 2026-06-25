# xggorm 已知问题记录（GORM v1.9.12）

审查基准：分支 `v1.9.12-xugu`（自 `v1.9.11-xugu` 升级）。

## 进行中

### 1. GORM v1 方言

- 已从 `v1.25.12-xugu` / `v1.9.10-xugu` 移植核心类型映射、虚谷元数据查询、`MERGE INTO` Upsert 辅助函数。
- GORM v2 专属 Migrator 高级 API（`ColumnTypes`、`RenameIndex` 等）在 v1 中不可用。
- 集成测试覆盖 Open/CRUD、MergeCreate、SavePoint、HasTable/HasColumn/HasIndex、AutoMigrate 加列、ModifyColumn、DropColumn、索引增删。

### 2. Upsert 仅通过 MergeCreate

- GORM v1 无 `clause.OnConflict`，请使用 `xggorm.MergeCreate`。
- 批量 Upsert 超过 256 行需应用层分批。

### 3. v1.9.11 → v1.9.12 差异

- `Dialect` 新增 `LastInsertIDOutputInterstitial`（MSSQL `OUTPUT` 路径）；虚谷返回空字符串，沿用驱动 `LastInsertId`。
- `LimitAndOffsetSQL` 签名改为 `(string, error)`，非法 limit/offset 会返回错误。
- 若 `go get` 后 `dialect: common`，请确认 blank import `xggorm` 且 `go.mod` 锁定 `v1.9.12-xugu` 分支。

## 自 v1.25.12 分支继承的虚谷语义

- 主键自增映射为 `identity`（非 MySQL `AUTO_INCREMENT`）
- `auto_random()` 标签映射为 `bigint identity`
- `SelectFromDummyTable` 返回 `FROM DUAL`
- 标识符使用反引号引用
