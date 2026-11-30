# C 批（背景定位与志愿模拟）评审记录

日期：2026-12-01　范围：`openspec/changes/2026-12-01-c-positioning-and-simulation`

| # | 手段 | 查了什么 | 判据 | 结果 |
| --- | --- | --- | --- | --- |
| 1 | 前端测试 `positioning-segments.test.mjs` | 问卷六段目录：基本信息 / 学业成绩 / 科研经历 / 竞赛与荣誉 / 目标院校 / 时间规划 | 六段标题与「保存本段」按钮存在；保存后段标记「已完成」 | 通过 |
| 2 | 后端单测 `TestReportGivesThreeTiersWithoutAbsoluteClaims` | 定位报告摘要 | 含「冲刺 / 匹配 / 保底」三档且每档带「依据：」；不含「稳上 / 必录 / 100%」 | 通过（红：摘要缺三档，原文 `reports/red-06.md` 同批） |
| 3 | 后端单测 `TestVolunteerPlanEnforcesOfficialLimits` | 第四个平行志愿、提交后改方案 | 第 4 个志愿返回 409（`limit:3`）；锁定期内修改返回 409 且带 `lock_until` | 通过 |
| 4 | 前端测试 `volunteer-limits.test.mjs` | 前端挡下第四个志愿；409 锁定响应 | 提示「最多 3 个平行志愿」；锁定后「加入志愿」按钮禁用，显示解锁时间 | 通过 |
| 5 | `ProfileInput.Validate` 边界 | 竞赛与荣誉 ≤8 条、每条 ≤300 字；时间规划 ≤300 字 | 越界返回无效 | 通过 |
| 6 | `go test ./...`（后端全量）+ `npm test`（前端全量） | 既有用例回归 | 后端 ok；前端 59 pass / 0 fail | 通过 |

## 口径与限制

- 六段中「科研经历」沿用既有 `experiences`，「竞赛与荣誉」新增 `honors`，「时间规划」新增 `plan`；目标院校沿用 `preferences`。
- 锁定判定在仓储事务内先做幂等重放查询，再查最新一版 `created_at`；48 小时内的新键提交被拒绝，同键重放不被误拦。
- 报告三档依据来自学生档案字段（院校、专业、成绩、经历、偏好），不引用外部录取概率；证据条目仍由既有定位技能按已审核知识返回。
