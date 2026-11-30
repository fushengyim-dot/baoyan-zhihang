# B 批（三级下钻）评审记录

日期：2026-11-30　范围：`openspec/changes/2026-11-30-b-catalog-drilldown`

| # | 手段 | 查了什么 | 判据 | 结果 |
| --- | --- | --- | --- | --- |
| 1 | 种子故意违规数据 + 接口请求 | `GET /api/v1/public-institutions/2000…004/colleges/4000…002/entries`（国际法学院，含一条缺 `verified_at` 的条目） | 响应体不出现「待补核验」 | 通过（服务层 `verifiableEntries` 唯一过滤点丢弃） |
| 2 | 同上 | `GET …/colleges/4000…003/entries`（燕京学堂，含 `http://` 来源） | 响应体不出现「来源不合规」 | 通过（非 https 一律丢弃） |
| 3 | 接口请求 | `GET …/colleges/2000…099/entries`（不存在的学院） | 404 `NOT_FOUND`，不是 503 也不是空数组 | 通过 |
| 4 | `go test ./internal/handler/ -run TestInstitutionCollegeDrilldown` | 三级接口返回结构 | 学院含 `year`/`entries`，条目含 `source_url`/`verified_at`/`status` | 通过（转绿前为 `404 NOT_FOUND`，见 `reports/red-03.md`） |
| 5 | `go test ./...`（后端全量） | 既有用例是否被新字段破坏 | 全部 ok | 通过 |
| 6 | `node --test tests/institution-drilldown.test.mjs` | 前端点击 院校 → 学院 → 条目 | 出现「本年度报名已截止」与 `https://cs.pku.edu.cn/zsxx/yjszs.htm` 链接 | 通过 |
| 7 | `npm test` + `npm run build` | 前端回归 | 56 pass / 0 fail，构建成功 | 通过 |

## 已知口径差（未改，留记录）

- spec 写"每条带 `source_date`"，真实数据（`official_sources.csv`）只有核验日期，无页面发布日期 → 实现里 `SourceDate` 允许为空，过滤只校验 `VerifiedAt` 与 https 来源。需在归档时把 spec 文案改成"`verified_at` 必填，`source_date` 可空"。
- 院校库前端初始列表的"N 个院系"仍取 `colleges` 字符串数组长度；下钻列表用 `collegeDirectory`。
