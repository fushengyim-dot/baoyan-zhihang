# 归档留底（2026-11-30）

- 分类：B 部分实现
- 代码证据：`scripts/verify_release.py`、`scripts/test_verify_release.py`。
- 结论与遗留：deferred/阻塞：CI 缺历史标签 `v0.0.2-foundation` 与被重写提交，`release-rollback` 作业为非必需红；按留底处理，冻结前不补制品。不并入长期基线。
- 说明：本 change 已于 2026-11-30 按 `reports/legacy-change-audit.md` 审计结论归档；除已并入既有基线的能力外，本目录 Requirement 不回灌 `openspec/specs/` 长期基线。
