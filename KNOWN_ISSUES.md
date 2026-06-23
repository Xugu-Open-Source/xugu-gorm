# xggorm 已知问题记录

审查基准：分支 `v1.20.0-xugu`（MERGE Upsert 版），审查日期 2026-06。

## P0 — 会导致功能错误或运行时失败

### 1. `HasConstraint` SQL 占位符与参数不匹配

- **文件**：`xggorm/migrator.go`
- **现象**：SQL 含 4 个 `?`，仅传入 `currentDatabase, table, name` 三个参数；内层 `all_databases` 子查询缺少第二个库名参数。
- **影响**：约束存在性判断失败或结果不可靠。
- **参考**：`HasColumn` 已正确传入两次 `currentDatabase`。

### 2. `CurrentDatabase()` SQL 可能不正确

- **文件**：`xggorm/migrator.go`
- **现象**：使用 `select current_database`，未使用函数调用形式（如 `current_database()`）。
- **影响**：`GetTables`、`HasTable`、`HasColumn` 等依赖库名的迁移逻辑可能全部异常。

## P1 — 重要功能缺陷

### 3. `HasIndex` 未按 database 限定表

- **文件**：`xggorm/migrator.go`
- **现象**：`table_id` 子查询仅按 `table_name` 查找，未关联 `db_id`。
- **影响**：多库同名表时索引判断可能错误。

### 4. `AlterColumnComment` SQL 拼接不安全

- **文件**：`xggorm/migrator.go`
- **现象**：`fmt.Sprintf` 将注释直接拼入 SQL；`?` 占位与手动拼接混用。
- **影响**：注释含单引号时 SQL 失败；存在注入风险。

### 5. MERGE Upsert 边界场景未覆盖

- **文件**：`xggorm/xugu.go`
- **现象**：`OnConflict DoNothing` 无 `WHEN MATCHED` 子句；未处理 RETURNING/主键回填；大批量 `UNION ALL` 可能 SQL 过长。
- **影响**：部分 Upsert 语义与 GORM 预期不一致。

## P2 — 方言/迁移与虚谷兼容性

### 6. 残留 MySQL/TiDB 语法与类型

- `DropConstraint`：`DROP FOREIGN KEY`（MySQL）
- `getSchemaBytesType`：`mediumblob` / `longblob`
- `getSchemaIntAndUnitType`：`mediumint`、`auto_random`（TiDB）
- **影响**：部分 DDL 在虚谷上可能失败。

### 7. `FullDataTypeOf` 被注释

- **文件**：`xggorm/migrator.go`
- **影响**：`NOT NULL`、`DEFAULT`、`COMMENT` 等可能不符合虚谷建表习惯。

### 8. `typeAliasMap` 拼写错误

- `"bool": {"boolen"}` 应为 `boolean`
- **影响**：智能迁移类型比对可能误判，触发多余 `ALTER COLUMN`。

### 9. `ColumnTypes` 实现脆弱

- 依赖 `Limit(1).Rows()` 取 `ColumnTypes`；约束用 `LIKE '%'||col_name||'%'` 易误匹配；`is_serial` 未使用。

### 10. `CurrentSchema` 修改 `m.DB` 副作用

- **影响**：并发或连续迁移时可能污染 Migrator 状态。

## P3 — 工程质量

### 11. 无测试

- 缺少单元测试与集成测试；`GetIndexes` 整段注释，索引迁移不完整。

### 12. 死代码与未使用配置

- `checkVersion`、`localTimeInterface` 未使用
- `ServerVersion`、`DontSupportRenameIndex`、`DontSupportRenameColumn` 未接入逻辑

### 13. `identity` 从 struct tag 解析脆弱

- `AUTO_INCREMENT` 分割后 `values[1:]` 在空 tag 场景可能生成错误 DDL。

---

## 建议修复顺序

1. 修复 `HasConstraint` 参数
2. 确认并修正 `CurrentDatabase()` 在虚谷上的正确 SQL
3. 修复 `HasIndex` 子查询 `db_id` 限定
4. 重写 `AlterColumnComment` 为安全参数化
5. 补 MERGE Upsert 与 AutoMigrate 集成测试
