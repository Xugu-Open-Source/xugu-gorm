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
export XUGU_TEST_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go test ./xggorm/ -tags=integration -count=1 -v
```

## 覆盖范围

| 用例 | 单元 | 集成 |
|------|:----:|:----:|
| DataTypeOf / Quote / BindVar | ✅ | — |
| MERGE SQL 生成 | ✅ | — |
| Open / AutoMigrate / CRUD | — | ✅ |
| MergeCreate Upsert | — | ✅ |
| HasTable / HasColumn / HasIndex | — | ✅ |
| AutoMigrate 加列 / ModifyColumn | — | ✅ |
| DropColumn / AddIndex / RemoveIndex | — | ✅ |
| 事务 / SavePoint | — | ✅ |
