# 第8课 RabbitMQ 重启恢复验收记录

- 状态：本验收子项通过；第8课及第1–10课整体仍未通过。
- PR：[ #19：Verify RabbitMQ restart redelivery for course 8](https://github.com/fushengyim-dot/course-platform/pull/19)
- 被实测实现 head：`234dd7e8e0cc526da00dbffe0f84f56c841ab45e`
- 实测工作流：[GitHub Actions Verify run 44026852382](https://github.com/fushengyim-dot/course-platform/actions/runs/44026852382)
- 测试环境：一次性 GitHub Actions MySQL 与 RabbitMQ 4.4.0 服务；合成消息与随机临时队列；只重启本次 job 中唯一识别出的 RabbitMQ 容器。

## 实际结果

1. CI 校验 RabbitMQ 容器 ID、镜像名和运行状态后，发布器确认发送一条持久消息。
2. 手动确认消费者收取消息并保持未确认；测试重启同一容器，随后确认容器启动时间改变且服务恢复。
3. 新消费者收到正文完全相同的消息，`Redelivered=true`，并成功 ACK；`TestRealRabbitRestartRedeliversUnackedPersistentMessage` 通过，耗时 3.18 秒。
4. 同一 Verify 中，`TestRealAsyncHTTPMySQL`、`TestRealExtractionMySQLRabbitOCR`、`TestRealIndependentExtractionWorkerProcess` 也通过；工作流无跳过测试，全部步骤成功。

本轮曾出现的重连就绪时序和队列删除参数问题已修复；最终运行以精确 head 的真实服务结果为准。合并前仍需对记录更新后的 PR head 再跑 Verify。

## 隔离与影响

该操作只重启 GitHub Actions 的临时 RabbitMQ 服务容器，并只删除测试随机队列；没有重启本机 Docker、访问本地业务数据或清理缓存。

## 仍未验收

worker 在处理中崩溃后的租约恢复、数据库提交结果未知/断连的端到端行为、真实浏览器键盘与窄屏完整业务链、镜像漏洞扫描、冷启动/性能证据，以及课程原始评分条款下的第1–10课整体验收，均未由本项关闭。
