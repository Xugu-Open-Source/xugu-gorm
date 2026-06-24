# xggorm 已知问题记录

审查基准：分支 `v1.25.12-xugu`，最后更新 2026-06。

状态说明：**✅ Resolved** 已修复并有测试覆盖。

---

## ✅ 已修复 (Resolved)

### 1. `HasConstraint` SQL 占位符与参数不匹配

- 补全第二个 `currentDatabase` 参数；唯一索引场景回退 `HasIndex`。

### 2. `CurrentDatabase()` SQL

- 虚谷支持 `select current_database`，集成测试可正确返回库名。

### 3. `HasIndex` `table_id` 子查询

- 对齐 `HasColumn`，`table_id` 子查询增加 `db_id` 限定。

### 4. `AlterColumnComment` SQL 拼接不安全

- 表/列参数化；`SCONST` 经 `quoteSQLStringLiteral` 转义。

### 5. MERGE Upsert 边界场景

- `DoNothing`、多行、主键冲突、批量上限（`maxMergeBatchRows=256`）已有测试。
- `createWithMerge` 在 `LastInsertId` 可用时回填自增主键（`applyLastInsertID`）。

### 6. 残留 MySQL/TiDB 语法与类型

- `DropConstraint` / `DropIndex`、blob/`mediumint` 归一化、`auto_random` → `identity`。

### 7. `FullDataTypeOf` 自定义实现

- 恢复虚谷方言版：拼接 `NOT NULL`、`UNIQUE`、`DEFAULT`（bool 特化）、`COMMENT`。

### 8. `typeAliasMap` 拼写错误

- `boolen` → `boolean`。

### 9. `ColumnTypes` 元数据

- 完全基于 `all_columns`；精确约束关联；`is_serial` → `AutoIncrement`；`safeColumnType` 防 panic。

### 10. `CurrentSchema` 修改 `m.DB` 副作用

- 移除 `m.DB = m.DB.Table(table)`，仅解析 schema/table 名称。

### 11. 无测试

- 完整单元/集成/gorm125/gorm120 测试体系，见 `TESTING.md`。

### 12. 死代码与未使用配置

- 移除 `localTimeInterface`。
- `Initialize` 探测 `ServerVersion`（`select version()`）并用 `checkVersion` 做最低版本告警。
- `DontSupportRenameIndex` / `DontSupportRenameColumn` 在 `RenameIndex` / `RenameColumn` 中生效。

### 13. `identity` 从 struct tag 解析

- 新增 `identitySeed()`：优先 `TagSettings["AUTO_INCREMENT"]`，回退解析 `AUTO_INCREMENT:` tag。

### 14. `GetIndexes` 整段注释

- 基于 `all_indexes`（`index_name` / `is_primary` / `is_unique` / `keys`）实现；`parseIndexKeys` 解析列名。

---

## 建议后续增强（非阻塞）

1. 探测虚谷 `RETURNING` 支持后启用 `withReturning` 回调
2. MERGE 超大批量自动分批（当前超限返回明确错误）
3. `GetIndexes` 覆盖复合索引多列 KEYS 格式的更多边界场景
