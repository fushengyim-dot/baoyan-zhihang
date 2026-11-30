# 归档留底（2026-11-30）

- 分类：B 部分实现
- 代码证据：`service/positioning_mcp.go`、`mcp_registry.go`、`positioning_agent.go`，三工具 `get_own_profile`/`search_published_catalog`/`get_approved_positioning_evidence`，本地内存会话。
- 结论与遗留：deferred：`go.mod` 无外部 MCP SDK；SDK 许可、标准协议契约、会话上限/取消、浏览器定位流程未做。不并入长期基线。
- 说明：本 change 已于 2026-11-30 按 `reports/legacy-change-audit.md` 审计结论归档；除已并入既有基线的能力外，本目录 Requirement 不回灌 `openspec/specs/` 长期基线。
