# xggorm 已知问题记录（GORM v1.9.10）

审查基准：分支 `v1.9.10-xugu`。

## 进行中

### 1. v1 方言初版

- 已从 `v1.25.12-xugu` 移植核心类型映射、虚谷元数据查询、`MERGE INTO` Upsert 辅助函数。
- GORM v2 专属 Migrator 高级 API（`ColumnTypes`、`RenameIndex` 等）尚未在 v1 中实现。
- 集成测试覆盖 Open/CRUD、MergeCreate、事务/SavePoint、HasTable/HasColumn/HasIndex、AutoMigrate 加列、ModifyColumn、DropColumn、索引增删。

### 2. Upsert 仅通过 MergeCreate

- GORM v1 无 `clause.OnConflict`，请使用 `xggorm.MergeCreate`。
- 批量 Upsert 超过 256 行需应用层分批。

## 自 v1.25.12 分支继承的虚谷语义

- 主键自增映射为 `identity`（非 MySQL `AUTO_INCREMENT`）
- `auto_random()` 标签映射为 `bigint identity`
- `SelectFromDummyTable` 返回 `FROM DUAL`
- 标识符使用反引号引用
