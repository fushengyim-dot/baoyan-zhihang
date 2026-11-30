# 验收口径

| 判据 | 手段 | 通过条件 | 实测（2026-11-30） |
| --- | --- | --- | --- |
| 计数取三级目录 | `go test ./internal/service/ -run TestListInstitutionsReportsCollegeCountFromDirectory` | 有目录院校 `college_count=2`；仅名称数组院校 `college_count=1` | 通过；转绿前字段缺失编译失败 |
| 前端回退 | `frontend/src/PublicInformation.mjs` | 列表优先 `college_count`，缺字段回退 `colleges.length` | 通过；前端 59 pass / 0 fail |
| 门禁 | `make check` + OpenSpec strict | 九项 PASSED，规约 0 失败 | 通过 |
