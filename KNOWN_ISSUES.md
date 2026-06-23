# xggorm 已知问题记录

审查基准：分支 `v1.25.12-xugu`，最后更新 2026-06。

状态说明：**✅ Resolved** 已修复并有测试覆盖；**⚠️ Partial** 部分改善；**🔲 Open** 仍待处理。

---

## ✅ 已修复 (Resolved)

### 1. `HasConstraint` SQL 占位符与参数不匹配 — ✅ Resolved

- **文件**：`xggorm/migrator.go`
- **原现象**：SQL 含 4 个 `?`，仅传入 3 个参数。
- **修复**：补全第二个 `currentDatabase` 参数；唯一索引场景回退 `HasIndex`。
- **验证**：`TestIntegration_HasConstraint_UniqueIndex`、`TestIntegration_DropConstraint`

### 2. `CurrentDatabase()` SQL — ✅ Resolved

- **文件**：`xggorm/migrator.go`
- **原现象**：担心 `select current_database` 在虚谷上不可用。
- **结论**：虚谷支持该写法，集成测试可正确返回 `SYSTEM`。
- **验证**：`TestIntegration_CurrentDatabase`

### 6. 残留 MySQL/TiDB 语法与类型 — ✅ Resolved（`auto_random` 除外，见 Open #5b）

- **修复摘要**：
  - `DropConstraint`：改为 `ALTER TABLE ? DROP CONSTRAINT ?`，失败时回退 `DropIndex`
  - `DropIndex`：改为虚谷语法 `DROP INDEX ?.?` / `ALTER TABLE ? DROP INDEX ?`
  - `getSchemaBytesType`：`varbinary` / `mediumblob` / `longblob` 统一映射为 `blob`
  - `getSchemaIntAndUnitType`：`size ≤ 24` 使用 `int`（替代 `mediumint`）
  - `getSchemaCustomType`：归一化 `mediumint`、各类 blob/binary 类型
- **验证**：`integration_migrator_datatype_test.go`、`integration_migrator_schema_test.go`、`datatype_test.go`

### 8. `typeAliasMap` 拼写错误 — ✅ Resolved

- **修复**：`"bool": {"boolean"}`（原 `boolen`）
- **验证**：`TestGetTypeAliases`、`TestDataTypeOf_Bool`

### 9. `ColumnTypes` 可空信息不准确 — ✅ Resolved（其余脆弱点见 Open #9）

- **修复**：从 `all_columns.NOT_NULL` 填充 `NullableValue`，不再仅依赖驱动 `ColumnTypeNullable`
- **验证**：`TestIntegration_ColumnTypes_Metadata`

### 11. 无测试 — ✅ Resolved

- **现状**：20 个 `*_test.go`，覆盖单元测试、公共集成（`integration`）、GORM 1.25 专属（`gorm125`）、1.20 骨架（`gorm120`）
- **文档**：`TESTING.md`

---

## ⚠️ 部分修复 (Partial)

### 7. `FullDataTypeOf` 自定义实现被注释 — ⚠️ Partial

- **文件**：`xggorm/migrator.go`
- **现状**：自定义 `FullDataTypeOf` 仍注释，沿用 GORM 默认实现；`NOT NULL` / `DEFAULT` / `identity` 建表与迁移在集成环境可用。
- **遗留**：若需虚谷专属 DDL 拼接规则，仍需恢复或重写自定义版本。

### 5. MERGE Upsert 边界场景 — ⚠️ Partial

- **文件**：`xggorm/xugu.go`
- **已覆盖测试**：`DoNothing`、多行、主键冲突、`merge_test.go` 单元测试
- **遗留**：RETURNING/主键回填、超大批量 `UNION ALL` SQL 长度等仍未专门处理。

---

## 🔲 仍开放 (Open)

### 3. `HasIndex` 未按 database 限定 `table_id` 子查询 — 🔲 Open

- **文件**：`xggorm/migrator.go`
- **现象**：`table_id` 子查询仅按 `table_name` 查找，未像 `HasColumn` 那样关联 `db_id`。
- **影响**：多库同名表时索引判断可能错误。
- **参考**：`HasColumn` 已正确使用 `db_id + table_name` 双条件。

### 4. `AlterColumnComment` SQL 拼接不安全 — 🔲 Open

- **文件**：`xggorm/migrator.go`
- **现象**：`fmt.Sprintf` 将注释直接拼入 SQL；`?` 占位与手动拼接混用。
- **影响**：注释含单引号时 SQL 失败；存在注入风险。
- **备注**：基础路径有集成测试 `TestIntegration_AlterColumnComment`，仅覆盖无特殊字符场景。

### 5b. `auto_random`（TiDB）残留 — 🔲 Open

- **文件**：`xggorm/xugu.go` — `autoRandomType`
- **现象**：仍生成 `bigint auto_random` 语法，虚谷不支持。
- **影响**：仅在使用 `default:auto_random()` tag 时触发。

### 9b. `ColumnTypes` 其他脆弱点 — 🔲 Open

- 依赖 `Limit(1).Rows()` 取驱动 `ColumnTypes`
- 约束关联使用 `LIKE '%'||col_name||'%'`，可能误匹配
- `is_serial` 扫描后仍未用于 `AutoIncrement` 元数据

### 10. `CurrentSchema` 修改 `m.DB` 副作用 — 🔲 Open

- **影响**：并发或连续迁移时可能污染 Migrator 状态。

### 12. 死代码与未使用配置 — 🔲 Open

- `checkVersion`：仅有单元测试调用，生产代码未接入
- `localTimeInterface` 未使用
- `ServerVersion`、`DontSupportRenameIndex`、`DontSupportRenameColumn` 未接入逻辑

### 13. `identity` 从 struct tag 解析脆弱 — 🔲 Open

- **现象**：`AUTO_INCREMENT` 分割后 `values[1:]` 在空 tag 场景可能生成错误 DDL。
- **备注**：`TestDataTypeOf_IntIdentitySeed` 覆盖带 seed 的正常路径。

### 14. `GetIndexes` 整段注释 — 🔲 Open

- 索引迁移/列举 API 不完整。

---

## 建议修复顺序（剩余 Open 项）

1. 修复 `HasIndex` 子查询 `db_id` 限定（对齐 `HasColumn`）
2. 重写 `AlterColumnComment` 为安全参数化
3. 移除或隔离 `auto_random` TiDB 逻辑
4. 加固 `ColumnTypes`（去掉 `Limit(1)` 依赖、精确约束关联）
5. 消除 `CurrentSchema` 对 `m.DB` 的副作用
6. 清理死代码或接入 `ServerVersion` / `checkVersion`
7. 恢复 `GetIndexes` 并补索引迁移测试
