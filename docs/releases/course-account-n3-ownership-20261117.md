# 账号模式 N3 角色与资源归属验证记录

## 候选范围

- OpenSpec：`openspec/changes/2026-11-09-local-account-auth`，重点为 2.5 服务端会话/角色/资源归属及新增任务 4.6 隔离 MySQL HTTP 验收。
- 实现提交：`b4250bff5fcfc4797b06e37768655626ea942ed1`。
- 运行环境：本地 Windows 干净副本；当前未安装 Go 工具链、未安装前端依赖；npm 审计连接本地代理端口失败。原脏工作树与其未提交改动未接触。

## 本地检查结果

- `git diff --check`：通过。
- `python scripts/check_architecture.py`：通过。
- `python scripts/check_secrets.py --history`：通过；当前克隆为浅克隆，完整历史扫描仍以 GitHub Verify 为准。
- `python scripts/run_course_acceptance.py`：状态 **INCOMPLETE**。
- OpenSpec：11 项通过、0 项失败。
- 架构及秘密边界：通过。
- Go 测试与 `go vet`：未运行，系统找不到 Go 可执行文件。
- 前端测试/构建：未通过，干净副本未安装 `react` 和 `tsc` 依赖。
- 前端漏洞查询：未完成，npm audit 连接本地代理端口被拒绝。
- 违规注入：反向依赖、内联样式、示例依赖及示例归属检查通过；移除账号/API 授权项因 Go 工具链缺失未验证。

## 待远端验收

PR Verify 必须在隔离 MySQL 中运行 `TestIsolatedAccountN3AuthorizationOwnership`，并证明学生本人 profile/report 可读、跨学生报告返回 404 且不泄露正文、学生不能读教师接口、教师可读提交资料、教师不能写 profile/report、匿名读取返回 401，拒绝写入前后记录数相同。还须确认全部既有 Verify 步骤通过及新测试未跳过。

## 远端隔离验收结果

- 私有仓库 PR #25 最终候选 head：`4e12d0f449c97ce86e3d1f2de08a7c239ba37b06`。
- GitHub Actions Verify run：`44066481644`，所有步骤通过；完整 `Reproduce from current revision` 成功。
- 新增 `TestIsolatedAccountN3AuthorizationOwnership` 在隔离 MySQL 实际运行并 PASS（0.19 秒）；两个学生本人资料读取、跨主体报告 404、学生教师路由 403、教师只读、匿名 401及拒绝写入前后行数一致均符合断言。
- 会话生命周期和会话轮换测试 PASS；真实异步 HTTP/MySQL、未知提交恢复、RabbitMQ 重启重投、OCR、独立消费者崩溃恢复及独立进程验收 PASS；该组集成测试日志为 `# skipped 0`。
- 真实 Chrome 教师资料全流程 PASS；npm 审计报告 0 vulnerabilities；秘密边界、评审记录及干净环境重现步骤 PASS。
- 上述远端运行通过不能消除本地一键验收缺 Go/前端包的环境限制；也不代表生产性能或第 1–10 课整体验收通过。

本记录目前不宣称第 1–10 课整体通过、生产数据或性能通过。原课程评分文件和第 8 课测量阈值仍待取得。
