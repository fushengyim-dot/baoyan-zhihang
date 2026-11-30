# 验收口径

| 判据 | 手段 | 通过条件 |
| --- | --- | --- |
| 三级接口存在且归属正确 | `go test ./internal/handler/ -run Catalog` | 院校→学院→条目三级均 200；跨院校访问学院返回 404 |
| 无来源条目被服务端过滤 | 单测：仓储塞一条 `verified_at` 为空、一条 `http://` 来源 | 学生端列表不含两条；教师端可读；拒绝原因可查 |
| 截止条目仍可读 | 单测 + 页面截图 | `status=closed` 返回 200 且含"本年度报名已截止" |
| 真实来源可追溯 | 人工核对种子与 `official_sources.csv` | 每条的 `source_url`/`source_date`/`verified_at` 与表格一一对应 |
| 门禁 | `make check` + CI `gate`/`verify` | 全绿，PR 双绿后合并 |
