# 第8课异步并发与队列验收证据

- 状态：已核对本批真实并发、数据库、队列、OCR和独立进程测试的已有证据；课程第8课及第1–10课整体验收未通过。
- 证据来源：PR #22 精确head `8b4b8509c0f73c89bd207da648e89d9722347353`，Verify run `44039083047`；合并SHA `53382146f8c25610f84f49ded176de35f0f44aec`。
- 数据范围：隔离 GitHub Actions MySQL/RabbitMQ、随机合成教师和幂等键、虚构中文图片、真实 Tesseract；无真实教师资料。

## 已验证场景

1. `TestRealAsyncHTTPMySQL` 以4个并发HTTP请求重放同一幂等键，断言全部返回同一任务ID、数据库只保留一条task与一条outbox、原件完整且状态接口可读取。该次CI用时0.08秒。
2. `TestRealExtractionMySQLRabbitOCR` 使用真实MySQL、RabbitMQ和Tesseract验证重复投递及单一待审核结果，OCR匹配合成文字，原件对账通过；该次用时0.24秒。
3. `TestRealRabbitRestartRedeliversUnackedPersistentMessage` 验证未确认持久消息在隔离broker重启后重投；该次用时2.49秒。
4. `TestRealIndependentExtractionWorkerCrashRecovery` 验证消费者进程崩溃后的租约恢复和单一持久结果；该次用时3.06秒。
5. `TestRealIndependentExtractionWorkerProcess` 验证独立worker进程处理隔离任务并完成真实OCR；该次用时6.02秒。
6. 上述测试及真实MySQL事务、异步提交结果未知测试、秘密边界和干净目录复现均在同一最终Verify run成功，日志无目标测试skip。

## 证据边界

这些秒数是一次CI集成测试的运行耗时，样本数为1；它们不是生产负载、吞吐量或p95/p99指标，也不能单独证明课程性能验收达标。测试分别验证HTTP/MySQL并发和broker/worker行为，没有真实浏览器把教师登录、上传、审核、发布、检索、撤回串成一次端到端流程。原始课程评分条款当前不可访问，因此第8课测量指标及阈值待对齐；不得自行补造标准。

## 未完成事项

- 补齐正式课程第8课测量口径后，按原指标采集多次/并发数据并判断是否达标。
- 完成真实教师浏览器键盘、窄屏和上传—审核—发布—检索—撤回验收。
- 完成第1–10课其余条款与安全、镜像、冷启动、回退及交付验收。
