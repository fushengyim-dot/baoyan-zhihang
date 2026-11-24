# 学生端功能底座设计

## 已确认的用户流程
学生注册/登录 → 在背景定位中手动填写并保存档案 → 查看背景评估、院校/项目与导师建议 → 在志愿模拟中建立和调整志愿方案 → 回到信息检索查看已审核发布的招生信息。学生主导航只有信息检索、背景定位、推免志愿模拟；个人档案不是第四个栏目。

教师在管理端维护院校、学院、项目、导师、招生通知与知识内容；核对官方来源和原文，整理候选文案，审核后显式发布或撤回。教师可查看更完整的定位依据与学生提交资料。咨询功能推迟至其他功能和课程验收完成后再讨论。

## 组件职责
- MySQL：账号、手填档案及版本、院校/项目/导师目录、通知来源和版本、志愿方案与定位结果的权威记录。
- Qdrant：仅保存已审核内容生成的派生向量；检索结果必须回查 MySQL 的发布状态与来源。当前主干尚未实现该索引，不能据健康探测称为 RAG。
- MCP：定位 Agent 可调用的只读业务工具，例如读取当前学生档案、查询已审核项目要求、导师资料和来源证据。服务端按身份及资源归属授权；不暴露任意 SQL、发布、删改或无界网络请求。
- 产品 Skills：有输入约束、证据规则和结构化输出的定位流程，包括背景评估、院校/项目匹配、导师匹配、志愿方案检查。其规则版本与证据引用随结果记录。
- 定位 Agent：只负责协调定位 Skills 与受控 MCP 查询，生成带依据的结构化结果；不能更改档案、审核或发布知识，也不能绕过服务端权限。
- 信息检索：只查询已发布记录，直接返回学校/院系、日期、来源链接与原文位置；不由定位 Agent 代替。

## 估算与来源边界
“冲 / 稳 / 保”是区间估算，不是录取概率或承诺。学生端展示估算档位和固定说明：`仅代表大体区间，具体去向还需考量个人能力等其他因素，仅作参考`。定位优先使用用户后续提供的内部历年去向数据库，结合学校层次（如 985/211/双非）、学生排名、专业/方向和历年去向；外部检索作为补充。面向学校招生要求的硬事实优先引用学校/院系官网；公众号个人案例和机构宣传可作去向线索，但必须记录来源类型、原始链接、作者/发布方、发布日期、检索时间、内容指纹、原文位置和核验状态，不能伪装成官方事实。

来源覆盖度、样本年份/数量、冲稳保判定依据、冲突案例和外部来源核验细节只在有权限的教师端展示；学生端不显示“数据不足”诊断，也不把外部宣传包装成确定结论。模型或样本质量降低时仍给大体估算，但须使用固定 caveat，教师端保留覆盖度与待核查原因。分类映射必须版本化，并根据实际导入的内部数据库核验和校准；在数据导入及映射规则校准之前，不得把当前合成演示当成真实档位结果。项目/导师推荐也需保留来源依据。

当前主干定位数据只覆盖本地合成身份和虚构知识条目。用户计划后续提供内部历年去向数据库；该数据到达后仍需核对字段、覆盖范围和使用权限。在线检索所用来源处理遵循此前讨论的跨平台检索 workflow 方法，但将其转为平台内可审查、可追溯的实现，不直接复制外部 Skill 文件。真实模型供应商/版本、输入白名单、超时/重试及预算上限也未确认，因此首批实现保持外部模型调用关闭；可先落实数据合同、受控工具接口和可替换的 Agent/Skill 编排边界。

## 来源采集
沿用已确认的十校试点和每日北京时间 12:00 目标；采集工作流由平台实现，不运行 Codex Skill。直接核对学校/院系官方页面，第三方只作发现线索；记录抓取时间、版本指纹、原文位置并标出更正/延期/撤销/冲突，形成简短候选后交教师审核。每个 URL、访问依据、复用许可和快照保留期限未审批前，该源保持禁用。2026-11-20 是用户提出的目标开始日期，不表示已有定时任务运行；若门槛尚未完成，按后续第一个获准的中午时点开始，不补跑历史任务。

## Persistence and compatibility
复用现有 MySQL 账号、档案、报告、教师资料及提取任务表。第一期志愿方案表为 `student_volunteer_plans`：`id` (CHAR(36), PK)、`account_id` (VARCHAR(36), 必填并关联 synthetic_accounts.id，学生本人归属)、`version_no` (正整数)、`plan_json` (必填 JSON，含标题与1–8个有序志愿项)、`idempotency_key` (1–128字符)、`request_hash` (SHA-256十六进制)、`created_at` (UTC时间)。每个 account/version 与 account/key 唯一；同一幂等键同一内容回放原版本，不同内容返回409；读取仅返回本人的最新版本。志愿项字段为 institution (1–80)、college (0–80)、program (1–120)，顺序即志愿顺序，同一方案不得重复相同学校/学院/项目。账号删除时通过外键级联删除全部方案版本。迁移 `008_student_volunteer_plans.sql` 仅新增表，并沿用现有 schema_migrations 版本记录；不重建旧表。

恢复定位状态复用现有档案和报告版本，不新增重复数据表。学生读取最新档案与报告摘要时按当前账号归属查询；服务端仅投影学生摘要和固定 caveat，不返回 `status`、证据映射或覆盖度诊断。没有档案时返回统一 not-found；有档案但没有报告时，页面仍恢复档案并提示尚无报告。

新增目录和通知采集表前，仍需先补齐各自数据合同、主体归属、来源、访问/许可、保留和删除语义。当前不新增生产模型调用或实时采集依赖。

### Initial teacher-visible interaction history
`student_interaction_events` records four bounded activity types: successful writes `profile_saved`, `positioning_generated`, `volunteer_plan_saved`, and successful direct information searches by an authenticated student as `information_search_completed`. Profile/report/plan events share their MySQL transaction with the saved record; idempotent replays do not duplicate them. Search events use their own idempotent write with a required request key and retain only the server UTC time and current-page result count (0–20). They do not retain search terms, filters, result text, clicked items, or external retrieval queries. Anonymous search remains available and is not attributed to a student. Search events have no business record/version; the record ID and version fields are null for this event type. A foreign key to the student account cascades deletion. Teacher-only endpoints return either the latest 100 events overall or the latest 100 for one student. Before information search, positioning, or simulation actions, the page explains that authorized teachers can see the relevant saved record metadata and, for a logged-in student's direct search, its time and result count.

Migration `009_student_interaction_events` is additive and creates only the event table. The row contract is: `id` CHAR(36) primary key; `account_id` VARCHAR(36) required student owner; `event_type` restricted to the four values above; nullable `record_id` CHAR(36) and `version_no` INT for search events; nullable `result_count` SMALLINT UNSIGNED constrained to 0–20 for search events; nullable `idempotency_key` VARCHAR(128) and `request_hash` CHAR(64) for search events; and required server-generated UTC `created_at` TIMESTAMP(6). Search idempotency is unique by account and request key. The account foreign key cascades on account deletion. Before a future real-data deployment, the operator must set a retention period and verify deletion from the primary database and retained backups. The migration has not been applied to a real database in this worktree; rollback means rolling back application code while retaining the additive table, not dropping event data.

The current app remains local/test-only; a real-user retention schedule and approved internal-data handling contract are still deployment gates. Search activity does not include directory browsing, calendar browsing, detail clicks, or external retrieval queries.

### Teacher positioning detail in the local demonstration
The teacher student page may list a bounded set of submitted profiles and let an authorized teacher open the associated report and evidence already returned by the existing teacher-only endpoint. The current evidence is synthetic fixture material; the page must identify it as such and must not call an evidence-item count a coverage rate, display a real `冲/稳/保` classification, or infer internal-dataset quality. The full coverage/provenance diagnostics remain a separate task for after the internal outcomes dataset and external retrieval contract are available.

## Decisions still pending
- 第1–6课教师原始条款及志愿模拟的原始界面/规则细节。
- 真实招生/导师数据的来源许可、字段和保留期限。
- 定位模型供应商、版本、允许输入、单次/总预算及失败处理；未明确前不得发起真实模型调用。
- 志愿模拟中“冲稳保”的校准数据集、解释方法和更新责任。
- 内部历年去向数据库的具体文件、字段、覆盖年份、主体范围与权限；收到后再映射到 MySQL 导入合同。
