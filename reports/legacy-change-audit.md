# 遗留 OpenSpec change 审计对照表（2026-11-30）

## 背景与方法

`openspec/changes/` 下未移入 `archive/` 的旧 change 共 20 个，由 `scripts/check_flow.py --mode observe` 扫描出缺件、未勾选、引用悬空等记录。本审计逐个对照 `master` 上的实际代码模块，判断落地状态，给出归档或废弃建议；**归档不等于宣布全部完成**，部分实现项必须在记录里如实写明 deferred 原因。

## 分类图例

- **A 已上线留底**：代码已在 `master`，未勾选项多为当年环境限制或流程记录，归档时补 verify 即可。
- **B 部分实现**：主干链路在，但收尾验证或部分能力未做；归档时必须逐条登记未完成项与原因，不并入长期基线。
- **C 伞形大纲**：早期总纲，已被后续已归档 change 取代，剩余条目仍是 deferred；标注取代关系后归档留底，不并入基线。

## A 类：已上线，记录留底归档（8 个）

| Change | master 上的代码证据 | 未勾选项与原因 | 建议动作 |
| --- | --- | --- | --- |
| 2026-11-06-code-review-harness | `docs/code-review/checklist.md`、`scripts/check_review_records.py`、`scripts/test_check_review_records.py` | 1 条：全仓 strict 校验/扫描当年被空 change 阻塞；现已 27 项 0 失败 | 归档，补 verify 记录现可复跑 |
| 2026-11-08-n3-location-profile | `frontend/src/N3Demo.mjs`、`backend/internal/service/n3.go`、`handler/n3.go` | 无未勾选项（8/8） | 直接归档 |
| 2026-11-16-course-acceptance-runner | `scripts/check_all.sh`、`scripts/run_course_acceptance.py`、`scripts/test_run_course_acceptance.py` | 无未勾选项（5/5） | 直接归档 |
| 2026-11-17-runtime-image-scan | CI `gate` 的 `make check-security`、`.trivyignore.yaml` 限定豁免 | 1 条：final-head 检查后只合私有 PR 的流程确认 | 归档，未勾项记为流程性遗留 |
| 2026-11-22-student-plan-session-reset | `frontend/src/VolunteerSimulation.mjs` 会话守卫 | 1 条：页面行为用例当年前端 React 运行时加载不起来 | 归档，注明浏览器用例未在本机跑成 |
| 2026-11-22-teacher-private-session-reset | `frontend/src/TeacherAssistant.mjs`、`TeacherCatalog.mjs` 会话守卫 | 1 条：同上前端运行时限制 | 归档，注明限制 |
| 2026-11-22-teacher-program-catalog | `frontend/src/TeacherCatalog.mjs`、`handler/teacher_catalog.go`、`repository/teacher_catalog.go` | 1 条：角色/乐观冲突/页面态验证未跑全 | 归档，列出未跑场景 |
| 2026-11-24-lesson-07-governance | `docs/standards/`（十份规范）、`AGENTS.md` | 3 条：本机 Docker 一键记录（无容器权限）、第二人从零交叉评审、三类补充规范自查 | 归档，三条受限/未做项如实留底 |

## B 类：部分实现，归档须登记 deferred（9 个）

| Change | master 上的代码证据 | 未完成项与原因 | 建议动作 |
| --- | --- | --- | --- |
| 2026-11-09-local-account-auth | `handler/accounts.go`、账号仓储、`account_logout_test.go`、`account_session_rotation_test.go` | 5 条：注册/表单细节、部分边界用例、全仓扫描当年被阻塞 | 归档，未跑项列原因；不并入基线 |
| 2026-11-16-extraction-worker | `cmd/extraction-worker`、`service/extraction_worker.go`、`repository/extraction_worker.go`、崩溃恢复集成测试 | 1 条：第 8 课验收度量缺原始 rubric 阈值，无法判定通过线 | 归档，注明阈值缺失 |
| 2026-11-16-teacher-document-lifecycle | `handler/teacher_review.go`、`repository/teacher_document.go`、修订版本表 | 2 条：真实消息队列恢复验证、浏览器与 8–10 课证据补齐 | 归档，列未完成项 |
| 2026-11-16-teacher-upload-chain | `handler/teacher_upload.go`、`teacher_async_upload.go`、`adapter/teacher_original_reference.go`、`teacher_ocr.go` | 2 条：多样本/剩余格式验证、全服务端+浏览器运行时复核 | 归档，列未完成项 |
| 2026-11-18-release-rollback-verification | `scripts/verify_release.py`、`scripts/test_verify_release.py` | 0 未勾选，但 `release-rollback` 作业受历史缺失标签 `v0.0.2-foundation` 与被重写提交阻塞，非必需红 | 归档，注明 CI 制品依赖缺口 |
| 2026-11-22-course-acceptance-11 | `scripts/run_course_acceptance.py` 已扩到 1–11 课口径 | 1 条：完整 Linux＋Docker＋网络环境跑双 Make 目标；本机无 Docker 权限 | 归档，注明本机限制 |
| 2026-11-22-positioning-mcp | `service/positioning_mcp.go`、`mcp_registry.go`、`positioning_agent.go`，三工具 `get_own_profile`/`search_published_catalog`/`get_approved_positioning_evidence` | 10 条：`go.mod` 无外部 MCP SDK；SDK 许可、标准协议契约、会话上限/取消、浏览器流程未做；当前为本地内存会话实现 | 归档，写明"本地受控实现已上线，标准 MCP 协议与 SDK 为 deferred" |
| 2026-11-22-teacher-documents-session-reset | `frontend/src/useTeacherExtraction.mjs`、`TeacherDocuments.mjs` | 4 条：页面状态清空、回调防陈旧、角色/延迟响应回归、运行时检查；前端运行时当年不可用 | 归档，列未完成项 |
| 2026-11-22-traceable-knowledge-retrieval | `repository/knowledge.go`、`handler/chat.go`、`KnowledgeSearch.mjs`、`StudentChat.mjs` 的 citations/evidence_missing | 2 条：证据门槛 top-four 问答拦截、三路径（API/MySQL/Qdrant/浏览器）与伪造身份/跨账号场景补齐 | 归档，列未完成项 |

## C 类：伞形大纲，标注取代关系后留底（3 个）

| Change | 已落地去向 | 仍属 deferred 的条目 | 建议动作 |
| --- | --- | --- | --- |
| 2026-11-04-published-info-search | 公开浏览与目录三级下钻 → B 批 `institution-catalog-drilldown`；上传/审核链 → 11-16 两个 change | 每日采集器与调度、来源快照/指纹留存、跨学科检索、咨询功能、第三方来源审批 | 归档为历史提案，注明取代与 deferred，不并入基线 |
| 2026-11-20-student-functional-foundation | 档案/三档报告/志愿锁定 → C 批 `positioning-and-simulation`；角色导航 → A 批 `role-scoped-navigation`；目录 → B 批 | 真实 outcomes 数据集、外部模型提供方审批、每日采集器、migration 009 幂等搜索元数据、教师证据覆盖页、2.8a 教师定位详情页 | 归档为历史提案，挂接三个已归档 change，deferred 清单保留 |
| 2026-11-29-role-and-catalog | 被 A 批 `2026-11-29-a-role-navigation`、B 批 `2026-11-30-b-catalog-drilldown`、C 批 `2026-12-01-c-positioning-and-simulation` 直接取代 | 无独立遗留项 | 废弃归档，注明被上述三个 change 取代 |

## 处置结果（2026-11-30 已确认执行）

1. 分类口径已确认：A/B/C 三类按上表归档；B 类归档但不并入长期基线，deferred 项如实留底。
2. 20 个旧 change 已全部移入 `openspec/changes/archive/`；`openspec/specs/` 长期基线只保留已验收能力，未回灌 B/C 类 Requirement。
3. `release-rollback` 历史标签/提交缺失：本轮按非必需红留底处理，冻结前不补制品；后续若要转必需，需先补一条可用发布制品。

归档后 `python3 scripts/check_flow.py --mode observe/strict` 均为 0 条记录、退出 0；OpenSpec strict 校验 7 个基线 0 失败。
