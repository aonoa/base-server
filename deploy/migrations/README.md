# 数据库迁移

程序启动时会通过 ent / ent-adapter 自动建表，本目录只放启动后需要人工执行的一次性数据修复脚本。

| 文件 | 内容 |
|------|------|
| `20261127_casbin_rules_dedup.sql` | `casbin_rules` 去重、清理已删除用户的 `g` 规则、加 `(ptype,v0..v5)` 业务唯一索引（幂等） |

## 执行

必须在应用启动过一次、`casbin_rules` 与 `sys_user` 已存在之后执行：

```bash
psql -h <host> -p <port> -U postgres -d <db> -v ON_ERROR_STOP=1 \
     -f 20261127_casbin_rules_dedup.sql
```

脚本可重复执行：重复规则保留 id 最小的一行，唯一索引使用 `IF NOT EXISTS`。
