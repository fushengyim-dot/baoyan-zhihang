# 归档留底（2026-11-30）

- 分类：B 部分实现
- 代码证据：`handler/accounts.go`、账号仓储、`account_logout_test.go`、`account_session_rotation_test.go`。
- 结论与遗留：deferred：注册/表单细节、部分边界用例、全仓扫描当年被阻塞。不并入长期基线。
- 说明：本 change 已于 2026-11-30 按 `reports/legacy-change-audit.md` 审计结论归档；除已并入既有基线的能力外，本目录 Requirement 不回灌 `openspec/specs/` 长期基线。
