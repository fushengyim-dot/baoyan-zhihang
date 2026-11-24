# 运行镜像漏洞扫描候选验收记录

- 状态：代码 head 与第一版完整验证记录 head 均已通过全流程 Verify；本次记录细节更新后仍须对更新后的 PR head重跑 Verify。
- PR：#29，保持 open；尚未合并。
- 代码 head：4a4c5a8c57327db00a9d1c6b1c5c561204d32899。
- Verify：代码 head run 44225290147成功；文档 head 045c94fcd0e35791f419ea3e6bc4368a3a8f8beb 的 run 44227112794也成功，所有必需步骤通过且无跳过；本轮记录更新后要复验新 head。
- 扫描器：Trivy 0.70.0；Trivy Action v0.36.0 固定于 commit ed142fd0673e97e23eac54620cfb913e5ce36c25。
- 漏洞库：代码 head run 于 2026-11-18 02:49:42 UTC 从 mirror.gcr.io/aquasec/trivy-db:2 开始下载，02:49:59 UTC 报告下载成功。后续 run 日志没有打印数据库构建时间或下载/缓存恢复状态，故该次扫描的数据库内部时间戳未知。
- 检查范围：Trivy vulnerability scanner，OS 与应用库，门槛 HIGH/CRITICAL；发现或扫描/数据库错误均使检查失败。
- 隐私：全部镜像构建、扫描、数据库、队列和浏览器检查均在一次性 GitHub 托管 runner；仅使用合成教师和虚构资料。未启动本机 Docker，未修改或清理本机缓存、卷、磁盘；远端仓库核对为 private。

## 实际镜像和扫描结果

|用途|本次扫描镜像|runner 镜像 ID / 摘要|结果|
|---|---|---|---|
|API|course-platform-api:platform-account-44227112794-1|sha256:062e79f2b5a5db5d9d2e8d033868254ec33c14cf19fc33cd6d0c07ffd4b16203|Go binary：0 项 HIGH/CRITICAL|
|Web|course-platform-web:platform-account-44227112794-1|sha256:4f8f395ec323f2e586e0a503c3581b38cd3129d702cc22e3c61aa4c6b17374b3|Alpine 3.24.4：0 项 HIGH/CRITICAL|
|MySQL|course-platform-mysql:platform-account-44227112794-1|sha256:7aeb5d1143da08aea40520a1820c606d097511b0131534154933e00173f5b698|Oracle Linux 9.8 与 gosu：均为 0 项 HIGH/CRITICAL|
|Qdrant 派生运行镜像|course-platform-qdrant:platform-account-44227112794-1|sha256:403247766cfbfa89920d18acb4bc0e34120676dd6c767dff6465fa54cb88e77b|Debian 13.7、Node.js、入口程序和 SPDX 中 Cargo 清单：均为 0 项 HIGH/CRITICAL|
|RabbitMQ|rabbitmq:4.4.0|sha256:a4388a23759363881fbe5d2824296d8651299d876fcd1faf0d7f913dab9e3587；registry digest rabbitmq@sha256:1166559c9e77b0208b9d96bfaf265ddbdd491ce3cebb8cf990aabe9274f16d2c|Ubuntu 26.04 与 pebble：均为 0 项 HIGH/CRITICAL|

Qdrant 上游构建输入为 qdrant/qdrant:v1.20.2，runner 日志解析到 digest sha256:d277592721d2e3b73f9b797b53cf05e6a5bb2134f6d13fdbda4ca51782afbcac。最终运行镜像保留了官方程序、配置、/qdrant/static 静态网页、qdrant.spdx.json 软件物料清单及其 ldd 列出的运行库。Trivy 报告的镜像内漏洞目标均为零；这只是本次数据库快照与 HIGH/CRITICAL 门槛的结果。

## 同一 Verify 的行为验收

- 隔离 MySQL 构建、迁移、会话、异步 HTTP/worker 与真实 OCR 测试通过。
- 教师资料浏览器流程通过；账号模式真实 Chrome 流程通过，包含注册、错误密码、API 故障恢复、键盘操作、改密、资料/报告及退出、375px 窄屏。
- 派生 Qdrant 镜像完成 Compose 启动及 HTTP 服务烟测。
- 五类镜像扫描在代码 head 及文档 head 均通过；文档 head 的扫描镜像ID见上表。
- 账号 Compose 生命周期和独立目录版本复现通过。最终复现输出包含 commit 057a514695fe5929063c2a31174fc80e7b4d6d2e、健康依赖 MySQL/Qdrant、耗时 17.62 秒；这是 PR merge ref 对应源码复现结果，并非 PR head 的 SHA。
- Verify run 44225290147 和文档 head run 44227112794均成功，后者无失败或跳过步骤。实际 run 日志是本批结论来源。

## 失败记录及修复

1. Qdrant v1.15.5 镜像扫描曾发现 193 项 HIGH、10 项 CRITICAL，门禁按设计失败。
2. 官方 v1.20.2 原镜像后来降为 47 项 HIGH、0 项 CRITICAL，仍不满足门槛。
3. 首次派生镜像构建因从不存在的 /static 路径复制静态网页而失败。CI 日志对照上游 Dockerfile后，将源目录修正为 /qdrant/static，并按 ldd 实际结果补齐 libunwind 及 liblzma 运行库；同时修正 ENV 语法并保留上游 SBOM。
4. 修正后的派生镜像实际启动，接口烟测成功，五项扫描均为 0 项 HIGH/CRITICAL。此前失败均保留在历史，不以新成功改写。

## 评审与结论边界

- Qdrant 运行包装器只在启用 QDRANT_ALLOW_RECOVERY_MODE 且子进程以 137 退出、初始化标记不存在时重试一次并设置上游要求的 recovery 环境变量；其余信号与退出码由单元测试覆盖。
- 当前是维护者自审和自动检查，没有独立同伴评审；评审记录已按本批实际结果更新。
- 当前结果只证明上述镜像及服务在该次 Trivy 数据库快照下通过 HIGH/CRITICAL 门槛，不代表没有其他严重度漏洞、未收录漏洞、运行时配置问题或生产安全认证。
- 总目标第1–10课仍未完成：课程原始评分条款、其余课程功能和交付证据仍在内部任务清单中。当前文档更新后的精确 PR head仍须完成完整 Verify，才可合并此 PR。
