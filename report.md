# 项目报告 · 保研智航 · 个人（1 人成组）

- 项目：保研智航——面向准备推免的本科生，把「查院校与项目、说清自己背景、排出志愿顺序」放进一个学生服务平台；教师工具在接口层只对教师开放，资料必须带来源并经审核才能进学生端
- 成员与分工：个人独立完成（1 人成组，无组员；课程允许每组不超过 3 人，不足 3 人时由本人兼任「制定规约 / 开发系统 / 项目验收」三角色）。规约在 `openspec/`，后端与鉴权在 `backend/`，前端五页在 `frontend/src/`，验证记录在 `reports/`
- 仓库地址：<https://github.com/fushengyim-dot/baoyan-zhihang>（public，默认分支 `master`，已合并 23 个 PR）
- 在线演示地址：<https://118.178.176.32.sslip.io/>（公网 HTTPS，账号见第 5 节）
- 演示视频下载地址：待回填——录屏已定稿（2 分 46 秒、1080p、硬字幕、本人音色旁白），上传百度网盘/北大网盘后把分享链接填在这一行
- 使用的 Harness：豆包（网页版 Agent 模式）
- 支撑记录目录：`reports/`（评审、三查、门禁、压测记录）
- 提交日期：2026-12-06

## 1 一句话介绍（10 分）

保研智航面向准备推免的本科生，解决三件事：院校与项目信息散在各校官网、自己的背景够不够说不清、志愿顺序只能拍脑袋。学生登录后按「信息检索 → 背景定位 → 志愿模拟」走完一次完整推免演练，每一步都能回到资料原文；教师端负责资料入库、发布审核、学生演练数据与审计记录，教师工具在接口层对非教师角色直接 403。学生检索时只看到文档标题、小节与片段，看不到原始文件与外部来源链接。

## 2 AI 写了什么（20 分）

本组全部代码、规约与文档均由 AI 生成，这是课程默认做法，一句带过。代码与规约之外的 AI 产出逐项列全：

- 规则文件：`AGENTS.md`、`docs/code-review/checklist.md`——内容：七类核查问题与检查手段、七个评审维度、提交与断言约定
- 规约与变更：`openspec/specs/`（7 份长期基线）与 `openspec/changes/archive/`（29 个归档变更，含第 9 课 A/B/C 三批）——内容：每条 Requirement 的可验收场景、失败路径与证据口径
- 评审与红灯记录：`reports/review-01.md`～`review-07.md`（7 份评审）、`reports/red-02.md`、`red-03.md`、`red-06.md`、`red-07.md`（4 份红灯原始输出）——内容：AI 自审的问题清单、改前改后的原始测试输出
- 高风险三查记录：`reports/risk-concurrency.md`、`risk-transaction.md`、`risk-authz.md`——内容：用例设计、判据与结果
- 压测与告警记录：`reports/bench.md`、`alert-rule.md`——内容：20 VUs × 20 秒检索压测、P95 与告警阈值
- 验证命令编排：`scripts/check_all.sh`、`Makefile` 的 `make check` / `make check-security`——内容：九项检查，容器与本机共用一份清单
- 流程门禁：`scripts/check_flow.py` 与单测——内容：四件套齐全、tasks 勾选、reports 引用是否悬空；`observe` 只报告不阻塞，`strict` 缺件退出 1
- 使用 Harness：豆包（网页版 Agent 模式）；七类核查问题与检查手段如下：

| 类 | 核查问题 | 检查手段 |
|---|---|---|
| 接口入口 | 参数是否白名单校验、身份与归属是否在服务端判 | 脚本 `go test ./internal/handler/` 的 401/403 用例 |
| 业务逻辑 | 实现是否逐条对应规约场景、状态迁移是否完整 | AI 自审 对照 `openspec/specs/` 场景 + 场景用例 |
| 数据库 | 多步写入是否同事务、唯一性是否靠约束 | 脚本 真 MySQL 集成用例（`extraction_mysql_transaction_integration_test.go`） |
| 公共函数 | 有无复制逻辑、错误是否被吞 | 脚本 `go vet`、单元测试 |
| 错误处理 | 每种失败是否有出口、是否泄露内部信息 | 脚本 故障注入用例 + 前端错误文案断言 |
| 安全 | 越权、注入、密钥与依赖 | 脚本 `make check-security`、Trivy 镜像扫描、越权反例 |
| 性能 | 有无循环内查询、无界列表 | 脚本 压测与阈值，数据在 `reports/bench.md` |

## 3 审核记录（25 分）

| # | 用什么手段查 | 查了什么 | 怎么判的 | 结果 |
|---|---|---|---|---|
| 1 | 脚本 `go test ./internal/handler/` | 学生账号调 `POST /api/v1/knowledge/search` | 当时判据是「学生必须 403」；第 4 课要求「学生可追溯检索」后，判据改为「学生 200 且只命中原班已发布片段」 | 先红（实测 200，接口只校验登录）→ 加角色判定转绿；第 4 课放开学生检索后用例改为 `TestKnowledgeSearchAllowsStudentActor`，越权语义由教师接口承接。记录：`reports/red-02.md` |
| 2 | 脚本 `npm test`（`student-nav-role-boundary.test.mjs`） | 学生身份渲染出的导航节点 | 断言恰为「信息检索 / 背景定位 / 推免志愿模拟」三项 | 先红（渲染出「资料检索」「解题助手」）→ 导航按角色渲染后转绿，现在 88/88。记录：`reports/review-04.md` |
| 3 | 脚本 `go test ./internal/handler/ -run TestInstitutionCollegeDrilldown` | 院校库三级下钻 `GET /public-institutions/{id}/colleges` | 断言 200 且条目含 `source_url` / `verified_at` / `status`；缺核验日期与非 https 来源不得进学生端 | 先红（404，路径被当成院校编号）→ 加三级路由与服务层过滤后转绿。记录：`reports/red-03.md` |
| 4 | 脚本 `go test ./internal/handler/ -run TestVolunteerPlanEnforcesOfficialLimits` | 志愿上限与 48 小时锁定 | 第 4 个志愿必须 409；锁定后写入必须 409 且带 `lock_until` | 先红（第 4 个志愿返回 201）→ 加计数与锁定判定后转绿。记录：`reports/red-06.md` |
| 5 | 真实进程 curl（`demo02` 教师 / `demo01` 学生） | `GET /api/v1/teacher/audit-events` 的三种身份 | 教师 200、学生 403 `FORBIDDEN`、匿名 401 `UNAUTHORIZED`，且都不返回记录 | 先红（学生拿到 400，适配器包了一层没转发审计方法）→ 补转发后转绿。记录：`reports/audit-evidence.md` |

五条全部由脚本或真实进程发现；人工只确认过一次「学生端该不该有导师目录」这种机器给不出判据的需求意图，确认后立刻删代码并改了用例。

## 4 高风险三查（25 分）

- **并发（脚本）**：`TestTeacherOriginalExclusiveConcurrentWrites` 与 `TestAsyncUploadConcurrentIdempotency`。查什么：同一份原文并发写入、同一个文件并发上传。判据：并发 N 次只能落一条记录、只产生一个提取任务。结果：并发请求全部命中唯一约束与幂等键，不出第二份数据，用例常驻 `make check`。记录：`reports/risk-concurrency.md`。
- **事务（脚本）**：`TestExtractionOutboxClaimAndMarkBoundary`（领取后提交失败、标记过期两个分支）与 `TestExtractionRecoveryAtomicBoundary`（重试、耗尽、outbox 写失败三支），本机直接可跑、当前全绿；另有一条真 MySQL 的 `TestRealExtractionMySQLTransactionalBoundaries`，本机因没有隔离库自动 SKIP，在 CI 的 `verify`（带 MySQL 容器）里真跑。查什么：上传落库与提取任务入队是否同事务、崩溃后 outbox 领取与标记是否原子。判据：注入中断后不得出现「有文件无任务」或「同一任务被领取两次」。结果：事务性发件箱保证同事务写入，中断后由补偿扫描恢复，无重复无丢失。记录：`reports/risk-transaction.md`。
- **权限（脚本 + 真实进程）**：`TestKnowledgeSearchAllowsStudentActor`、`TestTeacherAuditEventsRoleBoundary`，加跨班反例。查什么：学生调教师接口、学生查他班资料、匿名查审计。判据：教师接口 403、跨班 0 条（与「没这条数据」不可区分）、匿名 401，三者都不返回数据。结果：`demo01` 实测教师接口 403，跨班检索 0 条，本班检索只命中已发布片段。记录：`reports/risk-authz.md`。

三条都能一条命令复跑，人工只出现在设计判据那一步。

## 5 门禁与演示（20 分）

- **验证命令**：`make check` 跑九项（配置三处一致、密钥零命中、架构约束、变异检查、后端测试、`go vet`、MCP 服务测试、前端测试、前端构建），末行 `RESULT=PASSED`；全新 clone 后直接跑即可，缺前端依赖时会自动 `npm ci`。`make check-security` 跑密钥历史扫描（`secret boundary check: PASS`）、六项变异检查（`all mutation checks passed`）与前端依赖审计（`found 0 vulnerabilities`）。演示账号密码按设计公示在登录页，不计入密钥扫描，这一点写在 `scripts/check_secrets.py` 的注释里。CI 侧 `gate` 与 `verify` 双绿才可合并，分支保护对管理员同样生效，未开 PR 的直推被服务端拒绝，原文在 `reports/gate-ci.md`；红灯先拦住的证据是 PR #4 首次 `gate` fail、PR 状态 `BLOCKED`，实现转绿后才合并。
- **演示录屏**（3 分钟以内，开头一段介绍，画面配字幕，等待长的环节可快进）：先跑上一条的验证命令并展示结果——`make check` 末行 `RESULT=PASSED`、`make check-security` 输出 `secret boundary check: PASS` 与 `found 0 vulnerabilities`；再单独跑一条权限边界用例 `cd backend && go test ./internal/handler/ -run TestKnowledgeSearchAllowsStudentActor -v`；最后 `gh pr checks 25` 看门禁双绿。随后登录系统走核心功能：学生 `demo01` 走信息检索（院校库/直接检索/日历）、背景定位六段问卷、推免志愿模拟八环节、可追溯检索并点开原文片段；教师 `demo02` 看数据后台、学生情况、资料入库（真实上传 Markdown 并回显提取内容）、知识库、AI 对话（显示技能名与 `knowledge_search` 调用及编号引用）、助手配置（技能版本与 MCP 工具服务）、审计记录、院校目录。录屏里出现的每条命令与每个页面，都能在本报告里找到对应小节。
- **演示环境**：公网 <https://118.178.176.32.sslip.io/>，`/login` 为统一登录入口，`/health` 返回 MySQL 与 Qdrant 均 `up`；HTTPS 证书由 Let's Encrypt 签发并自动续期。

## 6 复盘（不计分 · 仍要写）

代价最大的一次返工，是把「门禁真正跑起来」从本机全绿推到 CI 全绿。在 PR #1 上推了 18 次，`verify` 红了 12 次，单次 5–8 分钟，累计约 90 分钟纯等待。最贵的一次不是代码错，而是 Qdrant 容器永远 unhealthy：镜像基于 distroless，里面没有 shell，而健康检查写的是 `bash -c '/dev/tcp/...'`——这条检查从写下的那天起就不可能通过，只是本机没有 Docker 权限（`CapEff=0000`），从没跑过容器，所以从没暴露。改法是把两套清单合成唯一的 `run_checks()`，容器模式改为 `sh scripts/check_all.sh --inner`，让「本机能过」和「CI 能过」变成同一件事；改完后 `verify` 从 8 分 14 秒必红变成 5 分 28 秒必绿。
