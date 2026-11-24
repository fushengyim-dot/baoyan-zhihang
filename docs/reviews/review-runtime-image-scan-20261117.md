# Runtime container image scan review

- 记录编号：runtime-image-scan-20261117
- 对应 PR / 变更：PR #29，runtime image vulnerability scan
- 被审提交（40位 SHA）：`4a4c5a8c57327db00a9d1c6b1c5c561204d32899`
- 当前验收运行：GitHub Actions Verify 44225290147，全步骤成功；文档提交后仍需最终 head 复验。
- 审核人及角色：维护者自审与自动检查；没有独立同伴复核。
- 检查方式与命令：对照运行镜像扫描 OpenSpec；审核 Dockerfile、Qdrant 入口包装器及测试、Compose 和 Verify workflow；查看精确 run 日志、镜像 ID、扫描摘要；CI 执行历史秘密扫描、差异检查和全流程Verify；GitHub核验仓库private、PR open且未合并。
- 检查范围（文件/函数/场景）：docker/qdrant.Dockerfile、backend/cmd/qdrant-entrypoint/main.go与main_test.go、Compose、Verify中的五类扫描、Qdrant服务烟测及数据库/浏览器/版本复现步骤。
- 检查日期：2026-11-18
- 总评：本批代码范围内可用；加入评审和发布记录后的最终head仍待完整Verify。
- 未验证/不适用及理由：独立同伴复核和真实OOM注入未进行；无生产负载证据；课程原始评分材料及第1–10课整体验收不属于本PR已证明范围。

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论|
|---|---|---|---|
|接口入口|没有新增应用 HTTP 接口；Compose 构建固定项目 Qdrant 标签。Go 入口将参数和环境原样传给官方 Qdrant 二进制。|Verify 44225290147 派生镜像 Compose 启动及HTTP烟测通过；上游静态文件与库路径依据 Dockerfile、ldd 输出核实。|已覆盖本批范围。|
|业务逻辑|只在显式开启恢复选项、Qdrant 返回137且初始化标记不存在时重启一次并加上游 recovery mode。|单测覆盖关闭恢复、已初始化不重启、恢复模式环境替换及其他错误码不重启；真实服务也启动通过。|已覆盖；真实OOM注入未做。|
|数据库操作|应用 SQL/迁移不变；MySQL 运行镜像改为与 CI 一致的自定义派生镜像。|同一 Verify 中隔离空库/旧库迁移、会话、真实异步任务及账号 Compose 生命周期通过。|已覆盖本批运行合同；不声称迁移设计之外的恢复能力。|
|公共函数|Qdrant 入口包装器使用 Go 标准库，环境键替换不留下重复值。|四个入口单元测试通过，镜像构建编译成功。|已覆盖。|
|错误处理|任一扫描失败和Qdrant启动/烟测失败均阻断 Verify，不忽略漏洞。|此前镜像真实扫描和构建失败均如实失败；本次五扫描与所有后续步骤通过。|已覆盖。|
|安全与隐私|不抑制 HIGH/CRITICAL；镜像扫描在一次性 runner，服务用临时凭据和合成资料。|五个镜像扫描零项 HIGH/CRITICAL；仓库 visibility=private；秘密检查与工作流边界步骤成功。|已覆盖扫描范围；扫描不等于全量安全认证。|
|性能|变更只影响 Qdrant 镜像体积和CI构建/扫描时间；无产品吞吐声明。|干净目录复现用时17.37秒；此数值为该runner该次冷启动复现时间，不是性能达标阈值。|部分覆盖；没有生产负载数据。|

## 第二层：七个评审维度

|维度|结论|依据与剩余边界|
|---|---|---|
|需求覆盖|部分覆盖|Verify 44225290147完成Qdrant服务烟测、五镜像扫描和后续浏览器/Compose/发布复现；课程1–10仍未验收。|
|一致性|有证据|派生镜像使用官方Qdrant v1.20.2的程序、配置、静态资源、SBOM和ldd运行库；Compose、CI使用同一 Dockerfile。|
|失败路径|有证据|真实扫描/构建失败会阻断；入口返回码及恢复条件有单元测试；扫描数据库下载成功。未人工断网诱发下载失败。|
|查询性能风险|不适用|无应用查询或索引改动。|
|重复代码|已覆盖|只新增一个入口包装器和镜像定义；未发现重复实现。|
|安全漏洞|有证据|Trivy 0.70.0 / Action SHA 固定；API、Web、MySQL、派生Qdrant、RabbitMQ的OS与库目标均无HIGH/CRITICAL。|
|高风险场景|部分覆盖|真实 MySQL、OCR、异步 worker、教师及账号浏览器、Compose、干净复现通过；没有真实OOM故障注入、独立同伴复核或生产负载测试。|

## 发现与处理

- Qdrant v1.15.5 曾报告193项HIGH和10项CRITICAL；升级到上游v1.20.2后仍有47项HIGH。未通过忽略规则处理。
- CI首次验证派生镜像时发现静态界面源路径错误，导致构建失败；使用官方v1.20.2 Dockerfile确认产物位于/qdrant/static，并从真实ldd输出补齐运行库后重验。
- 为保持第三方成分可追溯，最终镜像同时复制官方 qdrant.spdx.json。
- 当前最终镜像 Qdrant扫描为Debian 13.7、Node.js、Go入口、Cargo SBOM目标全部0；其他四类镜像各自目标也均0 HIGH/CRITICAL。完整证据见 docs/releases/runtime-image-scan-20261117.md。
- 评审记录按代码head记录；加入本文件后须在最终head重复完整 Verify，不能引用代码head的成功替代最终head复验。

## 总结

- 当前代码head审查结论：本批镜像扫描和服务验收有证据，未发现当前范围阻断问题；记录文档更新后的最终head复验尚待完成。
- 未解决范围：第1–10课整体验收仍开放；课程原始评分条款尚未提供；本批没有独立同伴评审。
- 是否完成独立同伴复核：否。
