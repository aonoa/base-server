-- casbin_rules 去重 + 清理孤儿用户规则 + 唯一索引
--
-- 背景：casbin_rules 原先只有主键 id，没有业务唯一约束。
-- ent-adapter 的 RemovePolicy 是 "WHERE ptype=? AND v0=? ... v5=?" 全匹配删除，
-- 一旦出现重复行，删一次会连带删掉所有副本；而 casbin 判重只看内存 PolicyMap，
-- 不查库，内存漂移或多实例写入就会产生重复行。加唯一索引后由数据库兜底。
--
-- 执行时机：应用升级并启动过一次之后（表由 ent-adapter 自动创建）。
--   psql -h <host> -p <port> -U postgres -d <db> -v ON_ERROR_STOP=1 \
--        -f 20261127_casbin_rules_dedup.sql
--
-- 幂等：重复执行结果一致。

BEGIN;

-- 1. 删除完全重复的规则，保留 id 最小的一条。
DELETE FROM casbin_rules a
USING casbin_rules b
WHERE a.id > b.id
  AND a.ptype = b.ptype
  AND a.v0 = b.v0
  AND a.v1 = b.v1
  AND a.v2 = b.v2
  AND a.v3 = b.v3
  AND a.v4 = b.v4
  AND a.v5 = b.v5;

-- 2. 清理已删除用户的 g 规则（v0 是用户 UUID；角色继承规则 v0 以 role: 开头，保留）。
DELETE FROM casbin_rules g
WHERE g.ptype = 'g'
  AND g.v0 NOT LIKE 'role:%'
  AND NOT EXISTS (SELECT 1 FROM sys_user u WHERE u.id::text = g.v0);

-- 3. 业务唯一索引：同一规则只允许存在一行。
CREATE UNIQUE INDEX IF NOT EXISTS casbin_rules_unique
    ON casbin_rules (ptype, v0, v1, v2, v3, v4, v5);

COMMIT;
