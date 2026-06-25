# xggorm 测试说明（GORM v1.9.12）

本分支面向 `github.com/jinzhu/gorm v1.9.12`。

## Build Tag

| Tag | 含义 |
|-----|------|
| *(无)* | 单元测试，不连库 |
| `integration` | 公共集成测试，需环境变量 `XUGU_TEST_DSN` |
| `integration,gorm1912` | GORM v1.9.12 专属集成测试（方言注册、MergeCreate、HasColumn 语义、SavePoint、LastInsertID、Limit/Offset） |

## 运行

```bash
# 单元测试（必须）
go test ./xggorm/ -count=1 -v

# 公共集成测试
export XUGU_TEST_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go test ./xggorm/ -tags=integration -count=1 -v

# GORM v1.9.12 专属集成测试（必须）
go test ./xggorm/ -tags="integration,gorm1912" -count=1 -v
```

PowerShell：

```powershell
$env:XUGU_TEST_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go test ./xggorm/ -tags="integration,gorm1912" -count=1 -v
```

## 版本-用例矩阵

| 用例 | 单元 | 集成公共 | gorm1912 |
|------|:----:|:--------:|:--------:|
| DataTypeOf / Quote / BindVar | ✅ | — | — |
| LastInsertIDOutputInterstitial | ✅ | — | — |
| LimitAndOffsetSQL | ✅ | — | ✅ |
| MERGE SQL 生成 | ✅ | — | — |
| Open / Dialect 注册 | — | ✅ | ✅ |
| CRUD 冒烟 | — | ✅ | ✅ |
| Create 自增 ID（LastInsertId 路径） | — | — | ✅ |
| MergeCreate Upsert | ✅ | — | ✅ |
| HasTable / HasIndex / CurrentDatabase | — | ✅ | — |
| scope.HasColumn vs Dialect.HasColumn | — | — | ✅ |
| 事务 Commit / Rollback | — | ✅ | — |
| SavePoint / RollbackTo | — | — | ✅ |
| AutoMigrate 加列 / ModifyColumn | — | ✅ | — |
| DropColumn / AddIndex / RemoveIndex | — | ✅ | — |
