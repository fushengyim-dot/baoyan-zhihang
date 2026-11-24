# 账号会话隔离 MySQL CI 候选记录

- 状态：候选变更；PR #16 的修复版代码检查与真实 MySQL 用例通过。若评审/版本记录更新产生新 PR head，仍须确认该 head 的必需检查通过。不是发布版本，也不表示第 1–10 课整体验收通过。
- 代码提交：`add2a0f4da6c539c691732994e5fef6c4c75e119`（临时 CI MySQL 工作流）；`b8e6c691042ef78105c3f45261c0b54011e3ea05`（缩短测试合成账号 ID）。
- 对应规约：`openspec/changes/2026-11-09-local-account-auth/specs/local-account-auth/spec.md` 的 “Logout or expiry”。
- 变更：GitHub Actions Verify job 使用项目现有固定版本 `mysql:8.4.7` 创建临时数据库；Go 工具链依据 `backend/go.mod` 设置；在专用空库上显式运行会话过期/撤销和轮换两个集成用例。
- 隔离：测试使用合成账号与 token，固定回环地址、专用数据库名和 `ACCOUNT_MIGRATION_ISOLATED=1` 双重校验。无本机数据库连接、生产资料或提交凭据。空密码仅用于一次性 CI service，不可复制到共享或部署环境。

## 已完成检查

|检查|命令/对象|结果|
|---|---|---|
|工作流 YAML 结构|PyYAML 解析 `.github/workflows/verify.yml`，断言 MySQL 镜像、setup-go 与隔离环境配置|通过|
|差异格式|`git diff --check`|通过|
|依赖分层|`python scripts/check_architecture.py`|通过|
|秘密边界|`python scripts/check_secrets.py --history`|通过|

## 首次真实数据库执行与修复

- PR #16 初始 Verify run `44010629544` 在 MySQL 8.4.7 上启动并连接成功。
- `TestIsolatedAccountSessionRotationTransaction` 通过。
- `TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation` 因合成 ID 超过 schema 的 `VARCHAR(36)` 而失败；将测试 ID 前缀缩短为 `life-`，不改断言或生产代码。

## 修复版远端验收

- PR #16 head `47a9501be48267979e27478c4170f655612152f4` 的 Verify run `44011319714` 全部步骤通过。
- MySQL service 健康；定向日志显示 `TestIsolatedAccountSessionLifecycleBoundaryExpiryAndRevocation` 和 `TestIsolatedAccountSessionRotationTransaction` 均 `PASS`，无 skip。
- 同一 Verify 还通过了秘密边界检查、评审记录检查、Go 全量检查与构建、前端 25 项测试/构建、当前版本干净环境复现。
- 评审与候选版本记录更新会产生新的 PR head；合并前仍须确认那个最终 head 的必需检查通过。上述结果只对应列出的 head。

## 待完成的验收

1. 推送私有分支并创建面向 `main` 的 PR。
2. 在 PR 编号出现后更新评审记录；新提交后以新 head 重新执行 Verify。
3. 从精确 head 的日志确认两个目标测试均显示 `PASS`，未被跳过，并确认其余必需检查成功。
4. 无未解决阻断意见后才可合并；合并后记录 SHA 并同步主干。

失败、MySQL 启动不健康、下载超时、测试 skip 或仅有静态检查通过，都不能作为真实数据库验收完成的证据。
