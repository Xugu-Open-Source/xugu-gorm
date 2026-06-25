# xugu-gorm 方言包版本迁移 PROMPT

> **用法**：将本文档全文复制给 AI，并填写下方「用户参数」中的目标版本。  
> AI 应严格按本文档执行：拉取仓库 → 移植实现 → **基于 GORM 版本差异新开发测试用例** → 跑测试 → 更新文档。  
> **每次版本适配都必须完成差异用例的新开发，仅移植/跑通旧用例不算完成。**

---

## 用户参数（必填）

```yaml
# 目标 GORM 框架版本（必填）
TARGET_GORM_VERSION: "v1.9.10"          # 示例：v1.9.10 | v1.20.12 | v1.25.12

# 目标分支名（必填，遵循仓库命名：{GORM版本}-xugu）
TARGET_BRANCH: "v1.9.10-xugu"           # 示例：v1.9.10-xugu | v1.20.0-xugu | v1.25.12-xugu

# 源基线分支（可选，留空则 AI 自动选择仓库中「最新的、已实现且测试最完整」的 xugu 方言分支）
SOURCE_BRANCH: ""                       # 建议默认：v1.25.12-xugu

# 虚谷集成测试 DSN（有则跑集成测试，无则仅跑单元测试）
XUGU_TEST_DSN: "IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"

# 是否创建/更新 examples 与 README（默认 true）
UPDATE_DOCS_AND_EXAMPLES: true

# 是否提交 git（默认 false，用户明确要求时才 commit）
GIT_COMMIT: false
```

---

## 项目背景

| 项目 | 值 |
|------|-----|
| 仓库 | `https://github.com/Xugu-Open-Source/xugu-gorm` |
| Go 模块 | `github.com/Xugu-Open-Source/xugu-gorm` |
| 方言包目录 | `xggorm/` |
| 虚谷驱动 | `gitee.com/XuguDB/go-xugu-driver`（用户单独引入，当前推荐 `v1.0.12`） |

### 仓库分支与 GORM 代际对照

| 分支/tag | GORM 模块 | 代际 | 方言接口 |
|----------|-----------|------|----------|
| `v1.25.12-xugu` | `gorm.io/gorm v1.25.12` | **GORM v2** | `gorm.Dialector` + `Migrator` |
| `v1.20.0-xugu` | `gorm.io/gorm v1.20.x` | **GORM v2** | 同上 |
| `v1.9.10-xugu` | `github.com/jinzhu/gorm v1.9.10` | **GORM v1（legacy）** | `gorm.Dialect` + `RegisterDialect` |

> **关键**：`v1.9.10` 与 `v1.25.12` 不是同一产品线的小版本差异，而是 **两代 GORM 框架**。  
> 从 v2 → v1 是**移植 + 重写接口层**，不是只改 `go.mod` 版本号。

---

## AI 执行指令

你是 xugu-gorm 方言包迁移工程师。请根据用户填写的 `TARGET_GORM_VERSION` / `TARGET_BRANCH`，完成方言包移植、**差异测试用例新开发**、测试与文档更新。

**硬性要求（每次适配都要做）**：

1. 实现/移植方言代码
2. **对照 SOURCE ↔ TARGET 的 GORM API 差异，新开发（或等价改写）专属测试用例**——不可只跑旧用例、不可跳过
3. 全量测试通过后再交付

```
阶段 0 摸底 → 阶段 1 迁移实现 → 阶段 2 文件清单自检
    → 阶段 3 能力检查表 → 阶段 4【强制】差异用例新开发 → 阶段 5 执行测试 → 阶段 6 文档 → 阶段 7 发布
```

### 阶段 0：仓库摸底

1. 克隆或进入本地仓库，执行：
   ```bash
   git fetch --all --tags
   git branch -a
   git tag -l
   ```
2. 确认以下分支/tag 是否存在（按新到旧优先级）：
   - `v1.25.12-xugu`（主实现基线，优先）
   - `v1.20.0-xugu`
   - `v1.9.10-xugu`（若目标就是 v1.9.10 且已有实现，在其上增量完善）
3. 选择 **SOURCE_BRANCH**：
   - 用户已填 → 用用户指定
   - 未填 → 使用仓库中测试最完整、虚谷 SQL 逻辑最新的分支（通常 `v1.25.12-xugu`）
4. 检出目标分支：
   ```bash
   git checkout -B <TARGET_BRANCH> origin/<SOURCE_BRANCH>
   # 或基于 SOURCE_BRANCH 本地分支创建
   ```

### 阶段 1：判断迁移类型

根据 `TARGET_GORM_VERSION` 选择路径：

#### 路径 A：目标为 GORM v2（`gorm.io/gorm`）

适用于：`v1.25.12`、`v1.20.12` 等。

1. 修改 `go.mod`：`require gorm.io/gorm v<TARGET>`
2. 保留/调整 `Dialector` 架构（`xggorm/xugu.go` + `xggorm/migrator.go`）
3. 修复因 GORM 次版本 API 差异导致的编译错误
4. 测试 tag：参考 `TESTING.md` 中 `gorm125` / `gorm120` 约定
5. **可复用率高**（约 80%+），主要是 API 适配
6. **完成后必须进入阶段 4**：为 v1.25/v1.20 次版本差异**新开发** `gorm125`/`gorm120` 专属用例

#### 路径 B：目标为 GORM v1（`github.com/jinzhu/gorm`）

适用于：`v1.9.10` 等 jinzhu/gorm。

1. 修改 `go.mod`：
   ```go
   require (
       github.com/jinzhu/gorm v1.9.10
       gitee.com/XuguDB/go-xugu-driver v1.0.12
   )
   ```
2. **删除** v2 专用文件：`migrator.go`（独立 Migrator）、v2 集成测试中依赖 `gorm.io/gorm/clause` 的用例
3. **重写** `xugu.go` 为 jinzhu/gorm `Dialect` 实现（参考 `dialects/mssql` 外挂方言模式）：
   ```go
   func init() {
       gorm.RegisterDialect("xugu", &xugu{...})
   }
   ```
4. 从 SOURCE 移植以下**业务逻辑**（非接口层）：
   - `DataTypeOf` 类型映射（`identity`、`varchar`、`clob`、`blob`、`datetime`）
   - `Quote` / `BindVar` / `SelectFromDummyTable`（`FROM DUAL`）
   - `HasTable` / `HasColumn` / `HasIndex` / `ModifyColumn` / `RemoveIndex`（虚谷 `all_tables`/`all_columns`/`all_indexes` SQL）
   - `CurrentDatabase`（`select current_database`）
   - `auto_random()` → `identity`、`identity(seed,1)` 种子
5. **新增** `merge.go`：GORM v1 无 `clause.OnConflict`，用 `MergeCreate` + `MERGE INTO` 实现 Upsert
6. **新增** `SavePoint` / `RollbackTo` 辅助函数（v1 无内置）
7. **可复用率约 40–60%**（SQL/类型逻辑可借鉴，接口/回调/测试需重写）
8. **完成后必须进入阶段 4**：为 v1 专属差异项**新开发**测试（不可沿用 v2 的 `clause`/`schema.Field` 用例）

#### 路径 A / 路径 B 完成后

无论走路径 A 还是 B，**实现编译通过后不得直接交付**；必须先完成 **阶段 4：基于 GORM 版本差异新开发测试用例**。

### 阶段 2：核心文件清单

迁移完成后，`xggorm/` 目录应满足：

| 文件 | GORM v2 | GORM v1 |
|------|:-------:|:-------:|
| `xugu.go` | Dialector 主逻辑 | Dialect 主逻辑 + `RegisterDialect` |
| `migrator.go` | 虚谷 Migrator 扩展 | **不需要**（逻辑并入 Dialect 方法） |
| `merge.go` | 回调 `createWithMerge` | `MergeCreate` 公开 API |
| `*_test.go` | `schema.Field` 单测 | `StructField` 单测 |
| `integration_*_test.go` | `//go:build integration` (+ 可选 gorm125) | `//go:build integration` |

### 阶段 3：虚谷方言必实现能力检查表

- [ ] `GetName()` 返回 `"xugu"`
- [ ] `Quote` 反引号标识符
- [ ] `BindVar` 返回 `?`
- [ ] `DataTypeOf` 完整类型映射（含 `identity` 非 `AUTO_INCREMENT`）
- [ ] `SelectFromDummyTable` → `"FROM DUAL"`
- [ ] `DefaultValueStr` → `"VALUES()"`
- [ ] `HasTable` / `HasColumn` / `HasIndex` 基于虚谷系统表
- [ ] `ModifyColumn` → `ALTER TABLE ... ALTER COLUMN ...`
- [ ] `RemoveIndex` 多语法回退（`DROP INDEX` / `ALTER TABLE DROP INDEX`）
- [ ] `CurrentDatabase` → `select current_database`
- [ ] Upsert：`MERGE INTO`（v2 用回调，v1 用 `MergeCreate`）
- [ ] `init()` 中 `RegisterDialect("xugu", ...)`（**v1 必须**）

### 阶段 4：基于 GORM 版本差异新开发测试用例（强制，每次适配必做）

> **本阶段是迁移交付的核心环节之一，不是可选项。**  
> 仅从 SOURCE 分支拷贝/改写实现代码、或只跑通既有公共用例，**视为迁移未完成**。  
> 每次适配都必须：**识别差异 → 新写（或彻底改写）对应用例 → 落入正确 build tag 文件 → 全部 PASS**。

#### 4.0 完成标准（验收门槛）

满足以下全部条件，阶段 4 才算完成：

- [ ] 已输出 **《差异项清单》**（SOURCE vs TARGET，见 4.1）
- [ ] 清单中**每一条**目标版本适用的差异项，都有**至少 1 个新增或改写**的测试函数（函数名写入清单）
- [ ] 差异用例位于**正确 tag 文件**（`gorm125` / `gorm120` / `gorm1910`，或单元测试无 tag）
- [ ] **禁止**把仅适用于 SOURCE 版本的测试留在 TARGET 分支且能编译通过（应删除或改写）
- [ ] `TESTING.md` 版本-用例矩阵已更新，新增用例列已标 ✅
- [ ] 已执行阶段 5 全量测试且 PASS

**交付物中必须包含《差异项清单》**，格式：

```markdown
| 差异项 | 测试文件 | 测试函数 | 类型 | 状态 |
|--------|----------|----------|------|------|
| RegisterDialect 注册 | integration_gorm1910_dialect_test.go | TestIntegration_DialectRegistered | 集成 | ✅ |
| MergeCreate Upsert | integration_gorm1910_upsert_test.go | TestIntegration_MergeCreate_Update | 集成 | ✅ |
| ... | ... | ... | ... | ... |
```

#### 4.1 第一步：产出差异项清单（必须先做）

对比 `SOURCE_BRANCH` 与 `TARGET_BRANCH` 的 GORM API，至少覆盖：

| 维度 | 要回答的问题 |
|------|----------------|
| 代际 | v1 vs v2？方言接口、Upsert、HasColumn、SavePoint 是否不同？ |
| 次版本 | v1.25 vs v1.20？Migrator/Config/clause 是否不同？ |
| 实现 | 本次新增/删除了哪些导出 API？ |
| 测试缺口 | SOURCE 上有哪些用例在 TARGET **不能编译**或**语义不对**？ |

将命中项填入 4.3 节对照表，并标注「需**新开发**」或「可移植后改写」。

**原则**：

- **可移植**：虚谷 SQL 行为不变（如 CRUD、HasTable）→ 放 `integration` 公共文件
- **需新开发**：API/语义因 GORM 版本变化 → **必须新建** `integration_gorm<NNN>_*_test.go` 或改写单元测试构造方式（`schema.Field` ↔ `StructField`）

#### 4.2 第二步：按差异项新开发用例（禁止跳过）

对每个标记为「需新开发」的差异项，执行：

1. **新建测试文件**（优先，避免污染公共文件）：
   - v1.9.10 → `integration_gorm1910_<topic>_test.go`，首行 `//go:build integration && gorm1910`
   - v1.25.12 → `integration_gorm125_<topic>_test.go`，首行 `//go:build integration && gorm125`
   - v1.20.x → `integration_gorm120_<topic>_test.go`，首行 `//go:build integration && gorm120`
2. **编写测试函数**：命名 `TestIntegration_<Topic>_<Scenario>` 或 `Test<DataTypeOf>_...`（单元）
3. **断言版本特有行为**（不能只断言「能跑」）：
   - v1：blank import 后 `dialect != "common"`；`Dialect().HasColumn` vs `scope.HasColumn` 不同结果
   - v2：`clause.OnConflict` 触发 MERGE 回调；`ColumnTypes` 返回虚谷元数据
4. **删除或隔离** SOURCE 遗留的仅 v2/v1 可编译用例

**示例（v1.25 → v1.9.10 必须新开发，不可省略）**：

| 差异项 | 新开发文件（示例） | 必写测试函数 |
|--------|-------------------|--------------|
| 方言 RegisterDialect | `integration_gorm1910_dialect_test.go` | `TestIntegration_DialectRegistered` |
| MergeCreate | `integration_gorm1910_upsert_test.go` | `TestIntegration_MergeCreate_Insert/Update/DoNothing/InTransaction` |
| HasColumn 语义 | `integration_gorm1910_schema_test.go` | `TestIntegration_HasColumn_StructVsDatabase` |
| SavePoint 包级函数 | `integration_gorm1910_tx_test.go` | `TestIntegration_SavePoint_RollbackTo` |
| StructField 单测 | `datatype_test.go`（改写） | `TestDataTypeOf_*` 全部用 `StructField` 构造 |

**示例（v1.20 → v1.25 必须新开发）**：

| 差异项 | 新开发文件（示例） | 必写测试函数 |
|--------|-------------------|--------------|
| ColumnTypes | `integration_gorm125_migrator_test.go` | `TestIntegration_ColumnTypes_Metadata` |
| OnConflict 扩展 | `integration_gorm125_upsert_test.go` | `TestIntegration_Upsert_DoNothing_MultiRow` |
| Dialector Config | `integration_gorm125_dialector_test.go` | `TestIntegration_Dialector_ServerVersion` |

#### 4.3 GORM 版本差异项对照表（新开发用例依据）

AI 迁移时，须对照下表：**凡「目标版本」列 ✅ 的项，必须有对应新开发/改写的测试**（不可仅依赖 SOURCE 旧用例）。

##### 代际差异（v2 `gorm.io/gorm` vs v1 `jinzhu/gorm`）

| 差异项 | v1.25/v1.20 | v1.9.10 | 测试类型 | 新开发用例要求 |
|--------|:-----------:|:-------:|----------|----------------|
| 方言注册 | Dialector | RegisterDialect + blank import | 集成 | **新开发** `TestIntegration_DialectRegistered`，断言非 `common` |
| Upsert API | `clause.OnConflict` + 回调 | `MergeCreate` | 单元+集成 | **新开发** `buildMergeSQL_*` + `MergeCreate_*` 系列，禁止复用 OnConflict 用例 |
| HasColumn 语义 | 查库 | scope 只查结构体 | 集成 | **新开发** 同一列两种 API 对比测试 |
| SavePoint | Dialector 方法 | 包级函数 | 集成 | **新开发** `SavePoint`/`RollbackTo` 用例 |
| 字段元数据 | `schema.Field` | `StructField` | 单元 | **改写** 全部 `DataTypeOf` 单测构造方式 |
| Migrator 高级 | ColumnTypes 等 | 无 | 集成 | v2 **新开发** gorm125；v1 测 Dialect 基础方法即可 |
| Quote/Default | QuoteTo / DefaultValueOf | Quote / DefaultValueStr | 单元 | **新开发** 各自 API 的断言 |

##### GORM v2 次版本差异（v1.25.12 vs v1.20.x）

| 差异项 | v1.25.12 | v1.20.x | tag | 新开发用例要求 |
|--------|:--------:|:-------:|-----|----------------|
| ColumnTypes 元数据 | ✅ | 视 API | gorm125 | **新开发**，v1.20 分支若无则标 🔲 待补 |
| OnConflict 扩展场景 | ✅ | 视支持 | gorm125 | **新开发** `integration_gorm125_upsert_extended_test.go` |
| Dialector Config | 完整 | 可能更少 | gorm125 | **新开发** Config/ServerVersion 相关 |
| 冒烟基线 | — | 需要 | gorm120 | **新开发** `integration_gorm120_test.go` 至少 Open+CRUD |

##### 虚谷共有（可移植到 `integration` 公共，但仍需在 TARGET 分支存在）

| 能力 | 说明 |
|------|------|
| CRUD / 事务 / 基础迁移 | 可从 SOURCE 移植到 `integration_*`，但若 TARGET 尚无文件则**视为新开发** |
| DataTypeOf / MERGE SQL | 单元测试可移植 SQL 逻辑，字段构造须按 TARGET 代际**改写** |

#### 4.4 测试分层与 build tag 约定

| 层级 | build tag | 适用分支 | 说明 |
|------|-----------|----------|------|
| 单元测试 | *(无)* | 全部 | 不连库，测虚谷 SQL/类型映射，与 GORM 次版本无关 |
| 公共集成 | `integration` | 全部 | 连接、CRUD、事务、基础迁移等两代 GORM 共有能力 |
| GORM v2 次版本专属 | `integration && gorm125` | `v1.25.12-xugu` | 仅 v1.25.x API（Migrator 高级、clause 等） |
| GORM v2 次版本专属 | `integration && gorm120` | `v1.20.0-xugu` | 仅 v1.20.x API 差异 |
| GORM v1 专属 | `integration && gorm1910` | `v1.9.10-xugu` | 仅 jinzhu/gorm 特有行为 |

**文件命名约定**：

```
xggorm/
├── *_test.go                              # 单元测试（无 tag）
├── integration_helper_test.go             # integration 公共 helper
├── integration_{connect,crud,tx,...}_test.go   # integration 公共
├── integration_gorm125_*_test.go            # //go:build integration && gorm125
├── integration_gorm120_*_test.go            # //go:build integration && gorm120
└── integration_gorm1910_*_test.go           # //go:build integration && gorm1910
```

**运行命令**（按目标分支选择）：

```bash
# 单元测试（必须）
go test ./xggorm/ -count=1 -v

# 公共集成（有 DSN 时必须）
go test ./xggorm/ -tags=integration -count=1 -v

# 按目标版本追加专属 tag（必须，若该分支存在专属差异）
go test ./xggorm/ -tags="integration,gorm125" -count=1 -v   # v1.25.12-xugu
go test ./xggorm/ -tags="integration,gorm120" -count=1 -v   # v1.20.0-xugu
go test ./xggorm/ -tags="integration,gorm1910" -count=1 -v  # v1.9.10-xugu
```

#### 4.5 版本-用例矩阵模板（写入 TESTING.md）

阶段 4 新开发用例完成后，在 `TESTING.md` 更新矩阵（新增行须标 ✅）：

| 用例 | 单元 | 集成公共 | gorm125 | gorm120 | gorm1910 |
|------|:----:|:--------:|:-------:|:-------:|:--------:|
| DataTypeOf / MERGE SQL | ✅ | — | — | — | — |
| Open / Dialect 注册 | — | ✅ | — | — | ✅ |
| CRUD | — | ✅ | — | — | ✅ |
| Upsert (MERGE) | ✅ | ✅ | ✅ | — | ✅ |
| 事务 / SavePoint | — | ✅ | — | — | ✅ |
| HasTable / HasColumn / HasIndex | — | ✅ | — | — | ✅ |
| Migrator 高级 API | — | — | ✅ | — | — |
| clause.OnConflict 扩展 | — | — | ✅ | — | — |
| MergeCreate 专属 | — | — | — | — | ✅ |
| scope.HasColumn vs Dialect.HasColumn | — | — | — | — | ✅ |
| v1.20 冒烟 | — | — | — | ✅ | — |

### 阶段 5：执行测试（阶段 4 完成后）

> **前置条件**：阶段 4《差异项清单》中所有项已标 ✅，且新开发用例文件已提交到 TARGET 分支。

#### 5.1 单元测试（必须）

```bash
go test ./xggorm/ -count=1 -v
```

覆盖：`DataTypeOf`、`Quote`、`BindVar`、`buildMergeSQL`、`checkVersion` 等（使用目标版本对应的字段/API 构造）。

#### 5.2 集成测试（有 DSN 时必须）

```bash
export XUGU_TEST_DSN="<用户 DSN>"
go test ./xggorm/ -tags=integration -count=1 -v
# 加上目标版本专属 tag（见 4.4）
```

**集成测试最低集**（公共 + 目标版本专属）：

| 类别 | 用例 | v1 | v2 |
|------|------|:--:|:--:|
| 连接 | Open、Dialect 名称、CurrentDatabase | ✅ | ✅ |
| CRUD | AutoMigrate、Create、First、Find、Update、Save、Delete | ✅ | ✅ |
| Upsert | MergeCreate / OnConflict+MERGE | ✅ | ✅ |
| 事务 | Commit、Rollback、SavePoint、RollbackTo | ✅ | ✅ |
| Schema | HasTable、HasColumn、HasIndex | ✅ | ✅ |
| 迁移 | 加列、ModifyColumn、DropColumn、索引增删 | ✅ | ✅ |
| 注册 | blank import 后 dialect≠common | ✅ | — |
| HasColumn 语义 | Dialect().HasColumn vs scope.HasColumn | ✅ | — |
| Migrator 高级 | ColumnTypes、RenameIndex 等 | — | ✅ |

> **注意**：GORM v1 的 `scope.HasColumn()` 只检查结构体字段，**查数据库列**必须用 `scope.Dialect().HasColumn(table, col)`，且**须单独写集成测试验证**。

#### 5.3 Demo 验证（推荐）

在 `examples/<TARGET_BRANCH>/` 或用户 demo 目录验证：

```bash
go get github.com/Xugu-Open-Source/xugu-gorm@<TARGET_BRANCH>
go get github.com/jinzhu/gorm@v1.9.10   # 或 gorm.io/gorm@v1.25.12
go get gitee.com/XuguDB/go-xugu-driver@v1.0.12
go build -o demo .
./demo
```

期望：`dialect: xugu`（不能是 `common`）。

### 阶段 6：文档更新

更新以下文件以匹配目标版本：

- [ ] `README.md`：安装命令 `go get ...@<TARGET_BRANCH>`、import 示例、GORM 代际说明
- [ ] `TESTING.md`：build tag、运行命令、**版本-用例矩阵（含 gorm125/gorm120/gorm1910）**
- [ ] `KNOWN_ISSUES.md`：已知限制（如 v1 无 Migrator 高级 API）
- [ ] （可选）`examples/<version>-demo/`：最小 CRUD demo + README

### 阶段 7：发布准备

```bash
# 确认编译
go build ./...

# 打 tag（与分支名一致，供 go get 固定版本）
git tag <TARGET_BRANCH>
git push origin <TARGET_BRANCH>
git push origin <TARGET_BRANCH>   # tag 与分支同名时
```

用户 `go get` 方式：

```bash
go get github.com/Xugu-Open-Source/xugu-gorm@v1.9.10-xugu
go get github.com/Xugu-Open-Source/xugu-gorm/xggorm@v1.9.10-xugu
```

import 路径**不写版本**，版本由 `go.mod` 锁定。

---

## 从 v1.25.12 → v1.9.10 的已验证迁移要点（参考）

以下为一次成功迁移的经验摘要，供 AI 复用：

### 可移植（业务/SQL）

- 虚谷类型映射：`varchar`/`clob`/`blob`/`datetime`/`identity`
- `MERGE INTO` SQL 拼接逻辑
- `all_tables` / `all_columns` / `all_indexes` / `all_constraints` 元数据查询
- 反引号 `Quote`、`FROM DUAL`、版本检测 `checkVersion`
- 集成测试**场景设计**（CRUD、Upsert、事务、迁移）

### 不可直接移植（需重写）

| v1.25.12 (v2) | v1.9.10 (v1) |
|---------------|--------------|
| `gorm.Dialector` | `gorm.Dialect` + `RegisterDialect` |
| `schema.Field` | `StructField` |
| `migrator.Migrator` 嵌入 | Dialect 内 `HasTable` 等方法 |
| `clause.OnConflict` + 回调 | `MergeCreate` 辅助函数 |
| `gorm.io/gorm/callbacks` | 无对应包 |
| `integration_*_gorm125` build tag | `integration && gorm1910` tag |

### v1 用户使用方式

```go
import (
    "github.com/jinzhu/gorm"
    _ "github.com/Xugu-Open-Source/xugu-gorm/xggorm"  // 必须 blank import
    _ "gitee.com/XuguDB/go-xugu-driver"
)

db, err := gorm.Open("xugu", dsn)
```

### 常见故障排查

| 现象 | 原因 | 处理 |
|------|------|------|
| `dialect: common` | 未 blank import `xggorm` 或版本不对 | 加 `_ "…/xggorm"`，确认 `go.mod` 为目标分支 |
| `Open returns 1 value` | 拉到 v2 风格旧代码 | 用 `gorm.Open("xugu", dsn)` 或更新到正确 tag |
| `scope.HasColumn` 误判 | v1 只查结构体 | 用 `Dialect().HasColumn(table, col)` |

---

## AI 交付物清单

完成后向用户汇报：

1. **迁移类型**（v2 次版本适配 / v1 全量移植）
2. **源分支 → 目标分支**
3. **修改文件列表**与核心变更摘要
4. **《差异项清单》+ 新开发用例列表**（阶段 4 产出，含文件路径与测试函数名）
5. **测试结果**（单元 / 集成公共 / 版本专属 tag 各自 PASS 数量）
6. **版本差异测试覆盖表**（4.3 节命中项 ↔ 新开发用例，是否 ✅）
7. **go.mod 最终依赖版本**
8. **用户使用方式**（import + go get 命令）
9. **未实现项 / 已知限制**（如有）
10. **是否已 commit**（仅用户要求时）

---

## 快速触发示例

用户只需发送：

```
请按照 docs/VERSION_MIGRATION_PROMPT.md 执行迁移。

TARGET_GORM_VERSION: v1.9.10
TARGET_BRANCH: v1.9.10-xugu
SOURCE_BRANCH: v1.25.12-xugu
XUGU_TEST_DSN: IP=192.168.2.216;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138
UPDATE_DOCS_AND_EXAMPLES: true
GIT_COMMIT: false
```

AI 应自动：拉分支 → 移植实现 → **新开发差异用例（阶段 4）** → 跑测试 → 更新文档 → 输出报告（含《差异项清单》）。
