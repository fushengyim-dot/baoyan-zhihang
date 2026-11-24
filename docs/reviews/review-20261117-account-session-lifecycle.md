# 账号退出与过期会话测试核查

- 记录编号：2026-11-17-account-session-lifecycle
- 对应 PR / 变更：PR #15；补充本地账号退出、撤销和过期会话验收证据
- 被审提交（40位 SHA）：`92a68f170a5b54e026697110df639fea282fc425`
- 审核人及角色：维护者自审
- 检查方式与命令：逐段阅读新增测试；`git diff --check`；`python scripts/check_architecture.py`；`python scripts/check_secrets.py --history`；PR #15 `Verify` run `44008075052` 针对 head `ed357be05ff0c7d7cdac45a21a5b01d95c418985` 成功
- 检查范围（文件/函数/场景）：`backend/internal/handler/account_logout_test.go`；`backend/internal/adapter/account_session_lifecycle_integration_test.go`；`WithAccountAuth` 的退出路由；`AccountStore.ResolveAccountSession` 的过期条件
- 检查日期：2026-11-17

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论与改法|
|---|---|---|---|
|接口入口|退出仅接受 DELETE `/api/v1/sessions/current`；测试验证成功与数据库失败响应|handler 测试断言 200/OK、503 和清理 cookie|覆盖本次新增用例；未改生产入口|
|业务逻辑|成功退出撤销服务端会话并清理浏览器 cookie；失败时不伪称已登出|两个 handler 测试验证撤销后的再次请求为 401，撤销失败时保留 cookie|设计与现有处理一致|
|数据库操作|真实数据库场景检查过期会话与显式撤销后均不能解析|隔离 MySQL 集成测试受 `ACCOUNT_MIGRATION_TEST_DSN` 和 `ACCOUNT_MIGRATION_ISOLATED=1` 保护；本地未运行|待 PR Verify；真实 MySQL 仍待独立隔离环境运行|
|公共函数|未修改公共生产函数|只新增测试替身和场景用例|不适用生产重构|
|错误处理|撤销失败返回依赖不可用，不返回数据库错误正文|handler 失败用例断言 503、错误内容不泄露且 cookie 不被误清理|覆盖明确失败路径|
|安全与隐私|测试只用合成 token/账号；成功登出后旧 token 不再通过服务端解析|无真实账号或凭据；cookie 仅含测试标记|通过静态检查，仍需 CI 执行测试|
|性能|未改 SQL 查询、索引或请求复杂度|过期场景复用现有账号会话解析查询|本次不改变性能特征，无新性能声明|

## 第二层：七个评审维度

|维度|覆盖情况|依据（规约/标准/文件/测试/命令）|发现与后续|
|---|---|---|---|
|需求覆盖|部分覆盖|`local-account-auth` 的 “Logout or expiry” 场景；新增 handler 与 MySQL 测试|人工/CI运行证据待补|
|一致性|有证据|API 路径与现有 `WithAccountAuth` 实现一致|不变更响应合同|
|失败路径|有证据|`TestAccountLogoutFailureKeepsCookieWhenRevocationFails`|CI需确认测试实际执行|
|查询性能风险|无变化|没有生产 SQL 修改；集成测试只调用现有解析逻辑|不作性能验收结论|
|重复代码|有证据|仅增加局部测试替身，没有复制生产实现|未发现需要抽取的生产逻辑|
|安全漏洞|部分覆盖|cookie 属性、服务端撤销、错误不泄露断言；秘密边界扫描通过|浏览器实际退出流程尚未验收|
|高风险场景|部分覆盖|过期时间由隔离 MySQL 时钟判定；显式撤销后拒绝授权|本机无 Go/MySQL 运行环境；待远端 Verify 和真实隔离库|

## 发现与处理

未发现本次测试变更导致的生产代码问题。新增 Go 测试尚未在本机执行：本机没有 `go`/`gofmt` 工具；GitHub PR Verify 尚未运行。MySQL 集成测试默认跳过，不能据此宣称真实数据库通过。

## 总结

- 总评：可用（限本次账号退出/过期会话测试变更）
- 阻断项：无；当前 PR head 的 Verify 全部必需步骤成功。
- 非阻断后续项（负责人和关闭条件）：项目维护者在隔离 MySQL 环境运行 `TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation`；关闭条件为专用数据库测试通过并保存结果。
- 未验证/不适用及理由：真实 MySQL 集成测试因未配置隔离数据库而跳过；真实浏览器登录/登出和教师评分条款不属于本次测试改动。CI使用 Go 1.27.4 完成编译和测试，本机仍无 Go 工具链。
- 是否完成独立同伴复核：否；本记录为维护者自审。
