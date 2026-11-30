# 验收口径

| 判据 | 手段 | 通过条件 | 实测（2026-11-30） |
| --- | --- | --- | --- |
| 三级接口存在且归属正确 | `go test ./internal/handler/ -run Catalog` | 院校→学院→条目三级均 200；跨院校访问学院返回 404 | 通过；转绿前原文为 `404 NOT_FOUND`（`reports/red-03.md`） |
| 无来源条目被服务端过滤 | 单测：仓储塞一条 `verified_at` 为空、一条 `http://` 来源 | 学生端列表不含两条；教师端可读；拒绝原因可查 | 通过；拒绝原因 `missing_verified_at`/`non_https_source` 经 `slog` 落日志（`TestUnverifiableEntriesAreRejectedWithLoggedReason`） |
| 截止条目仍可读 | 单测 + 前端交互测试 | `status=closed` 返回 200 且含"本年度报名已截止" | 通过；`frontend/tests/institution-drilldown.test.mjs` 断言页面文案与来源链接 |
| 真实来源可追溯 | 人工核对种子与 `official_sources.csv` | 每条的 `source_url`/`verified_at` 与表格一一对应（`source_date` 表内无此列，允许为空） | 通过；6 个学院栏目对应 CSV 6 行 |
| 门禁 | `make check` + CI `gate`/`verify` | 全绿，PR 双绿后合并 | 通过；PR #4 gate pass 2m49s / verify pass 6m56s，PR #5 gate pass 2m31s / verify pass 5m54s |
