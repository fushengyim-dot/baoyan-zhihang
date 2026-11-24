# PR-002 第6课：MCP 工具服务与宿主编排

合并提交：`c61b2e4 第6课：MCP 工具服务、宿主登记连接与调用记录、Swagger 与 apitest`

## 改动

- 新增独立服务 `mcp-server/`（JSON-RPC 2.0、`/mcp`、`/health`、令牌鉴权、两工具、Dockerfile、compose `mcp-tools`）。
- 宿主侧：`mcp_servers`/`mcp_tool_calls` 迁移，AES-GCM 令牌存储，连接=握手+发现，断开清空，`工具名@服务器名` 校验，调用三态记录与指令过滤，轮次/次数上限降级，`meta` 工具状态。
- 接口：`/api/v1/teacher/mcp/servers` 等五条 + Swagger；教师端 MCP 面板；两份 apitest。

## 验证

- `TestRealMCPHostFlow` 用真实 HTTP 跑通 登记→连接→发现 2 工具→引用→调用→记录→断开后失败（PASS 0.03s）。
- 令牌错误路径返回可读 401 错误。
- 后端全量 `go test ./...`、前端 54 条测试与构建通过。

## 未覆盖

- 容器内 `mcp-tools` 启动验证（云主机无 Docker 权限）。
- 同伴交叉验证四项需真实同学。
