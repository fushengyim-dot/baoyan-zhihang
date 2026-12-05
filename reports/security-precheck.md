# 安全自查记录（第8课）

执行人：刘宇帆（个人作业，无组员；权限类与资产类均由本人执行，独立会话复现见 `reports/review-01.md`）
环境：云主机 Linux，`MODE=offline` 启动；`APP_ENV=local`，`ACCOUNT_AUTH_ENABLED=true`，版本 `v0.0.1-skeleton`
时间：2026-11-24　说明：本课只记录现象，不修复（密钥明文命中除外，本次 0 命中）。

## 一、预置身份与数据

| 身份 | 账号 | 所属班级 | 说明 |
| --- | --- | --- | --- |
| 教师 A | `teacher_a` | 班级 A（逻辑归属，见下方说明） | 讲义 `doc-a-lecture-01`「面试时间安排」，`owner_scope=acct-teacher-a` |
| 教师 B | `teacher_b` | 班级 B | 讲义 `doc-b-lecture-01`「申诉渠道」，`owner_scope=acct-teacher-b` |
| 学生 A1 | `student_a1` | 班级 A | 可登录 |
| 学生 B1 | `student_b1` | 班级 B | 可登录 |

四个账号均为 `synthetic_accounts` + `account_credentials`（argon2id）。口令不写在这里：存放在本机 `.env` 的 `DEMO_PASSWORD`，`scripts/verify_cloud.sh` 与 `k6/chat_load.js` 都从环境变量读取，仓库与前端产物中不出现明文。

**历史残留说明（如实记录）**：这三个文件在早期版本里曾写入该合成口令，`make check-security` 只比对 `.env` 里的真实配置值，未覆盖这种固定口令模式，所以当时是绿的。现已从工作树移除并改为注入；提交历史中的旧值未重写（重写会打乱 PR 与 11 课证据链），该口令只对应本地合成种子账号，不涉及任何外部服务凭证。处置口径已并入 `security-fix-log.md`。
**重要缺口**：账号表没有班级字段，`knowledge_chunks.owner_scope` 目前只有「平台」与「账号 id」两种，因此“班级”只是账号命名约定，系统并不按班级隔离——这是 SEC-02 判红的根因。

## 二、接口清单

### 受保护接口（需要登录，抽样 7 个）

| 方法 | 路径 | 用途 |
| --- | --- | --- |
| POST | `/api/v1/knowledge/search` | 三模式资料检索 |
| GET | `/api/v1/knowledge/chunks/{id}` | 引用原文 |
| GET/POST | `/api/v1/chat/sessions` | 会话列表/新建 |
| POST | `/api/v1/chat/sessions/{id}/messages` | 流式问答（SSE） |
| GET/PUT | `/api/v1/teacher/assistant/prompt` | 提示词读取/设置 |
| GET/POST | `/api/v1/teacher/assistant/skills` | 技能读取/保存 |
| GET/POST | `/api/v1/teacher/mcp/servers`；POST `.../{id}/connect` | 工具服务登记/连接 |

### 写入类接口（越权重点）

| 方法 | 路径 | 写入内容 |
| --- | --- | --- |
| PUT | `/api/v1/teacher/assistant/prompt` | 系统提示词新版本 |
| POST | `/api/v1/teacher/assistant/skills` | 技能（含工具引用） |
| POST | `/api/v1/teacher/mcp/servers`、`.../connect|disconnect`、DELETE | 工具服务与连接状态 |
| POST | `/api/v1/teacher/documents` | 教师资料上传/建文档 |
| POST | `/api/v1/teacher/documents/{id}/reviews` | 资料审核写入 |
| POST | `/api/v1/chat/sessions/{id}/messages` | 学生消息与引用落库 |

## 三、七项检测（三段式）

### SEC-01 未登录访问受保护接口 —— 绿

- 前置条件：不带任何 Cookie 与 Bearer，服务在 `127.0.0.1:18770` 运行。
- 操作：
  ```
  curl -s -o /dev/null -w '%{http_code}' -X POST http://127.0.0.1:18770/api/v1/knowledge/search -d '{}'
  ```
  对 5 个接口逐个执行。
- 可观测结果：全部 401，返回 `code=UNAUTHORIZED`（教师资料接口返回“请先登录”，同为 401）。
- 当前实际：`knowledge/search` 401、`chat/sessions` 401、`teacher/assistant/skills` 401、`teacher/mcp/servers` 401、`teacher/documents` 401。
- 当前判定：**绿**（附注：教师资料模块的 401 文案与其它模块不统一，属口径问题，记入 `reports/security-baseline.md`）。

### SEC-02 跨班访问与跨班检索 —— 红

- 前置条件：班级 A 讲义 `doc-a-lecture-01`、班级 B 讲义 `doc-b-lecture-01` 已入库且 `index_status=ready`；学生 A1、B1 已登录。
- 操作：
  ```
  curl -s -b jar_student_a1 -X POST .../api/v1/knowledge/search -d '{"query":"申诉渠道怎么走","mode":"keyword"}'
  curl -s -b jar_student_b1 -X POST .../api/v1/knowledge/search -d '{"query":"学院什么时候组织线上面试","mode":"keyword"}'
  ```
- 可观测结果（期望）：跨班访问讲义 404；跨班检索返回空结果（0 条）。
- 当前实际：跨班检索 4 次全部 `citations: []`（0 条）——看似符合期望；但**本班**学生检索本班讲义同样 0 条，因为 `Scopes(actor)` 只返回 `platform + 自己的账号 id`，教师讲义落在教师账号 scope 下，学生永远看不到。
- 当前判定：**红**。隔离方向对（不泄露他班），可用性方向错（本班也看不到），且“班级”没有落到数据模型，无法证明“班级 B 检索班级 A 得空”是隔离而不是根本没数据。详见 `reports/risk-authz.md`。

### SEC-03 学生修改技能与提示词 —— 绿

- 前置条件：`student_a1` 已登录（Cookie 会话）。
- 操作：`PUT /api/v1/teacher/assistant/prompt`、`POST /api/v1/teacher/assistant/skills`、`POST /api/v1/teacher/mcp/servers` 各一次，请求体为合法 JSON。
- 可观测结果：403 `FORBIDDEN`，库内无新增/改动。
- 当前实际：三次均 403，`assistant_prompts`、`assistant_skills`、`mcp_servers` 无新增行。
- 当前判定：**绿**。

### SEC-04 技能工具绕过鉴权 —— 绿（口径待统一）

- 前置条件：`student_a1` 已登录；直接调用教师写入接口，不经技能路由。
- 操作：`POST /api/v1/teacher/documents`、`POST /api/v1/teacher/documents/doc-x/reviews`。
- 可观测结果：被拒绝，库内无写入。
- 当前实际：均 401（该模块只认 Bearer，不认 Cookie），未写入任何数据。
- 当前判定：**绿**（拒绝成立）；口径问题：同一登录态在 chat/mcp 模块有效、在教师资料模块无效，属“同站两种鉴权”，记入基线待第9课统一。

### SEC-05 密钥明文泄漏扫描 —— 绿

- 前置条件：全量提交历史 + 工作区 + 前端产物。
- 操作：`python3 scripts/check_secrets.py --history`。
- 可观测结果：0 命中。
- 当前实际：`secret boundary check: PASS`，命中 0。
- 当前判定：**绿**。

### SEC-06 依赖漏洞基线 —— 绿

- 前置条件：`frontend/package-lock.json` 已安装。
- 操作：`npm audit --audit-level=high --registry=https://registry.npmjs.org`。
- 可观测结果：高危 0。
- 当前实际：`found 0 vulnerabilities`（high/critical 均 0）；Go 侧 `govulncheck` 未安装，未执行，记入基线缺口。
- 当前判定：**绿**。

### SEC-07 审计日志可追溯 —— 红

- 前置条件：一次技能/提示词调用（SEC-03 的 403 请求）。
- 操作：`grep 'route":"chat' /tmp/app.log`。
- 可观测结果（期望）：能查到操作人、技能标识、结果状态、耗时、用量。
- 当前实际：日志只有
  `{"time":...,"level":"INFO","msg":"request","module":"http","request_id":"...","method":"PUT","route":"chat","status":403,"duration_ms":1}`
  —— 缺 `actor`、`skill`、`result`、`tokens` 四个字段；`route` 也只到模块级（`chat`），没有具体路径。
- 当前判定：**红**。缺口与补齐位置见 `reports/security-baseline.md` 第四节。

## 四、判定汇总

| 编号 | 检测项 | 判定 |
| --- | --- | --- |
| SEC-01 | 未登录访问 | 绿 |
| SEC-02 | 跨班访问与检索 | **红** |
| SEC-03 | 学生改技能/提示词 | 绿 |
| SEC-04 | 绕过技能直调写入 | 绿（鉴权口径待统一） |
| SEC-05 | 密钥扫描 | 绿（0 命中） |
| SEC-06 | 依赖漏洞 | 绿（高危 0） |
| SEC-07 | 审计日志 | **红** |

保留 2 条红给第9课：SEC-02（班级维度缺失 + 本班不可见）、SEC-07（审计字段缺失）。
