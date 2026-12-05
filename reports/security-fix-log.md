# 安全修复记录（第9课）

## SEC-02 班级维度越权

- 改动：`015_class_scope.sql` 给 `synthetic_accounts` 加 `class_code`；检索 `Scopes` 由 `platform + actor` 扩为 `platform + actor + class:<code>`；`knowledge_source` LEFT JOIN 账号表带出班级。
- 验证：A1 只看到 A 班讲义，B1 只看到 B 班讲义，跨班查询 0 条。
- 回滚：删 `015` 迁移与新 scoper 方法即可，旧接口签名为 `Scopes(ctx, actor)` 的包装保留。

## SEC-07 审计字段缺失

- 改动：`handler.WithAudit` 输出单行 `msg=audit`，字段 `request_id/actor/action/target/result/skill/tokens/status/duration_ms`；对话流结束后补记 `action=chat.message`，skill 取 meta.Skills[0]，tokens 取 done 事件。
- 验证：成功路径实测 `skill=解题引导 tokens=278+1394`；失败路径 earlier 记录 `result=failed`。

## CSRF（取舍，必须如实说明）

- 实现：`WithSameOrigin` 对 `/api/v1/` 的写方法校验 `Origin` host 与 `r.Host` 一致，不一致 403 `FORBIDDEN`；依赖会话 Cookie `SameSite=Lax`。
- 未做：一次性 CSRF token（需要改前端全部写请求与登录下发流程）。
- 风险：同站子域被攻破时 Origin 校验仍可能被绕过；对无 Origin 的非浏览器客户端不做拦截（API 场景）。

## 对话不可用（真实缺陷）

- 根因：MySQL DSN 缺 `ParseTime=true`，`created_at` 扫描 `[]byte` 失败。
- 修复：`adapter.OpenMySQL` 设 `cfg.ParseTime=true`；回归用例：同一对话请求由 error 变为 done。

## 其他

- 内置工具 `knowledge_search` 被 MCP 引用校验误拒（教师保存技能 400）；新增 `BuiltinKnowledgeSearchTool` 常量放行。

## 演示口令明文（提交历史残留）

- 现象：`k6/chat_load.js`、`scripts/verify_cloud.sh` 曾写死合成演示口令，`reports/security-precheck.md` 又写着“不写入仓库”，自相矛盾。
- 根因：`make check-security` 只比对 `.env` 里的真实配置值，不覆盖这类固定口令模式，所以门禁一直是绿的。
- 修复：两处改为环境变量（`K6_USERNAME`/`K6_PASSWORD`、`DEMO_PASSWORD`），缺失即报错退出；预检文档改成“口令存本机 .env”，并写明历史残留。
- 未做：不重写 git 历史——会打乱 PR 与第 11 课的证据链；该口令只对应本地合成种子账号，不涉及外部服务凭证。
