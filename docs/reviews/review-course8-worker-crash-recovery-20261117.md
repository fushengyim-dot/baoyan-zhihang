# 第8课独立worker进程崩溃恢复评审

- 记录编号：2026-11-17-course8-worker-crash-recovery
- 对应 PR / 变更：PR #21 — RabbitMQ未确认投递与独立worker租约恢复
- 被审提交（40位 SHA）：`094e5c1fe5fce4913a8d645d9ff3a5d5263546ae`
- 审核人及角色：维护者自审；自动化发现（GitHub Actions）
- 检查方式与命令：精确代码head Verify run `44033589058`；`go test -v ./internal/adapter -run '^(TestRealIndependentExtractionWorkerCrashRecovery|TestExtractionCrashLeaseHolder)$' -count=1`；另含全量Verify、真实MySQL/RabbitMQ/OCR、秘密边界、评审记录和干净目录复现
- 检查范围（文件/函数/场景）：`extraction_worker_crash_recovery_integration_test.go`；`ExtractionStore.Claim`租约；持久outbox发布；RabbitMQ未ACK重投；进程强制终止；正式worker恢复及原件/结果对账
- 检查日期：2026-11-17
- 总评：可用（仅限独立worker领租约后崩溃恢复场景；提交确认丢失和课程整体仍未通过）
- 未验证/不适用及理由：独立同伴复核未做，本记录为维护者自审；数据库提交回执丢失、真实浏览器、生产吞吐不在本PR范围

## 第一层：七类代码核查

|接口入口|仅增加显式CI集成测试，没有新增产品HTTP接口|生产路由、身份和DTO未变|不适用|
|业务逻辑|真实消息由子进程领取，进程被杀，替代worker重领并运行真实OCR|`TestRealIndependentExtractionWorkerCrashRecovery` PASS，run 44033589058|恢复场景有真实证据|
|数据库操作|只修改随机合成任务的过期时间，检查lease fencing、attempts及输出记录|MySQL测试断言attempts=2且输出恰好一条|通过|
|公共函数|复用现有ExtractionStore、outbox relay及正式worker命令|无新增生产抽象|通过|
|错误处理|子进程退出、超时、错误任务状态或重复结果都会导致测试失败|最终由数据库状态、识别文本和原件哈希判断|通过|
|安全与隐私|使用虚构教师、随机任务ID、合成中文PNG和一次性CI凭据|Verify秘密边界检查成功；未访问真实资料|通过|
|性能|仅测隔离环境恢复正确性，测试时限90秒且手工过期单个租约|没有生产负载或延迟结论|范围明确|

## 第二层：七个评审维度

|需求覆盖|已覆盖|OpenSpec新增的“领取后worker崩溃”场景真实通过；提交结果未知仍单独待验|
|一致性|有证据|处理状态为processing→租约过期→succeeded；消息由恢复worker处理后完成|
|失败路径|有证据|独立消费者强制退出且未ACK，RabbitMQ重新投递；replacement成功处理|
|查询性能风险|范围有限|按唯一随机任务ID读取状态；无生产查询性能推断|
|重复代码|有证据|仅测试夹具新建helper子进程，生产worker与存储实现复用现有代码|
|安全漏洞|有证据|全量Verify秘密边界步骤通过；本PR未新增依赖或外部服务|
|高风险场景|部分覆盖|进程崩溃、持久消息、租约接管、原件保留与单份结果通过；DB commit确认丢失仍开放|

## 发现与处理

- 初次CI发现测试日志格式参数不匹配；修复后完整Verify run `44033589058`成功。另一次首次工作流编辑曾造成命令换行，未被计作测试结果，随后从main工作流重建了有效步骤并重新运行。
- 目标测试日志显示正式worker于3.202秒内恢复；attempts=2、单条待审核结果、真实OCR文本匹配虚构图片，原件哈希/大小校验通过。
- 最终文档head仍须全套Verify成功后方可合并。

## 总结

- 总评：可用（仅针对本次独立worker崩溃恢复验收范围）。
- 阻断项：文档更新后的最终PR head需再次通过所有Verify步骤。
- 非阻断后续项（负责人和关闭条件）：项目维护者继续验证数据库commit确认丢失、真实浏览器全流程及课程逐项标准，分别提供真实环境证据。
- 未验证/不适用及理由：没有独立同伴复核；unknown commit、浏览器验收和生产性能未覆盖。