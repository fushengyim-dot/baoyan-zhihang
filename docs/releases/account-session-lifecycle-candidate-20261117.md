# 账号会话生命周期测试候选记录

- 状态：PR #15 检查通过，待按最新 head 合并；不是发布版本，也不代表课程整体验收通过。
- 被核对的代码提交：`92a68f170a5b54e026697110df639fea282fc425`。
- PR 检查提交：`ed357be05ff0c7d7cdac45a21a5b01d95c418985`；GitHub Actions `Verify` run `44008075052` 全部成功。
- 对应规约：`openspec/changes/2026-11-09-local-account-auth/specs/local-account-auth/spec.md` 中 “Logout or expiry”。
- 变更范围：新增 handler 登出成功/失败测试，以及只在显式隔离 MySQL 环境启用的过期/撤销集成测试；未改生产行为或数据库结构。

## 已执行检查

|检查|命令|结果|
|---|---|---|
|差异空白检查|`git diff --check`|通过|
|依赖分层|`python scripts/check_architecture.py`|通过|
|秘密边界|`python scripts/check_secrets.py --history`|通过|
|评审记录格式|`python scripts/check_review_records.py --base origin/main --head HEAD`|通过|
|Go测试、vet及违规注入|PR #15 `Verify` / `compose.test.yaml`|通过；远端 Go 1.27.4 执行|
|前端测试与构建|PR #15 `Verify`|通过，25 项前端测试|
|干净环境启动|PR #15 `Verify`|通过；独立环境健康检查中 MySQL/Qdrant 均为 up|
|真实数据库过期/撤销|`TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation`|未运行；需显式设置隔离 MySQL 环境变量|

此次检查不能代替真实浏览器登录、真实 MySQL 过期/撤销测试、MySQL迁移/并发、RabbitMQ恢复、真实OCR、镜像冷启动或第1–10课整体验收。
