# 隔离 MySQL 会话测试工作流评审

- 记录编号：2026-11-17-isolated-account-session-mysql-ci
- 对应 PR / 变更：PR #16；P5 隔离 MySQL 会话集成验收及真实数据库发现的测试样例修正
- 被审提交（40位 SHA）：`b8e6c691042ef78105c3f45261c0b54011e3ea05`
- 审核人及角色：维护者自审；自动化发现（YAML结构、架构与秘密边界检查）
- 检查方式与命令：`git diff --check`；Python/PyYAML 解析 `.github/workflows/verify.yml` 并核对 service 和测试环境变量；`python scripts/check_architecture.py`；`python scripts/check_secrets.py --history`；`openspec validate --all --strict --no-interactive`；PR #16 Verify runs `44010629544`（首跑发现测试样例问题）和 `44011319714`（修复后全部通过）
- 检查范围（文件/函数/场景）：`.github/workflows/verify.yml` 中 MySQL service、健康检查、Go 工具链设置；`TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation` 的合成 ID 长度；`TestIsolatedAccountSessionRotationTransaction`
- 检查日期：2026-11-17

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论与改法|
|---|---|---|---|
|接口入口|本次不改应用 HTTP 入口；工作流只运行已有存储层集成测试|目标测试由精确名称正则选择，不访问外部业务 API|不适用应用接口变更；运行证据待 CI|
|业务逻辑|不改生产业务逻辑；显式打开隔离环境变量，运行两项已有会话生命周期场景|测试代码使用合成账号、token 和专用空库|范围与既有 `local-account-auth` Logout or expiry 场景一致|
|数据库操作|CI 每个 job 启动独立 MySQL 8.4.7，限定数据库名 `account_migration_test`；测试入口仍要求准确 DSN 与 `ACCOUNT_MIGRATION_ISOLATED=1`|首次真实运行发现过长 ID 并修正；修复后两个目标测试都在真实 MySQL 上通过|真实数据库步骤通过；数据库 DDL 未改|
|公共函数|没有公共函数或生产包实现改动|差异仅为 GitHub Actions YAML|不适用|
|错误处理|服务使用健康探测；`go test` 非零退出会使必需 Verify 失败；Job 总超时 25 分钟|MySQL 启动、Go 下载或 SQL 断言失败均不能报告通过|失败会阻断 PR；实际运行待 CI|
|安全与隐私|使用私有仓库、临时 job service 和合成数据；无密码/业务资料写入工作流或日志|空密码仅对临时测试服务成立；不得复用此配置到部署环境|本次范围通过静态检查；不适用于生产配置|
|性能|仅增加一个 MySQL service 与两个顺序集成测试|每次 Verify 增加镜像启动及 Go 工具链准备时间；无应用查询变化|无性能优化声明；若超时需优化启动而不是放宽测试断言|

## 第二层：七个评审维度

|维度|覆盖情况|依据（规约/标准/文件/测试/命令）|发现与后续|
|---|---|---|---|
|需求覆盖|有证据|`local-account-auth` 的 Logout or expiry 场景；两个既有隔离 MySQL 测试；修复后 run `44011319714`|日志显示 lifecycle 与 rotation 两项均 PASS；覆盖仅限本次账号会话场景|
|一致性|有证据|workflow 使用的 MySQL 8.4.7 与 `compose.yaml` 固定版本一致；测试 DSN 与用例保护条件一致|没有改动应用响应或数据合同|
|失败路径|有证据|服务健康检查、Go 测试非零退出；首轮 Verify 如实失败并暴露过长合成 ID|修复后完整 Verify 成功；未放宽断言|
|查询性能风险|无变化|没有新增 SQL 或生产查询|不作数据库性能结论|
|重复代码|有证据|复用既有集成测试，工作流仅通过正则选中两个用例|未新增复制的业务测试实现|
|安全漏洞|有证据|`scripts/check_secrets.py --history` 通过；测试准确锁定专用回环地址和测试库名；CI job service 销毁时清理|未发现本次变更的秘密或资料越界；仅适用于私有 CI 测试|
|高风险场景|有证据|会话过期/撤销及替换原子性两个真实 MySQL 测试；run `44011319714`|两个测试均 PASS；不代表浏览器或其他课程链路完成|

## 发现与处理

首次真实执行（PR #16 head `1ddc059bf67d86fabcc013d732c42370a0b7e0d0`，run `44010629544`）启动并健康检查了 MySQL 8.4.7；`TestIsolatedAccountSessionRotationTransaction` 通过，生命周期用例因 ID `session-lifecycle-<timestamp>` 超过表的 `VARCHAR(36)` 而失败。修复提交 `b8e6c691042ef78105c3f45261c0b54011e3ea05` 将 ID 改为 `life-<timestamp>`，没有削弱断言或更改生产行为。随后修复版本 PR #16 head `47a9501be48267979e27478c4170f655612152f4` 的 Verify run `44011319714` 全部成功；日志明确记录 `TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation` 与 `TestIsolatedAccountSessionRotationTransaction` 均 `PASS`，没有 skip。当前文档若有更新，只需对更新后的 PR head 再确认必需检查。`MYSQL_ALLOW_EMPTY_PASSWORD` 只用于短生命周期、没有真实资料的 GitHub-hosted CI 数据库；它不得复制到开发共享库或部署配置。

## 总结

- 总评：可用（P5 账号会话隔离 MySQL 验收范围）
- 阻断项：无代码阻断；若本评审记录更新产生新的 PR head，必须确认该 head 的 Verify 也通过后才能合并。
- 非阻断后续项（负责人和关闭条件）：项目维护者确认文档更新后的精确 head 全部必需检查成功；课程其他验收由 P1 清单跟踪。
- 未验证/不适用及理由：真实 MySQL 证据来自私有仓库 GitHub-hosted Actions，不是本机或预览数据库。真实浏览器、教师 OCR、RabbitMQ、镜像冷启动和逐课总验收不属于本变更。
- 是否完成独立同伴复核：否；当前为维护者自审并辅以静态自动检查。
