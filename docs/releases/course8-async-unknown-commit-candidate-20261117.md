# 第8课异步上传提交结果不确定候选验收记录

- 状态：本批真实MySQL提交边界验收通过；PR最终文档head复验通过。课程第8课与第1–10课整体未通过。
- PR：#22（尚未合并）。
- 实现代码head：`2425adf6dfcf09cca05206f9921ba29124cccb6c`；Verify run：`44036753137`。
- 环境：GitHub Actions一次性MySQL 8.4服务和synthetic teacher/PDF；仅intake测试不执行OCR，实际识别仍由同一Verify的真实Tesseract用例负责。

## 实测结果

1. 代理丢弃COMMIT请求后，接口返回503；检查确认task/outbox未写入，但第一份原件仍保留。相同幂等键重试后只写入一份task和一份outbox，原件均未丢失。
2. 代理把COMMIT请求转发到真实MySQL后丢弃服务端确认；接口从持久库查回已提交任务并返回202。重放返回相同task ID，task/outbox均只有一份，status接口可读取任务。
3. `TestRealAsyncHTTPUnknownCommitRecovery`在run `44036753137`明确PASS且无skip；本次整合测试中的RabbitMQ重启、MySQL事务、OCR、worker crash recovery和独立worker用例也都通过。
4. 实现head run `44036753137` 全套Verify成功，包括评审记录、秘密边界、前后端检查及干净目录复现；最终文档head `d6e7cb3b673699f3ac38995ec29e32ec71da2eac` 的 Verify run `44037723167` 也全部通过。

## 隔离与影响

代理仅在CI runner内连接本次MySQL临时服务；随机合成账号、任务、outbox和PDF字节存于runner临时目录。未连接本机、预览或生产数据库，未触碰本机Docker、缓存、旧PR #2、D17/D22或真实资料。

## 未覆盖

本项不证明worker完成识别后COMMIT确认丢失的结果对账；真实浏览器完整链、镜像扫描/冷启动、课8其余验收和课程1–10整体仍开放。文档更新后的最终head需要再跑Verify。