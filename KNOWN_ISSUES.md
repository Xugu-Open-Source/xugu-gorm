# xggorm 已知问题记录（GORM v1.9.10）

审查基准：`github.com/jinzhu/gorm v1.9.10` 的本地候选分支。

## 进行中

### 1. v1 方言边界

- 当前实现仅针对 `github.com/jinzhu/gorm v1.9.10`，不导入或声明 GORM v2 API 语义。
- 集成测试覆盖 Open/CRUD、MergeCreate、事务/SavePoint、HasTable/HasColumn/HasIndex、AutoMigrate 加列、ModifyColumn、DropColumn、索引增删；缺少真库凭据时这些能力保持未验证。

### 2. Upsert 仅通过 MergeCreate

- GORM v1 无 `clause.OnConflict`，请使用 `xggorm.MergeCreate`。
- 批量 Upsert 超过 256 行需应用层分批。

### 3. GORM v1 切片批量 Create

- 在 GORM v1.9.10 上，`db.Create(&[]Model{...})` 会在 GORM 自身的
  `createCallback` 中触发反射 panic，尚未执行到虚谷方言或驱动。
- 请逐条创建，或在应用层显式分批并使用已验证的写入路径。

### 4. `FOR UPDATE` 查询选项

- 在 XuGuDB 12.0.0 的 `NONE` 兼容模式下，GORM v1
  `gorm:query_option = "FOR UPDATE"` 会生成被服务器拒绝的尾随语法。
- 并发事务提交已验证；锁争用、超时与死锁语义不在当前支持范围内。

## XuGu SQL semantics implemented for GORM v1.9.10

- 主键自增映射为 `identity`（非 MySQL `AUTO_INCREMENT`）
- `auto_random()` 标签映射为 `bigint identity`
- `SelectFromDummyTable` 返回 `FROM DUAL`
- 标识符使用反引号引用
