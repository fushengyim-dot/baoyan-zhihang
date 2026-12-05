# Verify

## 红灯与实现证据

- 后端：`volunteer_overview_test.go` 三项（聚合与凭据隔离、消息截断 20 条、缺存储接口报错）在实现前不存在，实现后通过。
- 后端：`volunteer_overview_test.go` 角色边界（学生 403 / 匿名 401 / 非法 ID 400 / 未知 404）实现后通过。
- 前端：`teacher-dashboard.test.mjs` 五项改前全部失败（页面不存在），改后 5 pass / 0 fail。
- 真实接线缺陷：单元测试用替身实现了总览接口，但生产把适配器包在 `AccountSessionStore` 里，未转发新方法 → 真实环境 `GET /api/v1/teacher/volunteer-overview` 返回 `503 DEPENDENCY_UNAVAILABLE`。补齐转发方法后实测返回 200，并新增 `TestAccountSessionStoreForwardsTeacherVolunteerSnapshots` 防回归。

## 全量回归

- `go test ./...`（backend 模块）：全部通过，含 `internal/service`、`internal/handler`、`internal/adapter`。
- 前端 `node --test --test-force-exit tests/*.test.mjs`：69 pass / 0 fail（学生端 64 + 教师后台 5）。
- `make check`：`RESULT=PASSED`。
- `openspec validate --all --strict`：10 passed / 0 failed（含本 change）。
- `npm run build`：通过（`dist/assets/index-CtHaVK7l.js` 300.90 kB）。

## 实机接口证据（教师 demo02）

- `POST /api/v1/sessions` → 200，role=teacher。
- `GET /api/v1/teacher/volunteer-overview` → 200，`summary.students=1`、`qualification_confirmed=1`、`accepted_admissions=1`，行内无密码字段。
- `GET /api/v1/teacher/volunteer-overview/{student_id}` → 200，`choices=4`、`messages=6`（上限 20 未触发）、`stage_label=已接受待录取`。
- 学生 demo01 请求总览 → 403；`/../etc` → 400；不存在 ID → 404。

## 浏览器验收（1280×960 视口，gateway 8099）

- `/teacher-dashboard`：六张汇总卡、情境时间「2026/9/21 10:25:11」、筛选框、单行学生表；导航五项单行不折行。
- 展开详情：六步时间线全部「已完成」；当前志愿「北京大学·计算机技术·已接受待录取（演练）」；历史记录三条（上海交通大学·流程已结束、北京交通大学·招生单位已拒绝、北京交通大学·流程已结束）；复试通知与待录取通知均「已确认」；最近消息含待录取发送与处理留痕。
- 详情页无任何写操作按钮（按按钮集合断言）。
- 截图：`/tmp/teacher-dashboard-03.png`（总览）、`/tmp/teacher-dashboard-04.png`（详情上半）、`/tmp/teacher-dashboard-02.png`（详情下半）、`/tmp/teacher-students-01.png`（学生情况页导航）。
