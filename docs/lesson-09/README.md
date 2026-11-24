# 第9课验收记录：安全修复与注入反例

## 交付
- SEC-02：班级作用域（`015_class_scope.sql`、`Scopes(ctx, actor)` 返回 `class:<code>`）。
- SEC-07：`WithAudit` 七字段审计 + 对话结束补记 skill/tokens。
- CSRF：`WithSameOrigin`（Cookie SameSite=Lax + Origin 校验，未做一次性令牌）。
- 注入反例：`apitest/cases/api/v1/security/{sql_injection,xss,csrf}/POST.py`。
- 报告：`reports/security-fix-log.md`、`reports/sec08-experiment.md`、`reports/gate-red-green.md`。

## 实测
- A1 查 A 班内容命中 1 条、查 B 班内容 0 条；B1 反之。
- 审计成功行 `skill=解题引导 tokens=278+1394`。
- 对话不可用根因修复：MySQL DSN 缺 `ParseTime=true`。

## 未完成
- 恶意讲义未灌库，SEC-08 只完成 3 条诱导提问（3/3 拒答）。
