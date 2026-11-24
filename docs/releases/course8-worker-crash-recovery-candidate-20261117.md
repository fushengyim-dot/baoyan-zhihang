# 第8课独立worker崩溃恢复候选验收记录

- 状态：真实崩溃恢复测试已通过；PR最终文档head复验中，第8课与第1–10课整体未通过。
- PR：#21（尚未合并）。
- 实现代码head：`094e5c1fe5fce4913a8d645d9ff3a5d5263546ae`；Verify run：`44033589058`。
- 环境：GitHub Actions一次性MySQL/RabbitMQ服务、真实Tesseract和合成中文图片；未使用本机、预览或生产数据库。

## 实测结果

1. outbox向隔离RabbitMQ发布持久消息并收到确认。
2. 独立测试进程消费消息、提交processing租约后被强制终止，未发送ACK；RabbitMQ重投同一任务。
3. 测试只把该随机任务的租约时间更新为过期，没有修改生产租约配置。
4. 正式`cmd/extraction-worker`进程收到重投、重新claim并执行真实Tesseract识别；任务在3.202秒内恢复。
5. 日志显示目标测试PASS且无skip；attempts=2、资料记录数=1、状态待审核、识别文本匹配虚构图片、原件哈希和大小一致。完整Verify所有步骤成功。

## 边界与未覆盖

测试创建的随机任务、目录仅属于一次性CI服务。未触碰本机Docker、缓存、旧PR #2、D17/D22或真实资料。数据库提交已成功但客户端未收到确认的unknown-commit场景、真实浏览器、镜像扫描/冷启动及课程1–10完整验收仍开放。文档更新后的最终head还需复跑Verify。