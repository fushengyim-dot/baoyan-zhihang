# Verify

## 红灯与实现证据

- 后端先以缺少 `PersonalInfo` / `SimulationChoice` 等类型编译失败确认红灯；实现后服务层覆盖前置条件、逐条 48 小时锁、被拒释放名额、待录取唯一和旧方案迁移。
- 前端四个用例改前全部失败：八栏目内容、七列表头与倒计时、前置 409 跳回个人信息、三条有效志愿禁止新增；改后全部通过。
- 旧版 `frontend/src/VolunteerSimulation.mjs` 已在原地替换，旧实现可由 Git 提交 `a01abb8` 及其父提交恢复，不新增 `/volunteer`。

## 全量回归

- `go test ./...`：后端全包通过。
- 前端 `node --test --test-force-exit tests/*.test.mjs`：64 pass / 0 fail；其中新版志愿、情境时间及隐私/幂等回归 11 项通过。
- `make check`：配置、密钥边界、架构变异检查、后端、工具服务、前端 64 项与构建全部 `RESULT=PASSED`。
- OpenSpec strict：9 passed / 0 failed；已覆盖虚拟情境时间、通知即时跳转与正式节奏说明。
- 新增迁移 `016_volunteer_simulation_action`，保留旧事件类型并允许新动作留痕；已在本地 MySQL 实际执行并核验 migration receipt。

## 浏览器逐栏目验收

使用本地学生演示账号在 `http://127.0.0.1:8099/simulation` 实际操作：

1. 确认推免资格后六步流程首项转「已完成」。
2. 报名注意事项可勾选并保存阅读状态。
3. 八组个人信息可从背景档案预填、补全并保存。
4. 模拟支付只记录演练状态，页面明确无真实扣款。
5. 旧三条志愿完整显示在七列表格；模拟院校拒绝后名额释放；新增北京交通大学志愿后显示「剩余 48 小时 0 分可修改」，修改/撤销按钮由后端锁定状态控制。
6. 模拟发出复试通知后可确认参加；模拟发出待录取通知后可接受。
7. 接受一条待录取后，其他有效志愿转「流程已结束」，新增按钮禁用。
8. 我的消息按时间显示提交、拒绝、复试和待录取操作记录。
9. 志愿拆为「当前志愿」与「历史记录（不占用 3 个平行志愿名额）」；接受待录取后资格页六步均显示已完成。
10. 全页使用 2027 年推免的 2026 年 9 月情境日期：9 月 21 日填报、9 月 22 日复试、9 月 24 日待录取；旧档案无提交时间时明确标注「旧档案补录」。浏览器检查无「暂无情境时间」和 `2026/12/` 显示日期。
11. 模拟发复试/待录取通知后直接跳转对应栏目；通知页同时说明即时演练与正式审核、分批发送及确认开放时间。

## 演示账号与本地网关

- 登录/注册区显示学生、教师两组本地演示账号，明确「仅用于本地课程演示」，便于课堂展示。
- 点验发现本地网关漏传 `Idempotency-Key`，已补充转发并重启；随后真实写操作通过。
- 八栏目验收截图：`/tmp/simulation-01-qualification.png` 至 `/tmp/simulation-08-messages.png`，长页另有 `simulation-03-personal-bottom.png` 与 `simulation-05-choices-history.png`。
- 情境时间最终截图：`/tmp/simulation-time-choices.png`、`/tmp/simulation-time-interviews.png`、`/tmp/simulation-time-admissions.png`、`/tmp/simulation-time-messages.png`。

## 留待后续

- 报告分支的志愿页描述与基线归档尚未同步；本 change 暂不标记归档完成。
- 教师账号/数据后台、可查询审计记录、标准 MCP 接入属于后续独立范围，不在本 change 的完成声明内。
