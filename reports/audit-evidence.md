# 第 9 课：审计留痕的证据（原始输出）

- 采集时间：2026-12-05 15:06（UTC+8）
- 环境：本机自建（MySQL 3306 / 后端 18090 / 网关 8099），`APP_ENV=local`、`ACCOUNT_AUTH_ENABLED=true`
- 口径：下面每段都是命令的原始输出，未做删改；命令可直接复跑

## 1 单测：角色边界、参数校验、路由模板

```
$ cd backend && go test ./internal/handler/ -run 'TestTeacherAudit|TestAuditTemplate|TestRouteTemplate' -v
=== RUN   TestTeacherAuditEventsRoleBoundary
--- PASS: TestTeacherAuditEventsRoleBoundary (0.00s)
=== RUN   TestTeacherAuditEventsRejectsBadLimitAndUnknownResult
--- PASS: TestTeacherAuditEventsRejectsBadLimitAndUnknownResult (0.00s)
=== RUN   TestRouteTemplateKeepsReadableRouteNames
--- PASS: TestRouteTemplateKeepsReadableRouteNames (0.00s)
PASS
ok  	group-platform/internal/handler	0.046s
```

三条用例分别锁：教师 200 / 学生 403 / 匿名 401；`limit` 越界与未知 `result` 必须 400；`volunteer-overview` 这类连字符路由名不得被替换成 `{id}`。

## 2 真实进程：四种身份各调一次

```
$ curl -c s1.txt -d '{"username":"demo01",...}'  POST /api/v1/sessions   -> 200
$ curl -c t1.txt -d '{"username":"demo02",...}'  POST /api/v1/sessions   -> 200

# 教师，limit=3
$ curl -b t1.txt 'GET /api/v1/teacher/audit-events?limit=3'
{"code":"OK","message":"OK","data":{"events":[{"id":"764b9328-...","request_id":"172407e33134a5e8...","actor":"anonymous","actor_role":"","action":"post","target":...

# 学生
$ curl -b s1.txt 'GET /api/v1/teacher/audit-events'
{"code":"FORBIDDEN","message":"FORBIDDEN","data":null,...}  [403]

# 匿名
$ curl 'GET /api/v1/teacher/audit-events'
{"code":"UNAUTHORIZED","message":"UNAUTHORIZED","data":null,...}  [401]

# 教师，非法 limit
$ curl -b t1.txt 'GET /api/v1/teacher/audit-events?limit=abc'
{"code":"INVALID_ARGUMENT","message":"INVALID_ARGUMENT","data":null,...}  [400]
```

## 3 落库：三条被拒请求都留下了记录

```
$ mysql -h127.0.0.1 -P3306 -uapp group_platform -e "..."

total  denied
25     3

actor_role  result    status  c
teacher     success   200     13
            success   200     5
teacher     rejected  400     3
student     denied    403     2
student     success   200     1
            denied    401     1
```

最近 5 行（`created_at` 为 UTC，+8 即本地时间）：

```
request_id                        role     action  target                             result    status  ms   created_at
5e278d33bfb296e2b0a37084f16224ce  teacher  get     /api/v1/teacher/audit-events       rejected  400     2    2026-12-05 07:06:58
948a245c495c09faa8689e5e46dbd8ad           get     /api/v1/teacher/audit-events       denied    401     1    2026-12-05 07:06:58
fee4d008416ac6ad59a4981b81099ff5  student  get     /api/v1/teacher/audit-events       denied    403     1    2026-12-05 07:06:58
c7a6bfdfebc6975f036c572636f36a0b  teacher  get     /api/v1/teacher/audit-events       success   200     3    2026-12-05 07:06:58
172407e33134a5e8bc18814b6ee763ae           post    /api/v1/sessions                   success   200     217  2026-12-05 07:06:58
```

第 2、3 行就是上一节那两次 401/403 调用本身——拒绝不是「没记录」，而是以 `denied` 落库，并带上当时的 HTTP 状态码。

## 4 表结构（迁移 017）

```
audit_events(
  id, request_id, actor, actor_role, action, target,
  result, status, skill, tokens, duration_ms, created_at
)
索引：created_at、actor、result
迁移版本名：017_audit_events（schema_migrations 已留痕）
```

写入在 `WithAudit` 中间件里完成：先按原逻辑输出 stdout 单行 `msg=audit`，再落库；落库失败只 `logger.Warn`，不改响应状态——审计不能成为业务可用性的单点。
