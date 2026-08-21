# xggorm 测试说明（GORM v1.9.10）

本分支面向 `github.com/jinzhu/gorm v1.9.10`。

## Build Tag

| Tag | 含义 |
|-----|------|
| *(无)* | 单元测试，不连库 |
| `integration` | 集成测试，需环境变量 `XUGU_TEST_DSN` |

## 运行

```bash
# 单元测试
go test ./xggorm/ -count=1 -v

# 集成测试
export XUGU_TEST_DSN="<Xugu DSN>"
go test ./... -tags=integration -count=1 -v

# 黑盒消费者构建测试（从当前仓库中的不可变候选提交构造模块代理）
export XUGU_GORM_CANDIDATE_SHA="<full 40-character candidate SHA>"
# Optional when the default proxy or checksum service is unavailable.
export GOPROXY="https://goproxy.cn,direct"
./scripts/test-blackbox.sh

# 黑盒消费者真库测试（额外需要 XUGU_TEST_DSN）
export XUGU_TEST_DSN="<Xugu DSN>"
./scripts/test-blackbox.sh
```

## 覆盖范围

| 用例 | 单元 | 集成 |
|------|:----:|:----:|
| DataTypeOf / Quote / BindVar | ✅ | — |
| MERGE SQL 生成 | ✅ | — |
| Open / AutoMigrate / CRUD / soft delete | — | ✅ |
| 标量类型往返 | — | ✅ |
| 可空字符串 / 整数 / 时间往返 | — | ✅ |
| 过滤 / 排序 / 分页 / 批量更新 / gorm.Expr | — | ✅ |
| Has-many Preload | — | ✅ |
| JOIN / GROUP BY / SUM | — | ✅ |
| MergeCreate Upsert | — | ✅ |
| 多列冲突 MERGE | — | ✅ |
| HasTable / HasColumn / HasIndex | — | ✅ |
| AutoMigrate 加列 / ModifyColumn | — | ✅ |
| DropColumn / AddIndex / RemoveIndex | — | ✅ |
| 事务 / SavePoint | — | ✅ |

集成测试会在启动时校验 `XUGU_TEST_DSN`；未设置时命令失败，不会将用例跳过视为通过。可选的 `XUGU_TEST_PREFIX` 必须匹配 `[a-z][a-z0-9_]{0,39}`，它只作为基名；每个进程都会追加 PID 和随机后缀，避免并发运行互相删除对象。

可使用 `scripts/test-unit.ps1` 或 `scripts/test-unit.sh` 运行离线套件，使用
`scripts/test-integration.ps1` 或 `scripts/test-integration.sh` 运行真库套件，使用
`scripts/test-blackbox.ps1` 或 `scripts/test-blackbox.sh` 运行独立消费者套件。
黑盒脚本要求 `XUGU_GORM_CANDIDATE_SHA` 为当前仓库中完整的 40 位 commit SHA，从该提交构造临时 Go module proxy，并通过 `go list -m -json` 严格校验解析的 pseudo-version，同时输出候选 module zip 的 SHA-256 artifact digest。消费者模块拒绝 `replace`，所有命令强制 `GOWORK=off`，因此不会引用当前工作树源码。由于本地候选 pseudo-version 不存在于公共 checksum database，脚本仅为 `github.com/Xugu-Open-Source/xugu-gorm` 设置进程级 `GONOSUMDB`；其他依赖仍使用正常的 sumdb 校验，禁止全局或脚本级 `GOSUMDB=off`。未设置 `XUGU_TEST_DSN` 时只编译，设置后会执行真库用例。`scripts/test-all.*` 运行三层真库套件。缺少真库 DSN 的结果是 BLOCKED/UNTESTED，不是 PASS。
完整、证据边界明确的支持状态见 [SUPPORT_MATRIX.md](./SUPPORT_MATRIX.md)。
