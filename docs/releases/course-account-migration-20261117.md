# 账号迁移隔离验收记录

## 范围

- OpenSpec：`openspec/changes/2026-11-09-local-account-auth` 4.3 与新增 4.7。
- 变更：空数据库首次建表及重复迁移；从版本001旧结构升级，保留合成账号、旧会话、profile 和 report。
- 实现提交：`cb6fa9db13e099919ac424e5a5702af140ef7c9f`。
- 隔离：测试在 CI MySQL 服务里创建带随机后缀的一次性数据库；清理只删除该测试生成的数据库。测试拒绝非固定本机 CI DSN 或未显式置 `ACCOUNT_MIGRATION_ISOLATED=1` 的运行。
- 原预览库、本机数据卷、真实资料和生产库均不在范围内。

## 本地验证

- `git diff --check`：通过。
- `openspec validate 2026-11-09-local-account-auth --strict --no-interactive`：通过。
- `python scripts/check_architecture.py`：通过。
- `python scripts/check_secrets.py --history`：通过。
- `python scripts/run_course_acceptance.py`：**INCOMPLETE**。OpenSpec 11/11、架构和秘密历史扫描通过；Go测试/vet及部分变异检查因本机无Go未运行；前端测试/构建因干净副本无React/TypeScript依赖未通过；npm audit 因受限环境无法连接本地代理端口未完成。未把总控不完整写作通过。
- Go 集成测试：本机未安装 Go，未运行；将由 PR Verify 在隔离 MySQL 中明确执行两个迁移用例。

## 远端验证

- PR：#26，私有仓库 `fushengyim-dot/course-platform`。
- 迁移实现/CI精确测试head：`ea25318316198ad442ae5d88a1326c3a465bd4f5`。
- Verify run `44088034584`：全部步骤成功，干净环境复现通过，评审记录检查通过，npm依赖扫描 `found 0 vulnerabilities`。
- 隔离 MySQL 迁移步骤明确显示 `TestIsolatedAccountMigrationRepeat` PASS（0.24秒）和 `TestIsolatedAccountLegacyUpgrade` PASS（0.15秒）；迁移命令退出成功。相邻账号授权、session、真实异步/队列/OCR、浏览器流程均通过，异步集成未跳过（`# skipped 0`）。
- PR 讨论、评论与评审列表均为空；本次代码复核由维护者自审和自动检查构成，不冒充独立同伴评审。
- 评审/发布记录提交仍将在此测试head之上提交，随后须对最终PR head再运行Verify。

## 限制

该批次只验收迁移隔离和旧行保留，不表示账号登录/删除/重启 Compose 流程完成，不代表课程第1–10课整体验收通过。应用只保留旧合成账号/会话和 profile/report 数据；未从旧演示身份推造凭据或认证会话。
