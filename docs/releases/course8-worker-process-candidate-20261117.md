# 第8课独立消费者进程验收记录

- 状态：本子项真实验收通过；不代表第8课完整通过或第1—10课整体通过。
- PR：#18；待文档提交后的精确head再执行最终Verify。
- 代码实测head：`619c59bc4b53e7c1d64f24fc5642baa63b183a21`。
- 真实联测运行：GitHub Actions Verify `44023590724`，全部步骤成功。
- 环境：GitHub Actions临时Ubuntu job；MySQL 8.4.7、RabbitMQ 4.4.0临时服务；真实Tesseract与生成的虚构中文PNG；独立进程使用仅对测试数据库授权的一次性账号。
- 资料范围：虚构教师账号、合成任务、临时原件目录和随机队列；不使用真实个人资料或OCR替身。

## 验收证据

|检查|结果|
|---|---|
|工作流结构、仓库/秘密边界、评审记录、架构、前端与OpenSpec检查|Verify `44023590724` 全部通过|
|隔离MySQL账号与真实服务启动|MySQL/RabbitMQ健康，worker账号只获测试库权限|
|真实OCR|Tesseract对CI生成的合成中文图像识别成功|
|异步HTTP与MySQL|`TestRealAsyncHTTPMySQL` PASS（0.08秒）|
|同进程真实MySQL/RabbitMQ/OCR|`TestRealExtractionMySQLRabbitOCR` PASS（0.23秒）|
|独立操作系统worker进程|`TestRealIndependentExtractionWorkerProcess` PASS（4.02秒）；独立二进制处理outbox消息|
|任务行为|状态为pending→processing→succeeded；attempts=1；仅一条待审核结果；提取内容含预期合成中文|
|原件对账|原件大小与SHA-256核对通过|
|过程日志|worker只连接一次，stderr为空；最终测试摘要 `# skipped 0`|
|干净目录复现|`scripts/verify_release.py` 成功，依赖服务均健康|

## 问题修复记录

- 第一轮：评审记录格式检查未通过，代码测试未启动；补齐评审字段后重验。
- 随后一次：Go编译发现未使用变量；移除后重验。
- 独立进程最初在约92秒后才处理成功。新增安全阶段日志和任务状态观察后，定位为前序集成测试遗留的租约占用outbox夹具。两项前序测试现只清理自己生成的outbox行；独立进程验收将时限设为60秒（短于90秒租约）并断言只领取一次。修复后测试4.02秒完成。

## 本子项未覆盖

RabbitMQ重启和重复投递、worker处理中崩溃后的恢复、数据库提交结果未知/连接断开端到端、教师页面真实浏览器键盘与窄屏、镜像漏洞扫描、冷启动稳定性/负载性能以及课程原始评分条款和第1—10课整体验收，均未由本记录关闭。

