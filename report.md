# 项目报告 · 保研智航 · 个人（1 人成组）

- 项目：保研智航——面向准备推免的本科生，提供院校与项目信息检索、背景定位、推免志愿模拟；学生端只给学生功能，教师工具只对教师开放，院校信息必须带来源
- 成员与分工：个人独立完成（1 人成组，无组员；课程允许每组不超过 3 人，不足 3 人时由本人兼任「制定规约 / 开发系统 / 项目验收」三角色，见第 6 节）。后端与鉴权在 `backend/`，前端五页在 `frontend/src/`，规约在 `openspec/`，验证记录在 `reports/`
- 仓库地址：<https://github.com/fushengyim-dot/baoyan-zhihang>（public，默认分支 `master`）
- 在线演示地址（公网，已配 HTTPS）：<https://118.178.176.32.sslip.io/>（旧入口 `http://118.178.176.32:8080/` 现返回 301，跳到同一地址，不提供明文页面）
- 演示视频下载地址：待录制，上传后回填（见第 5 节状态说明）
- 使用的 Harness：豆包（网页版 Agent 模式）
- 支撑记录目录：[`reports/`](https://github.com/fushengyim-dot/baoyan-zhihang/tree/master/reports)（评审、三查、门禁、压测记录）
- 提交日期：2026-12-06

支撑记录两种形态并存：仓库内的 Markdown（可用 Git 历史查到对应提交）＋ 飞书云文档（答辩时直接投屏）。同一份内容两边都有，链接附在各节末尾。

---

## 1 一句话介绍（10 分）

保研智航面向准备推免的本科生，把「查院校与项目、说清自己背景、整理志愿顺序」放进一个学生服务平台：学生只能看到学生功能，教师工具在接口层对非教师角色直接 403，没有来源的院校信息不进学生端。

## 2 AI 写了什么（20 分）

本组全部代码、规约与文档均由 AI 生成，这是课程默认做法，一句带过。代码与规约之外的 AI 产出逐项列全：

| 产物 | 位置（点开可查） | 内容 |
| --- | --- | --- |
| 规则文件 | [`AGENTS.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/AGENTS.md)、[`docs/code-review/checklist.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/docs/code-review/checklist.md) | 七类核查问题与检查手段、七个评审维度、提交与断言约定 |
| 本期改版规约 | [`openspec/changes/archive/2026-11-29-a-role-navigation/`](https://github.com/fushengyim-dot/baoyan-zhihang/tree/master/openspec/changes/archive/2026-11-29-a-role-navigation) | proposal、`specs/role-scoped-navigation/spec.md`（3 条 Requirement、6 个场景）、tasks、verify |
| 并入基线的规约 | [`openspec/specs/role-scoped-navigation/spec.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/openspec/specs/role-scoped-navigation/spec.md) | A 批 Requirement 成为长期基线，后续变更照它评审 |
| 红灯记录 | [`reports/red-02.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-02.md) | 改代码前后两次测试的原始输出（403 与导航节点） |
| 评审记录 | [`reports/review-04.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/review-04.md) | 三查结论、评审发现三条、验证表、未做项 |
| 门禁记录 | [`reports/gate-ci.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/gate-ci.md) | 手段/判据/结果、18 次 CI 红绿表、分支保护设置与直推被拒原文 |
| 验证编排 | [`scripts/check_all.sh`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/scripts/check_all.sh)、`deploy/checks.Dockerfile` | 本机与容器两种模式跑同一份九项清单 |
| 漏洞豁免清单 | [`.trivyignore.yaml`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/.trivyignore.yaml) | 仅 2 条上游无补丁的 CVE，带理由、影响面与到期日 |
| B 批规约与红灯 | [`openspec/changes/archive/2026-11-30-b-catalog-drilldown/`](https://github.com/fushengyim-dot/baoyan-zhihang/tree/master/openspec/changes/archive/2026-11-30-b-catalog-drilldown)、[`reports/red-03.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-03.md) | 3 条 Requirement（三级下钻/无来源不入学生端/截止后仍可读）＋ 404 红灯原文 |
| B 批评审记录 | [`reports/review-05.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/review-05.md) | 七条验证（含两条故意违规种子被服务端丢弃、拒绝原因落日志） |
| B 批基线 | [`openspec/specs/institution-catalog-drilldown/spec.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/openspec/specs/institution-catalog-drilldown/spec.md) | 归档时把 `source_date` 允许为空的口径写进基线，避免文档与实现不一致 |
| C 批规约与红灯 | [`openspec/changes/archive/2026-12-01-c-positioning-and-simulation/`](https://github.com/fushengyim-dot/baoyan-zhihang/tree/master/openspec/changes/archive/2026-12-01-c-positioning-and-simulation)、[`reports/red-06.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-06.md) | 4 条 Requirement（六段可回退/报告只给区间/复刻官方填报约束/演练声明）＋ 第四个志愿被接受为 201 的红灯原文 |
| C 批评审记录 | [`reports/review-06.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/review-06.md) | 六条验证：六段目录、三档无绝对话术、3 个上限、48 小时锁定、字段边界、前后端回归 |
| C 批基线 | [`openspec/specs/positioning-and-simulation/spec.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/openspec/specs/positioning-and-simulation/spec.md) | 六段问卷、三档区间、志愿锁定与演练声明成为长期基线 |
| flow 规约与红灯 | [`openspec/changes/archive/2026-12-02-flow-process-gate/`](https://github.com/fushengyim-dot/baoyan-zhihang/tree/master/openspec/changes/archive/2026-12-02-flow-process-gate)、[`reports/red-07.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-07.md) | 4 条 Requirement（四件套齐全/勾选可核对/引用记录必须存在/观察版不阻塞）＋ strict 缺件 fixture 退出 1 的探针记录 |
| flow 评审记录 | [`reports/review-07.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/review-07.md) | 六种情形单测、双模式退出码、真实仓库基线扫描、CI 非必需作业配置 |
| flow 基线 | [`openspec/specs/process-gate/spec.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/openspec/specs/process-gate/spec.md) | 流程门禁规则成为长期基线；转必需需单独决议并写明切换依据 |
| 流程门禁脚本 | [`scripts/check_flow.py`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/scripts/check_flow.py)、`scripts/test_check_flow.py` | 扫 `openspec/changes/`：缺件、未勾选、reports 悬空引用；`--mode observe` 退出 0、`--mode strict` 有问题退出 1 |
| 遗留 change 审计 | [`reports/legacy-change-audit.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/legacy-change-audit.md) | 20 个 11 月旧 change 逐个对照代码分 A/B/C 三类归档；B/C 类不并入基线，deferred 项如实留底 |
| 交付流程与范围 | 飞书：[`第11课-交付流程.md`](https://my.feishu.cn/file/BPe7bepHToyfnIxsMAjceL6cnGd)、[`第11课-改版范围-第0步.md`](https://my.feishu.cn/file/AkUybIWceoNao9xANC5cKscInIf) | 九步流程、三记录节点、本期改三处与不做三条 |

七类核查问题与检查手段（口径取自 `docs/code-review/checklist.md`，`AGENTS.md` 已改为指向同一份）：

| 类 | 核查问题 | 检查手段 |
| --- | --- | --- |
| 接口入口 | 参数是否白名单校验、身份与归属是否在服务端判 | `go test ./internal/handler/` 的 401/403 用例 |
| 业务逻辑 | 实现是否逐条对应规约场景、状态迁移是否完整 | `reports/review-04.md` 逐场景对照 |
| 数据库 | 多步写入是否同事务、唯一性是否靠约束 | `account_n3_authorization_integration_test.go`（真 MySQL 跑） |
| 公共函数 | 有无复制逻辑、错误是否被吞 | `go vet ./...`、`review-04.md` 对照调用点 |
| 错误处理 | 每种失败是否有出口、是否泄露内部信息 | `knowledge.go` 的 401/403 分支 + 前端错误文案断言 |
| 安全 | 越权、注入、密钥与依赖 | `make check-security`、Trivy 镜像扫描 |
| 性能 | 有无循环内查询、无界列表 | `go test -shuffle=on`、`reports/bench.md` 压测数据 |

## 3 审核记录（25 分）

| # | 用什么手段查 | 查了什么 | 怎么判的 | 结果 |
| --- | --- | --- | --- | --- |
| 1 | 脚本 `go test ./internal/handler/` | 匿名与学生调 `POST /api/v1/knowledge/search` | 当时判据：学生必须 403 `FORBIDDEN` | **红：实测 200**（接口只校验“已登录”，不校验角色）→ 加角色判定后转绿。第 4 课要求「学生可追溯检索」后这条判据被规约反转：用例改为 `TestKnowledgeSearchAllowsStudentActor`（学生 200，且只能命中原班已发布片段），越权语义改由教师专属接口承接（第 4 节）。记录：[`red-02.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-02.md) |
| 2 | 脚本 `npm test`（`frontend/tests/student-nav-role-boundary.test.mjs`） | 学生身份渲染的导航节点 | 断言恰为「信息检索/背景定位/推免志愿模拟」 | **红：渲染出「资料检索」「解题助手」** → 导航按角色渲染后转绿 |
| 3 | AI 自审 + CI `verify` | 集成用例把 `{"marker":"owner-a-report"}` 写进 `report_json`，读取侧按 `summary` 解码 | 断言报告摘要等于 marker | 判定为**陈旧夹具**（marker 键必被丢弃，断言永不可能过）→ 夹具改 `{"summary":...}`，本机真 MySQL 复现后转绿 |
| 4 | CI `verify`（容器内） | `scripts/check_all.sh` 在 alpine 镜像里跑 | 退出码 0 | **红：`bash: not found`**（镜像只有 sh）→ 全部改 `sh -c`，并把 compose、git、.env.example 纳入构建上下文后转绿 |
| 5 | CI `verify`（镜像扫描） | Trivy 扫 Web 与 Qdrant 镜像（HIGH/CRITICAL） | 有可修版本即失败 | Web 13 项 → 升级 `libxml2/libxslt` 并换基础镜像后 **0 项**；Qdrant 2 项 `libssl3t64` 为 Debian `fix_deferred`（上游无补丁）→ 限定豁免，见第 5 节 |
| 6 | 脚本 `go test ./internal/handler/ -run TestInstitutionCollegeDrilldown` | 院校库三级下钻：`GET /public-institutions/{id}/colleges` | 断言 200 且学院项含 `year`/`entries`，条目含 `source_url`/`verified_at`/`status` | **红：404 NOT_FOUND**（路径不存在，被当成院校编号）→ 加三级路由与服务层过滤后转绿；故意塞入"缺核验日期"与"非 https 来源"两条，断言它们不泄漏到学生端。记录：[`red-03.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-03.md) |
| 7 | 人工确认（用户看截图） | 学生端「项目与导师」页签是否该存在 | 对照第 0 步范围：学生端不该有导师目录 | 确认应删 → 删 `PublicInformation.mjs` 的 `catalog` 模式与对应旧断言（旧测试固化了错误行为） |
| 8 | 脚本 `go test ./internal/service/ -run TestReportGivesThreeTiers`、`go test ./internal/handler/ -run TestVolunteerPlanEnforcesOfficialLimits`、`node --test tests/positioning-segments.test.mjs tests/volunteer-limits.test.mjs` | 六段目录与完成标记；三档区间且不含绝对话术；第 4 个志愿 409；锁定后 409 带 `lock_until` | 通过；转绿前第四个志愿返回 201、报告摘要缺三档（`reports/red-06.md`） |
| 9 | 脚本 `scripts/test_check_flow.py`、`scripts/check_flow.py` | 流程四件套、tasks 勾选、reports 引用是否齐全 | 缺件 fixture 在 strict 退出 1、observe 退出 0；齐全 fixture 无问题；`archive/` 不扫描 | 通过（3 用例 OK）；首跑红灯为 `ModuleNotFoundError`，记录：[`red-07.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/red-07.md) |

| 10 | 脚本 `go test ./internal/handler/ -run TestTeacherAuditEventsRoleBoundary` | 新增审计查询接口的三种身份：教师、学生、匿名 | 教师 200；学生 403 `FORBIDDEN`；匿名 401 `UNAUTHORIZED`，且三者都不返回记录 | **红：真实进程里学生拿到 400 而不是 403** — 生产把适配器包了一层 `AccountSessionStore`，审计方法没转发，参数校验先于鉴权失败 → 补 `RecordAudit`/`TeacherAuditEvents` 转发后转绿，用例常驻 |
| 11 | 真实进程 curl（教师 `demo02`） | `GET /api/v1/teacher/audit-events?limit=3`、`?limit=abc`、`?limit=999` | 合法筛选 200 且 `limit` 生效；非法参数 400 `INVALID_ARGUMENT`，`limit` 上限 200 | **红：任何带查询串的请求一律 400**，合法的 `?limit=3` 也进不来（N3 外层中间件把查询串当非法）→ 改为只对 `audit-events` 放行查询串、在该分支单独校验，转绿 |
| 12 | 脚本 `go test ./internal/handler/ -run TestRouteTemplateKeepsReadableRouteNames` + 查库核对 | 审计表 `target` 字段记的路由模板 | `volunteer-overview` 这类带连字符的路由名必须是字面量；只有 32 位十六进制、`acct-` 前缀、≥20 位无连字符的不透明串才替换成 `{id}` | **红：审计表里出现 `/api/v1/{id}`**，把可读路由名当成 ID 吞了 → 改判定规则后新记录记为 `/api/v1/teacher/audit-events`；旧行作为历史数据保留不改写 |

十二条里十一条由机器发现（脚本、CI、扫描器、真实进程 curl、查库核对），人工只确认第 7 条这种“机器给不出判据”的需求意图，且确认后立刻写成规约与用例。

### 3.1 这一轮补上的一格：审计不是只打日志

第 9 课要求「形成可查询的审计记录」。改动前 `WithAudit` 只往 stdout 打一行 `msg=audit`，日志随容器生命周期消失，也没有任何查询入口——这在答辩时等于「有记录但拿不出来」。这一轮把它补成可查的：

- **落库**：新增迁移 `017_audit_events`，表 `audit_events` 记 `request_id / actor / actor_role / action / target / result / status / skill / tokens / duration_ms / created_at`，在 `created_at`、`actor`、`result` 上建索引。`WithAudit` 保留原有 stdout 单行，再写库；写库失败只 `logger.Warn`，不改响应状态——审计不能变成业务可用性的单点。
- **查询**：`GET /api/v1/teacher/audit-events`，支持 `actor` / `result` / `target` 筛选，`limit` 默认 100、上限 200；配 `/teacher-audit` 页面，空态与无权限态分开处理。
- **权限边界**：教师 200；学生 403 并记一条 `denied`；匿名 401 同样落库。被拒绝的请求不是「没记录」，而是带着 401/403 状态码留痕。
- **实测数字**（2026-12-06 复跑）：`audit_events` 累计 3194 行——`success` 2685、`denied` 459、`rejected` 33、`failed` 17；按角色 `teacher` 2474、`student` 456、匿名 264。取证当时的 25 行明细（四条身份 curl、落库 SQL、最近 5 行）留在 [`reports/audit-evidence.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/audit-evidence.md)，那是时点切片；当前总量一条 SQL 即可复跑：`select result,count(*) from audit_events group by result;`

这一格的价值不在「加了张表」，而在**它自己抓出了三个只有真跑才暴露的缺陷**（第 10–12 行）：包装层漏转发、中间件误杀查询串、路由模板吞掉可读路径。三条都不是新写代码写错的，是旧代码在新增入口后才显形。

## 4 高风险三查（25 分）

- **接口入口（脚本 + 真实进程）**：教师专属入口 `GET /api/v1/teacher/student-profiles`、`GET /api/v1/teacher/mcp/servers`。判据：`actor==""` → 401；有身份但角色不是 `teacher` → 403 `FORBIDDEN`。结果：`demo01` 学生账号真实进程调用两条均 403，`demo02` 200（2026-12-06 复跑）。知识检索 `POST /api/v1/knowledge/search` 自第 4 课起对教师与学生都返回 200，越权由**可见范围**控制而不是状态码：学生的 scope 只覆盖「平台已发布片段 + 本人片段」，未审核内容不进结果（`KnowledgeRetrieval.Scopes`）。当时「学生 403」的判据记录在 [`review-04.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/review-04.md)，保留为历史证据，不再代表当前行为
- **业务逻辑（AI 自审 + 规约场景）**：对照 `role-scoped-navigation` 的 6 个场景逐条核。判据：学生导航节点必须为 3 项（信息检索 / 背景定位 / 推免志愿模拟）；教师工作区导航必须为 8 项（数据后台、学生情况、资料入库、知识库、AI 对话、审计记录、院校目录、助手配置）。结果：`npm test` 88/88 全绿（含导航角色边界用例），浏览器截图复核一致
- **错误处理（脚本 + 真实进程）**：401 与 403 必须分开——未登录给 401，登录但角色不对给 403，且不返回任何教师数据。判据：状态码、错误码、页面文案三处一致。结果：学生直调教师接口返回 `403 FORBIDDEN`；页面文案为「该页面仅限教师使用。」（院校目录）、「此操作仅限教师。」（资料页），与状态码一一对应

三条都能靠命令复跑（`make check` 或 `go test ./internal/handler/`），人工只在设计判据时出现。

## 5 门禁与演示（20 分）

- **验证命令**：`make check` 九项 → `RESULT=PASSED`（本机与容器同一份清单，见 [`check_all.sh`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/scripts/check_all.sh)）
- **CI 门禁**：`gate` 与 `verify` 两个作业；`verify` 首次全绿是 [run 46283497301](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46283497301)（5 分 28 秒，含建镜像、起全套容器、真实浏览器跑完账号生命周期、从当前版本独立复现）
- **分支保护**：`master` 必须走 PR、必须 `gate`+`verify` 双绿、管理员同样受限、禁强推。未开 PR 的直推被服务端拒绝，原文在 [`gate-ci.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/gate-ci.md)：
  `remote: - Changes must be made through a pull request.` / `! [remote rejected] HEAD -> master (protected branch hook declined)`
- **走通的 PR（最早六个逐条列出）**：[PR #1](https://github.com/fushengyim-dot/baoyan-zhihang/pull/1)（A 批改动，双绿后合并 `acf76ec`）、[PR #2](https://github.com/fushengyim-dot/baoyan-zhihang/pull/2)（归档与基线，`386fa08`）、[PR #3](https://github.com/fushengyim-dot/baoyan-zhihang/pull/3)（报告重写与口径统一，`9c94f4e`）、[PR #4](https://github.com/fushengyim-dot/baoyan-zhihang/pull/4)（B 批三级下钻接口，[gate pass 2m49s / verify pass 6m56s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46378772354)）、[PR #5](https://github.com/fushengyim-dot/baoyan-zhihang/pull/5)（前端院校库三级下钻，[gate pass 2m31s / verify pass 5m54s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46380223770)）、[PR #6](https://github.com/fushengyim-dot/baoyan-zhihang/pull/6)（B 批收口与归档，`0658428`）。截至 2026-12-06 已合并到 [PR #22](https://github.com/fushengyim-dot/baoyan-zhihang/pull/22)（`01e08d8`，统一登录落点修复），中间每个 PR 的检查状态都可在仓库 PR 列表与 Actions 里逐个点开
- **红灯真能拦住**：PR #4 刚开时只推了规约与红灯用例，`gate` 报 fail（[run 46376816083](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46376816083)，1 分 36 秒），PR 状态 `BLOCKED`；实现转绿后才变成双绿合并——不是"先合并再补测试"
- **C 批两个 PR**：[PR #8](https://github.com/fushengyim-dot/baoyan-zhihang/pull/8)（红灯用例＋志愿上限/锁定后端，[verify pass 5m46s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46383535804)）、[PR #9](https://github.com/fushengyim-dot/baoyan-zhihang/pull/9)（六段问卷与三档报告，首次 verify 红在真实浏览器验收：未激活段落禁用了输入；取消禁用后 [gate pass 2m58s / verify pass 7m28s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46409535116)）、[PR #10](https://github.com/fushengyim-dot/baoyan-zhihang/pull/10)（C 批归档并入基线＋报告补证据，[verify pass 6m09s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46411127116)）
- **流程门禁观察版**：CI 另有非必需 `flow` 作业，跑 `scripts/check_flow.py --mode observe` 与对应单测；缺项只列报告、退出 0，不进分支保护必过名单，转必需需单独决议。
- **flow 与归档 PR**：[PR #11](https://github.com/fushengyim-dot/baoyan-zhihang/pull/11)（流程门禁观察版，gate pass 3m25s / verify pass 5m54s，[run 46413976091](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46413976091)）、[PR #12](https://github.com/fushengyim-dot/baoyan-zhihang/pull/12)（报告补 flow 证据，[verify pass 7m6s](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46415088286)）、[PR #13](https://github.com/fushengyim-dot/baoyan-zhihang/pull/13)（20 个遗留 change 按 A/B/C 分类归档，gate pass 2m58s / verify pass 7m21s，[run 46425545805](https://github.com/fushengyim-dot/baoyan-zhihang/actions/runs/46425545805)）；`flow` 作业非必需，不进必过名单
- **有据豁免**：[`.trivyignore.yaml`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/.trivyignore.yaml) 仅 2 条 `libssl3t64`，写明 `fix_deferred`、影响面（只用于出站 TLS、6333/6334 不对外）与到期日 2026-12-31；其余镜像零豁免
- **已知限制**：归档快照数据源尚未接入，院校条目只展示官方栏目链接，不提供历史快照；院校列表"N 个院系"按三级目录的学院计数（`college_count`），无目录时回退名称数组长度。
- **演示录屏**：待录制。9 个镜头已定稿（含每镜的操作步骤、判定标准与口播稿）：统一登录 `/login` → 教师数据后台 → 资料入库 → 知识库 → 助手配置（提示词第 7 版 + MCP `campus-tools` 已连接）→ 教师 AI 对话（技能「解题引导」+ `knowledge_search` 引用）→ 审计记录 → 学生可追溯检索（关键字 / 向量 / 混合三种模式 + 原文回溯）→ 学生解题助手。上传后把地址回填到报告开头

### 5.1 公网演示环境（第二轮整改后已上 HTTPS）

演示不用本机，直接跑在一台阿里云 ECS 上（cn-hangzhou，2 vCPU / 4 GiB / 40 GiB，Ubuntu 22.04）。部署形态是「沙箱编译 + 传二进制 + systemd 托管 + nginx 反代」：4 GiB 机器装不下完整工具链，所以 Go 侧用 `CGO_ENABLED=0` 交叉编译出静态二进制，前端只传 `dist`，数据库与向量库用系统包就地跑。

| 面 | 已核事实 | 取法 |
| --- | --- | --- |
| 公网入口 | `https://118.178.176.32.sslip.io/`；80 端口只留 ACME 校验并 301 跳 443 | 服务器内 `openssl s_client` + 公网 `fetch /health` 均 200 |
| 证书 | Let's Encrypt，`CN=118.178.176.32.sslip.io`，签发 2026-12-05，到期 2027-03-05；`certbot.timer` 每日检查续期，`certbot renew --dry-run` 模拟续期成功 | `openssl x509 -noout -subject -issuer -dates`、`certbot renew --dry-run` |
| 网络 | 安全组入方向 6 条：SSH 22 / RDP 3389 / ICMP / 8080 + 新增 HTTP 80、HTTPS 443，源均 `0.0.0.0/0` | 控制台规则列表 + 公网实连 |
| 单一入口 | 8080 只做兼容跳转：`/`、`/teacher-documents`、`/api/v1/health` 一律 `301` 到 `https://118.178.176.32.sslip.io…`，跟随跳转后落 200；输出从 200 变 301 后仍服务 | `curl -w '%{http_code} %{redirect_url}'`、`curl -L` |
| 进程与端口 | nginx 1.18.0 听 80/443/8080（8080 仅 301）；`api` 只听 `127.0.0.1:18090`；mysql `127.0.0.1:3306`；qdrant `0.0.0.0:6333` | `ss -lntp` |
| 安全响应头 | `Content-Security-Policy: default-src 'self'; script-src 'self'; style-src 'self'; connect-src 'self'; frame-ancestors 'none'`、`X-Content-Type-Options: nosniff`、`Referrer-Policy: no-referrer` | `curl -sI` |
| 会话 Cookie | HTTPS 下 `Set-Cookie: n3_session=…; Path=/api/v1; Max-Age=1800; HttpOnly; Secure; SameSite=Strict`；直连 `127.0.0.1:18090` 的明文请求不带 `Secure`，本地开发不受影响 | 同一条登录请求走 443 与直连 18090 各打一次 `curl -D-` |
| 健康检查 | `{"code":"OK","message":"服务正常","data":{"dependencies":{"mysql":"up","qdrant":"up"}}}` | 公网 GET `/health` |
| 教师端 | HTTPS 下 8 个页签全部可渲染（数据后台 / 学生情况 / 资料入库 / 知识库 / AI 对话 / 审计记录 / 院校目录 / 助手配置），页内直接登录态通过（`demo02`），资料页上传/提取/发布链路可用 | 浏览器实测 + 截图 |
| 统一登录 | `/login` 单入口：已登录按角色自动跳走；`?next=` 只在同角色工作区内生效（学生不落教师页、教师不落学生页），`?reason=password` 就地提示改密；教师带学生 `next` 登录实测落 `/teacher-dashboard` | `curl -L` + 浏览器实测 |
| 学生对话 | HTTPS 下登录 200 → 建会话 → `POST /messages`（入参 `question`）走 SSE，首帧 `meta` 即带 `citations`，实测命中《推免材料清单（演示用）》片段，随后流式 `delta` | `curl -N` 抓流 |
| 资源占用 | 同一台机器上：nginx 5.6 MB、api 85 MB、mysql 183 MB、qdrant 27 MB；整机 used 511 MB / 3623 MB | `systemctl show -p MemoryCurrent` |

同一台机器的 cgroup 内存都在几十到一两百 MB 量级，说明「先编译再传产物」这条路在这个规格上是站得住的；反过来说，若在 4 GiB 机上直接 `go build`，编译期就会把内存吃满。

8080 收敛为跳转这一步的原始输出（在服务器上即可复跑）：

```
$ curl -s -o /dev/null -w '%{http_code} %{redirect_url}\n' http://118.178.176.32:8080/teacher-documents
301 https://118.178.176.32.sslip.io/teacher-documents
$ curl -s -o /dev/null -w 'follow=%{http_code} final=%{url_effective}\n' -L http://118.178.176.32:8080/teacher-documents
follow=200 final=https://118.178.176.32.sslip.io/teacher-documents
```

浏览器侧同样如此：打开 `http://118.178.176.32:8080/teacher-documents`，地址会自己落到 `https://118.178.176.32.sslip.io/teacher-documents`，页面标题是「资料管理 · 教师工作区」。

启动各阶段的打点（同一份二进制，改前 / 改后）：

```
# 改前：routes 段吃掉 13.5 秒（pdfium WASM 同步编译）
{"stage":"mysql","duration_ms":0}   {"stage":"migrate","duration_ms":19}
{"stage":"chat+ mcp","duration_ms":19}   {"stage":"routes","duration_ms":13512}
{"stage":"listen","duration_ms":13513}

# 改后：WASM 池懒初始化 + 后台预热
{"stage":"mysql","duration_ms":0}   {"stage":"migrate","duration_ms":21}
{"stage":"routes","duration_ms":22}   {"stage":"listen","duration_ms":26}
```

`Stage: routes` 是路由全部注册完的时间点，`listen` 是端口真正打开的时间点——两者相差 13.5 秒，说明阻塞发生在"注册路由"这一段里的某个构造，而不是连库或建表。

四条仍然成立、必须写清的限制：

- **域名不是买的**：课程只要求「须公网可访问」，第 10 课的验收写法是 `https://<部署域名>/`，未规定域名来源；这里用 `sslip.io` 的免费泛解析把 `118.178.176.32` 映射成一个可签发证书的主机名，满足"可访问 + 证书可信"，但属于演示用地址，随时可能被解析策略影响，正式交付应换成自有域名。证书 90 天自动续期，续期依赖 80 端口的 ACME 路径保持可达。
- **8080 只留跳转、不再出明文页面**：旧链接（`http://118.178.176.32:8080/…`）仍可点，但服务端统一 301 到 HTTPS，页面上不再有明文副本。保留这个端口只为一件事——早前发出去的地址不变成死链；完整站点配置备份在服务器 `baoyan.8080-origin.bak`，要回滚是一条 `cp` 加 `reload` 的事。
- **重启空窗从 16 秒压到 26 毫秒**：最早 `systemctl restart baoyan-api` 之后要等十几秒才监听 `127.0.0.1:18090`，这段时间 nginx 返 502。加了启动打点才看清真因——不是连库（0 ms）、不是迁移（19–25 ms），而是注册教师路由时 `adapter.NewTeacherPDF()` 同步编译 pdfium 的 WASM runtime，单这一步吃掉 13.5 秒。改法两步：PDF 池改成懒初始化（首次用到才 `ensure()`，同时后台 `Warmup()` 预热，首单不必等冷编译），systemd 增加 `ExecStartPost=/opt/baoyan/bin/api probe` 作为就绪门（probe 轮询 `/health` 直到 200 才让 `restart` 返回）。改后同一条命令，`listen` 打点落在 26 ms，`/health` 立即 200；PDF 上传实测仍正常（上传 128 ms，提取出原文 16 个字符）。这也顺手纠正了一个易犯的误判：服务 `active` 不等于已经接得住流量，判据只能是 `/health`。
- **qdrant 有历史重启**：`NRestarts=9`，发生在试运行调参阶段，当前进程稳定、依赖探针持续 `up`；由于不是本机 Docker 环境，这一项按观察项留底，不给"零故障"的结论。

## 6 复盘（不计分，必写）

- **代价最大的一次返工**：把「门禁真正跑起来」从“本机全绿”推到“CI 全绿”，在 PR #1 上推了 18 次，`verify` 红了 12 次，单次 5–8 分钟，累计约 90 分钟纯等待。最贵的一次不是代码错，而是 **qdrant 容器永远 unhealthy**：镜像基于 distroless，里面没有 shell，而健康检查写的是 `bash -c '/dev/tcp/...'`——这条检查从写下的那天起就不可能通过，只是本机从没跑过容器，所以从没暴露。
- **为什么会发生**：本机没有 Docker 权限（`CapEff=0000`、iptables 受限），所有“容器里跑一遍”的检查都只在文档里成立；`scripts/check_all.sh` 的两种模式又各写了一份清单，于是“本机能过”和“CI 能过”被当成同一件事。
- **改法**：抽出唯一的 `run_checks()`，容器模式改为 `sh scripts/check_all.sh --inner`，两模式共用一份清单；改完后 `verify` 从 8 分 14 秒必红变成 5 分 28 秒必绿。
- **另一个教训**：真实浏览器验收从来没真正跑过（脚本假设档案表单是预填的，新注册账号其实是空的），第一次跑就红在 `scripts/account_browser_acceptance.mjs:236`；这类问题只有“真的点一遍”才会露出来，所以它必须留在门禁里，而不是靠人记得点。
- **流程门禁先观察再收紧**：历史遗留 change 数量多，若一开始就把流程缺项设成合并阻塞，会被旧记录卡死；先以 observe 模式只报告不阻塞，把新变更纳入四件套，转必需再单独决议。
- **归档要对照代码，不能照任务勾选记完成**：早期一批 change 代码已上线但记录没收口，也有部分实现、deferred 未做的；清理时逐个对照 `master` 实际模块分 A 已上线 / B 部分实现 / C 被取代三类，B/C 不并入长期基线，未完成项如实写进归档留底。

---

## 附录：第 1–10 课证据索引

| 课 | 交付 | 证据 |
| --- | --- | --- |
| 1–5 | 骨架、登录、检索、教师助手 | `docs/`、`backend/`、`frontend/` |
| 6 | MCP 工具服务与真实 E2E | [`docs/reviews/review-20261124-lesson6-mcp.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/docs/reviews/review-20261124-lesson6-mcp.md) |
| 7 | 五类规范、六类规则、治理变更 | [`docs/lesson-07/README.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/docs/lesson-07/README.md)、`openspec/` |
| 8 | 预置身份、七项安全预检 | [`reports/security-precheck.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/security-precheck.md)、`risk-authz.md`、`review-01.md` |
| 9 | SEC-02/07 修复、CSRF、注入反例、可查询审计 | [`reports/security-fix-log.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/security-fix-log.md)、`sec08-experiment.md`、`gate-red-green.md`、[`reports/audit-evidence.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/audit-evidence.md) |
| 10 | CI、容器、面板、告警、压测 | [`reports/bench.md`](https://github.com/fushengyim-dot/baoyan-zhihang/blob/master/reports/bench.md)、`dashboard.html`、`alert-rule.md`、`review-02/03.md` |

第 10 课遗留的两条限制仍然成立，如实记录：本机无 Docker 权限，容器相关检查只能在 CI 里跑；压测数据来自本机自建服务，不是 CI 环境。

## 复跑入口

```
make check                     # 九项检查，本机与容器同一份清单
make check-security            # 密钥、变异、依赖三道
go test -shuffle=on ./...       # 后端（在 backend/ 下）
npm test                       # 前端（在 frontend/ 下，node --test）
gh pr checks <编号>             # 看门禁是否双绿
```
