# 安全基线（第8课）

## 一、密钥扫描

```
$ python3 scripts/check_secrets.py --history
secret boundary check: PASS
```
命中 0（全量历史 + 工作区 + 前端产物范围内的扫描口径见脚本）。`.env` 被 `.gitignore` 覆盖，`.env.example` 只留键名，由 `scripts/check_env_parity.py` 持续校验“密钥类键不许写值”。

## 二、依赖审计基线

```
$ cd frontend && npm audit --audit-level=high --registry=https://registry.npmjs.org
found 0 vulnerabilities
```
- high：0　critical：0　moderate/low：0
- 缺口：Go 侧未安装 `govulncheck`，本次未执行。处置：第9课接入 `make check-security`（可用时），不可用时在本文登记“未执行原因 + 复查日期”。

## 三、一键入口

- `make check-security`：密钥扫描（含历史）→ 变异检查 → 前端依赖审计，任一失败即红。
- `make check`：`MODE=docker|offline` + 配置一致性 + 密钥 + 后端/工具服务/前端测试 + 前端构建。
- README 已注明这两个入口（见“一键验收”一节）。

## 四、SEC-07 日志字段缺口（准备加在哪一层）

| 字段 | 现状 | 补齐位置 |
| --- | --- | --- |
| `actor`（操作人） | 缺 | `handler`：鉴权解析出 actor 后写入请求上下文，日志中间件统一取 |
| `skill`（技能标识） | 缺 | `service/chat.go`：选中技能时把 `name@version` 放进 meta 与日志 |
| `result`（成功/拒绝/失败） | 只有 `status` | 日志中间件按 status 映射：2xx=success、401/403=denied、5xx=failed |
| `tokens`（用量） | 缺 | `adapter/chat_gateway.go` 已解析 usage，回传 service 后写日志 |
| `route` 具体路径 | 只到模块（`chat`） | 中间件改用模板化路径（`/api/v1/chat/sessions/{id}/messages`），避免把 id 打散 |

## 五、其他观察（非判红，第9课统一）

- 教师资料模块只认 Bearer、不认 Cookie 会话；同站两套鉴权，学生调用得到 401 而非 403，口径不一致。
- 401 文案两种（`UNAUTHORIZED` 与“请先登录”），前端需要分支处理。
