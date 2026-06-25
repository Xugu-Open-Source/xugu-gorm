# v1.9.11-demo

最小 CRUD 示例，验证 `dialect: xugu`（非 `common`）。

## 运行

```bash
cd examples/v1.9.11-demo
export XUGU_DSN="IP=127.0.0.1;DB=SYSTEM;User=SYSDBA;PWD=SYSDBA;Port=5138"
go run .
```

期望输出包含 `dialect: xugu` 与 `demo ok`。
