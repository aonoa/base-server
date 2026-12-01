# 数据库迁移

程序启动时会通过 ent / ent-adapter 自动建表，本目录只放启动后需要人工执行的一次性数据修复脚本。

| 文件 | 内容 | 执行库 |
|------|------|--------|
| `20261127_casbin_rules_dedup.sql` | `casbin_rules` 去重、加 `(ptype,v0..v5)` 业务唯一索引（幂等） | `auth` |

## 执行

必须在 `auth` 服务启动过一次、`casbin_rules` 已存在之后执行：

```bash
psql -h <host> -p <port> -U postgres -d <auth_db> -v ON_ERROR_STOP=1 \
     -f 20261127_casbin_rules_dedup.sql
```

脚本可重复执行：重复规则保留 id 最小的一行，唯一索引使用 `IF NOT EXISTS`。

已删除用户的孤儿 `g` 规则不在 SQL 里按用户表清理，因为 `auth` 库不拥有用户主数据；
用户删除链路会在运行时同步移除其角色绑定。
