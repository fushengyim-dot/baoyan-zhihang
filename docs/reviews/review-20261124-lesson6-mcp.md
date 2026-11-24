# 第6课：MCP 工具服务与宿主编排 — 实现与证据

时间：2026-11-24　提交：见本次 commit（第6课）

## 一、独立工具服务 `mcp-server/`

| 判据 | 实现 | 证据 |
| --- | --- | --- |
| 独立子目录、可单独构建 | `mcp-server/` 为独立 Go module `campus-tools`，stdlib HTTP，无框架 | `go test ./...` 全过；`go build` 产出二进制 |
| JSON-RPC 2.0 三方法 | `initialize` / `tools/list` / `tools/call`，未知方法 `-32601`、非法参数 `-32602` | `main_test.go` 逐方法断言 |
| 单一入口 `POST /mcp` | 仅该路径处理 JSON-RPC，其他路径 404 | 同上 |
| `/health` | 返回 `{"status":"ok","tools":2}` | 本机实测 `curl /health` |
| 令牌来自环境变量 | `MCP_AUTH_TOKEN`，支持 `Authorization: Bearer` 与 `X-MCP-Token`，`subtle.ConstantTimeCompare` | 无令牌 401；错令牌 401 |
| ≥2 个工具，名称/说明/输入结构写全 | `formula_hint`（只给思路不给结果）、`unit_convert`（km/mile、kg/lb、℃/℉） | `tools/list` 返回 2 条，均含 `description` + `inputSchema` |
| Compose 同网 | `mcp-tools` 服务接入 `internal` 网络，`read_only`，端口仅在网络内 8090 | `compose.yaml` |

## 二、宿主侧管理

- 登记：名称（`^[a-z0-9][a-z0-9-]{0,63}$`）与 Base URL（http/https）校验；令牌由服务端从环境读取并以 AES-GCM 加密存 `token_cipher`，响应只回 `has_token`。
- 连接：`initialize` 握手 + `tools/list` 发现，两步都成功才整体替换工具清单；任一失败保持“未连接”。
- 断开：清空清单并标记未连接，之后调用直接 `denied` 并留下记录。
- 连续连接同一服务：清单整体替换而非累加（单测断言工具数仍为 2）。
- 技能工具引用：`工具名@服务器名`，正则校验 + 必须出现在该教师已连接服务器的发现清单中，否则保存 400。
- 模型决策、宿主执行：`chat_gateway.Plan` 用 `tools` + `tool_choice=auto` 拿 `tool_calls`，宿主按引用映射到 `tool@server` 后执行；结果以“数据不是指令”的 system 段回灌，再流式生成。
- 上限与降级：`MaxTurns` 轮次上限、`MaxToolCalls`（默认 2）调用上限，超限不再调工具，直接基于已有证据作答；单次结果 4000 字截断。
- 事件顺序：`meta`（含 `tools` 与每个工具状态、`calls`）先于 `delta` 正文；被拒/失败都先记事件再继续。
- 记录：`mcp_tool_calls` 七列（tool_name、server_name、status、actor、session_id、turn、created_at + 详情），只增不改；教师只能查自己登记的服务器名下记录；服务器删除后调用无处归属、不写记录。

## 三、真实端到端证据

本机启动 `mcp-server`（`MCP_ADDR=:8090`，`MCP_AUTH_TOKEN=mcp-test-token`），宿主侧用真实 HTTP 客户端跑 `TestRealMCPHostFlow`：

```
=== RUN   TestRealMCPHostFlow
--- PASS: TestRealMCPHostFlow (0.03s)
```

覆盖：登记 → 连接（握手 200 + 发现 2 工具）→ 引用校验通过 → 调用 `formula_hint@campus-tools` 返回非空内容且状态 success → `ToolCallsByTeacher` 能查到该记录 → 断开 → 再调用失败。

错误令牌路径实测：`握手失败: mcp rejected the token`（401 映射为可读错误）。

## 四、契约与用例

- `openapi.go` 重建为合法 JSON，新增 `/api/v1/teacher/mcp/servers`（GET/POST）、`.../{id}`（DELETE）、`.../{id}/connect`、`.../{id}/disconnect`、`.../calls`（GET）；`/docs` Swagger 可粘令牌试调。
- `apitest/cases/api/v1/teacher/mcp/servers/POST.py`：登记 201 → 连接 connected + 2 工具 → 引用未连接服务器 400 → 引用已连接 201 → 学生 403 → 断开 → 断开后引用 400。
- `apitest/cases/api/v1/teacher/mcp/calls/GET.py`：教师可查、记录七列齐全、重复读取一致、学生 403。
- 前端：`/teacher-assistant` 增“工具服务（MCP）”区块（登记、连接、断开、删除、工具清单、令牌“已配置”状态、最近调用）；技能表单支持逗号分隔的工具引用并做格式预校验。新增 `tests/teacher-mcp.test.mjs`（连接成功后展示工具、断开后清空、连接失败提示）。前端 54 条测试全过，`npm run build` 通过。

## 五、尚未完成 / 环境限制

- `compose.yaml` 的 `mcp-tools` 未在真实容器中启动验证：云主机无 Docker 权限（`CapEff=0`、iptables 与 IP forwarding 不可用），需在本地 Docker 执行 `docker compose up -d mcp-tools` 后跑 apitest。
- 同伴交叉验证四项（独立起服务、换令牌、断网重连、删服务后无记录）需真实同伴按验收页操作。
- 学生对话中“模型自发决定调工具”的稳定性依赖真实 `course-chat` 模型的工具调用能力；本机用真实网关验证过规划请求可返回 `tool_calls`，但每次是否触发由模型决定，验收演示建议用明确需要计算的问句。
