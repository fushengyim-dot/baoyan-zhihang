# 第8课真实异步提取链 CI 候选验收记录

- 状态：候选工作流；PR #17 修复代码上的真实服务测试通过，结果文档提交后的必需检查待结束；不是课程交付版本，也不表示第8课或第1–10课整体验收通过。
- 代码提交：`4811b5a5eae88fdea160f24b54c5b8a82e601f47`（含原件查询修复和回归测试）。
- 对应规约：`openspec/changes/2026-11-16-extraction-worker/specs/teacher-extraction-worker/spec.md`；工作项见同变更 `tasks.md`。
- 变更范围：CI 使用临时 MySQL 8.4.7、Docker 官方 RabbitMQ 4.4.0、系统真实 Tesseract 和临时生成的虚构中文 PNG，定向运行异步 HTTP/MySQL 与提取消费者/RabbitMQ/OCR 两项现有集成测试。
- 隔离：数据库名和 DSN 固定为本机回环上的 `account_migration_test`，需显式隔离开关；RabbitMQ 用户口令由 GitHub run 标识生成，仅供当次临时服务；文件、服务、队列和合成数据限于 CI 作业生命周期。

## 已完成的本地静态检查

|检查|对象/命令|结果|
|---|---|---|
|工作流结构|PyYAML 解析并核对 MySQL/RabbitMQ 版本、OCR 材料路径和目标测试名|通过|
|格式|`git diff --check`|通过|
|依赖分层|`python scripts/check_architecture.py`|通过|
|OpenSpec|`openspec validate --all --strict --no-interactive`|11 项通过，0 失败|
|秘密边界|`python scripts/check_secrets.py --history`|通过|

## 首轮运行结果与修复

PR #17 首轮 Verify run `44014201840` 中，临时 MySQL、RabbitMQ 服务及真实 Tesseract 合成中文烟测成功；`TestRealAsyncHTTPMySQL` 和 `TestRealExtractionMySQLRabbitOCR` 均在 `CheckTeacherOriginal` 查询引用记录时失败，日志显示安全包装后的 `original reference unavailable`。底层 SQL 错误未输出，故具体数据库错误类型未知。

已将原件引用核验改为分开查询：先查已完成资料记录，未找到时再查异步任务记录；新增单元测试覆盖两条路径。修复代码 head `3b24faa9351c52462839870a03ddb721464613ab` 的 Verify run `44015336403` 成功。日志明确显示 Tesseract 5.3.4 实际识别“合成资料”；`TestRealAsyncHTTPMySQL` 和 `TestRealExtractionMySQLRabbitOCR` 均 PASS 且无 skip；干净目录版本复现步骤也成功。当前文档记录提交后会再次运行 PR 必需检查。

## 尚待真实运行的证据

1. 确认结果文档提交后的 PR 精确 head 必需检查成功；工作流要求该 head 的全部门禁为成功。
2. 已完成：修复代码 head `3b24faa9351c52462839870a03ddb721464613ab` 上，MySQL/RabbitMQ、真实 OCR 合成中文测试、两项真实集成测试及干净目录复现均通过。

## 明确不代表已完成

此次联测不覆盖 broker 重启、独立 worker 进程崩溃/恢复、未知提交及断连端到端、浏览器键盘/窄屏、真实性能数据、正式镜像漏洞扫描和课程原始评分条款。对应 OpenSpec 任务仍保持未完成。

