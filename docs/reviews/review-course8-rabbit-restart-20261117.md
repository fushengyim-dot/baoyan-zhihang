# 第8课 RabbitMQ 重启恢复 CI 评审

- 记录编号：2026-11-17-course8-rabbit-restart
- 对应 PR / 变更：PR #19 — https://github.com/fushengyim-dot/course-platform/pull/19
- 被审提交（40位 SHA）：`234dd7e8e0cc526da00dbffe0f84f56c841ab45e`
- 审核人及角色：维护者自审；自动化发现（GitHub Actions Verify）
- 检查方式与命令：GitHub Actions Verify run 44026852382；`go test -v ./internal/adapter -run '^(TestRealAsyncHTTPMySQL|TestRealExtractionMySQLRabbitOCR|TestRealIndependentExtractionWorkerProcess|TestRealRabbitRestartRedeliversUnackedPersistentMessage)$' -count=1`；历史秘密扫描、架构检查、评审记录检查及干净目录复现
- 检查范围（文件/函数/场景）：`.github/workflows/verify.yml`；`backend/internal/adapter/extraction_broker_restart_integration_test.go`；RabbitMQ 临时容器识别、确认发布、未确认投递、服务重启、redelivery 与 ACK
- 检查日期：2026-11-17
- 总评：RabbitMQ 重启与未确认持久消息重新投递这一验收子项通过；PR 文档更新后的新 head 仍须通过 Verify 才可合并
- 未验证/不适用及理由：本子项不涉及业务 MySQL 写入；worker 崩溃后的租约恢复、数据库未知提交/断连、真实浏览器完整链、课程原始评分条款及第1—10课整体验收仍未完成，需分别由隔离故障测试、浏览器证据和原始课程要求确认

## 第一层：七类代码核查

|接口入口|无产品 HTTP 入口变更；仅在显式 CI 验收中运行|真实服务集成测试在 Verify 中显式启动|通过|
|业务逻辑|确认发布持久消息，手动消费且不 ACK，重启后核对相同正文与 redelivery 标记，再 ACK|最终实现 head 的目标测试真实运行 3.18 秒并通过|通过|
|数据库操作|该子项不读写 MySQL|只声明随机 durable 队列；清理仅针对本测试队列|不适用，原因已列明|
|公共函数|发布侧复用 `OpenExtractionRabbit.Publish`；测试消费者只负责观察真实投递并手动 ACK|RabbitMQ 真实服务运行测试通过|通过|
|错误处理|容器 ID、镜像、运行状态均校验；重启、健康等待、AMQP 重连和投递等待均有时限|目标服务无法识别/重启/恢复或消息未投递时测试失败|通过|
|安全与隐私|只对本次 Actions 临时 RabbitMQ 容器执行重启；命令参数不经 shell 拼接|唯一容器与镜像校验、历史秘密扫描和日志检查通过|通过|
|性能|仅验收一条合成消息跨一次服务重启恢复|单次重启和投递结果不构成吞吐、生产时延或容量证明|范围适当|

## 第二层：七个评审维度

|需求覆盖|本子项通过|覆盖 broker 重启期间未确认持久消息的恢复；不代表第8课整体通过|
|一致性|通过|durable queue、持久消息、publisher confirm、手动 ACK 与验收规约一致|
|失败路径|通过|重启目标不正确、健康检查/AMQP 重连超时或消息未恢复均会失败|
|查询性能风险|不适用|本子项没有业务数据库查询|
|重复代码|可接受|复用生产发布器；测试消费者保持最小范围以暴露 AMQP redelivery 标志|
|安全漏洞|本批检查通过|PR Verify 的秘密边界、日志和架构检查成功；命令目标限制到唯一的临时服务|
|高风险场景|本子项通过|真实 broker 重启后未确认消息被重新投递；消费幂等、worker 崩溃与未知提交仍另行验收|

## 发现与处理

- 最终验收前发现 RabbitMQ 的内部 ping 先于 AMQP 监听端口就绪；已加入有界 AMQP 重连。此前的 `QueueDelete` 参数不匹配也已修复。精确实现 head 的最终运行通过。
- 文档提交后的首次 Verify 在评审记录结构校验处失败：检查器要求模板字段、`发现与处理` / `总结` 标题及精确的“一致性”表格行。该失败发生在后续测试启动前；本次按仓库模板修正记录后重新触发完整 Verify。

## 总结

- 总评：需要修改（仅指文档更新后的 PR head 尚待新一轮 Verify）；本次 RabbitMQ 子项的真实运行结果通过。
- 阻断项：文档修正版精确 PR head 的 Verify 必须成功；确认后才可合并。
- 非阻断后续项（负责人和关闭条件）：项目维护者继续补齐 worker 崩溃恢复、未知数据库提交、真实页面以及逐课验收；以各自真实测试和课程条款证据关闭。
- 未验证/不适用及理由：独立同伴复核未做，故本记录为维护者自审；MySQL 操作和查询性能不属于该子项。其余课程缺口如本记录顶部所列。
