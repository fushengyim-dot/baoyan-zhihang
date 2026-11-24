# 第8课异步上传提交结果不确定评审

- 记录编号：2026-11-17-course8-async-unknown-commit
- 对应 PR / 变更：PR #22 — MySQL提交请求/响应丢失后的异步幂等恢复
- 被审提交（40位 SHA）：`2425adf6dfcf09cca05206f9921ba29124cccb6c`
- 审核人及角色：维护者自审；自动化发现（GitHub Actions）
- 检查方式与命令：精确代码head Verify run `44036753137`；`go test -v ./internal/adapter -run '^(TestRealExtractionMySQLTransactionalBoundaries|TestRealAsyncHTTPMySQL|TestRealAsyncHTTPUnknownCommitRecovery|TestRealExtractionMySQLRabbitOCR|TestRealIndependentExtractionWorkerProcess|TestRealIndependentExtractionWorkerCrashRecovery|TestExtractionCrashLeaseHolder|TestRealRabbitRestartRedeliversUnackedPersistentMessage)$' -count=1`；全套Verify含秘密边界、架构、前后端测试、真实服务及干净目录复现
- 检查范围（文件/函数/场景）：`extraction_async_unknown_commit_integration_test.go`；`TeacherAsyncUpload.Submit`幂等恢复；真实MySQL COMMIT请求和回执丢失；task/outbox/original一致性；worker崩溃用例的消息隔离
- 检查日期：2026-11-17
- 总评：可用（限异步上传提交结果不确定与幂等恢复场景；第8课和第1–10课整体未通过）
- 未验证/不适用及理由：独立同伴复核未做；worker完成业务结果后的COMMIT回执丢失未覆盖；浏览器页面及生产吞吐未覆盖

## 第一层：七类代码核查

|接口入口|通过已存在的异步上传HTTP入口验证，无生产接口变更|原教师认证与same-origin检查仍启用|本次入口不变|
|业务逻辑|COMMIT前丢失返回503但留原件；COMMIT成功回执丢失时按幂等键找回任务并返回202|两条真实MySQL/socket路径都PASS|通过|
|数据库操作|通过本机一次性代理连接GitHub Actions临时MySQL，分别丢弃COMMIT请求/服务端响应|task与outbox唯一计数正确，实测PASS|通过|
|公共函数|复用现有异步上传服务、`ExtractionStore`、原件stager与已存在commit故障代理|未改生产抽象|通过|
|错误处理|提交前故障不误报接受；提交后故障可从持久任务恢复；重放返回同一ID|两条故障路径和status接口均PASS|通过|
|安全与隐私|随机合成教师/key、虚构PDF内容；代理只转发到runner loopback MySQL|Verify秘密边界成功，无真实资料|通过|
|性能|只证明正确性；目标测试0.10秒，不作为生产性能结论|没有生产负载基准|范围明确|

## 第二层：七个评审维度

|需求覆盖|已覆盖|异步intake提交前丢失与提交后回执丢失场景有真实MySQL测试|
|一致性|有证据|HTTP返回、持久task/outbox、文件原件和status查询互相对应|
|失败路径|有证据|COMMIT request未达数据库返回503并保留文件；commit成功但确认丢失返回同一202任务|
|查询性能风险|范围有限|通过教师ID和幂等key的唯一业务查询；无生产负载推断|
|重复代码|有证据|复用已有TCP故障代理，新增异步链集成用例；崩溃用例现在仅发布自身消息避免跨测试抢占|
|安全漏洞|有证据|精确head Verify秘密边界与前端后端检查通过；不据此声称零漏洞|
|高风险场景|部分覆盖|异步入队COMMIT确认不确定、原件保留与唯一task/outbox已通过；worker完成事务确认丢失仍开放|

## 发现与处理

- 真实MySQL测试明确观察到COMMIT前请求丢失时task/outbox为0且原件保留；同key重试产生一份task/outbox。
- 真实COMMIT到达MySQL但响应被代理丢弃时，API读取数据库中的任务、验证原件后返回202；相同key重放仍返回同一task ID且记录各一份。
- 初轮综合运行发现相邻测试遗留outbox会被另一个broker测试消费；已改为每项测试使用自身随机消息和outbox状态，最终精确head目标测试和全量Verify成功。预期的MySQL连接EOF日志来自故障注入。

## 总结

- 总评：可用（仅限本PR声明的异步上传commit确认丢失与幂等恢复）。
- 阻断项：无。本评审记录与发布记录所在的最终文档head `d6e7cb3b673699f3ac38995ec29e32ec71da2eac` 的 Verify run `44037723167` 全部必需步骤成功。
- 非阻断后续项（负责人和关闭条件）：项目维护者继续验收worker结果提交commit未知、教师真实浏览器完整生命周期及课程逐项标准。
- 未验证/不适用及理由：无独立同伴复核；真实浏览器、worker业务结果commit确认丢失、镜像和整体验收未覆盖。