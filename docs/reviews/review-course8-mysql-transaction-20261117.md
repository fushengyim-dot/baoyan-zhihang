# 第8课真实 MySQL 事务与迁移恢复评审

- 记录编号：2026-11-17-course8-mysql-transaction
- 对应 PR / 变更：PR #20 — 真实隔离 MySQL 迁移、租约和 outbox 事务验收
- 被审提交（40位 SHA）：`025a9bc63e1f1ed102e5b3c5677aaefa246ff4e4`
- 审核人及角色：维护者自审；自动化发现（GitHub Actions）
- 检查方式与命令：PR 精确代码 head 的 Verify run `44030253689`；`go test -v ./internal/adapter -run '^(TestRealExtractionMySQLTransactionalBoundaries|TestRealAsyncHTTPMySQL|TestRealExtractionMySQLRabbitOCR|TestRealIndependentExtractionWorkerProcess|TestRealRabbitRestartRedeliversUnackedPersistentMessage)$' -count=1`；全量 Verify 含仓库边界、秘密检查、架构、前后端测试、真实服务联测和干净目录复现
- 检查范围（文件/函数/场景）：`backend/internal/adapter/extraction_mysql_transaction_integration_test.go`；`ExtractionStore.Claim/Complete/Fail`；迁移 007 重试；schema 006 备份恢复；8 路过期租约竞争
- 检查日期：2026-11-17
- 总评：可用（限本次 MySQL 事务/迁移验收范围；课程第8课与第1–10课整体仍未通过）
- 未验证/不适用及理由：独立同伴复核未做，本记录为维护者自审；worker崩溃/未知提交端到端和真实浏览器未在本PR覆盖；无产品页面或生产性能变更

## 第一层：七类代码核查

|接口入口|本次只增加显式隔离CI集成测试，没有新增HTTP接口|没有生产路由、身份或DTO变化|不适用，未改生产入口|
|业务逻辑|测试覆盖迁移失败重试、完成/失败事务和过期租约单赢家|目标真实MySQL测试在run 44030253689通过|本次场景有证据|
|数据库操作|测试执行真实dump/restore、迁移receipt失败重试、完成及outbox回滚|`TestRealExtractionMySQLTransactionalBoundaries` PASS；run 44030253689|本次隔离MySQL路径通过|
|公共函数|复用现有迁移器和ExtractionStore，仅新增测试夹具|目标Go包全量集成命令成功|无新增生产抽象|
|错误处理|触发器注入失败后核对回滚，移除故障后重试|完成状态、outbox和迁移receipt故障路径均通过|本次失败路径有证据|
|安全与隐私|唯一前缀临时数据库、合成数据和大小受限备份|Verify秘密边界检查成功；只用CI一次性MySQL|边界通过|
|性能|8个并发调用竞争同一过期租约，断言仅一个成功|测试设置超时并仅测正确性，不推断生产吞吐|无生产性能结论|

## 第二层：七个评审维度

|需求覆盖|已覆盖|OpenSpec本次迁移、事务和并发场景有对应真实测试；其他课程要求继续开放|
|一致性|有证据|数据库状态与完成/失败/outbox语义由真实MySQL断言核对|
|失败路径|有证据|版本receipt、任务完成和重试outbox均注入失败并核验事务回滚|
|查询性能风险|范围有限|仅使用唯一合成ID与迁移版本查询；没有生产负载基准|
|重复代码|有证据|schema装配/状态读取helper仅限本隔离测试，未复制生产逻辑|
|安全漏洞|有证据|最终验证工作流的秘密边界检查成功；本PR未新增外部服务或凭据|
|高风险场景|部分覆盖|迁移恢复、事务回滚和租约竞争通过；worker崩溃、未知提交仍待后续验收|

## 发现与处理

- 初始实现提交的精确 Verify 已运行目标测试，`TestRealExtractionMySQLTransactionalBoundaries`、真实HTTP/MySQL、真实OCR、独立worker和RabbitMQ重启用例均通过，日志无跳过用例。
- 真实备份从schema 006恢复到独立隔离库；迁移007 receipt故障移除后可重试；完成和outbox失败均未留下半写状态；8路竞争仅一个worker领取租约。
- 本评审之后的文档变更仍须由当前最终 PR head 再跑Verify；文档更新不改变已评审实现，但以最终head检查为合并门槛。

## 总结

- 总评：可用（限本PR声明的真实MySQL事务和迁移恢复场景）。
- 阻断项：最终文档 head 的全部必需 Verify 步骤仍须成功后方可合并。
- 非阻断后续项（负责人和关闭条件）：项目维护者继续完成独立worker崩溃/未知提交、浏览器全链和课程逐项要求；相应场景在真实环境验收通过后再关闭。
- 未验证/不适用及理由：未进行独立同伴复核；课程第8课和第1–10课整体仍未验收通过。