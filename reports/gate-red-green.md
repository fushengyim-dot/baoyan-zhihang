# 门禁先红后绿（第9–10课）

## 1. 配置一致性门禁：故意删键 → 红

删除 `.env.example` 的 `MCP_TOKEN_KEY` 后执行 `python3 scripts/check_env_parity.py`：

```
config.go=31 项，compose=31 项，.env.example=35 项
FAILED:
 - .env.example 缺键 MCP_TOKEN_KEY（compose 需要它才起得来）
exit=1
```

恢复该键后：

```
config.go=31 项，compose=31 项，.env.example=36 项
PASSED: 三处配置一致，且 .env.example 无密钥值
exit=0
```

对应提交：`e426b8a`（第9课改动）与后续门禁接线提交；脚本入口固定为 `make check-env`。

## 2. 安全门禁：SEC 项的“先红后绿”

| 项 | 第8课基线（红/绿） | 第9课修复后实测 |
| --- | --- | --- |
| SEC-02 跨班隔离 | 红：A1 本班也 0 条，`Scopes` 只有 platform+账号 id | 绿：A1 命中 `doc-a-lecture-01`（score 0.453），A1 查“申诉渠道”0 条，B1 命中 `doc-b-lecture-01` |
| SEC-07 审计七字段 | 红：仅 request_id/route/status/duration | 绿：`actor=acct-student-a1 action=chat.message result=success skill=解题引导 tokens=278+1394` |
| CSRF | 无防护 | 绿：跨站 Origin 403，同源/无 Origin 201 |

## 3. 真实缺陷修复：对话 500 的服务端根因

现象：`POST /api/v1/chat/sessions/{id}/messages` 返回 `{"type":"error","error":"回答服务暂时不可用..."}`。
加错误日志后定位：

```
chat answer failed error="read chat session: sql: Scan error on column index 3,
name \"created_at\": unsupported Scan, storing driver.Value type []uint8 into type *time.Time"
```

根因：`adapter.OpenMySQL` 未设置 `ParseTime=true`。修复后同一请求返回 `done`（prompt_tokens=278，answer_tokens=1394），审计行同步写出 skill 与 tokens。

## 4. 入 CI

`.github/workflows/ci.yml` 并列执行 `make check` 与 `make check-security`；任一步非零即失败，日志留档。

## 5. 本轮门禁实跑输出

- `make check` → 前端 `tsc --noEmit && vite build` 通过，`RESULT=PASSED`。
- `make check-security` → `secret boundary check: PASS`；6 条变异检查全部 `correctly rejected`；`npm audit` `found 0 vulnerabilities`。
