# 第5课验收记录：提示词、技能与流式会话

## 交付范围

- 教师侧：`PUT/GET /api/v1/teacher/assistant/prompt` 版本化提示词；`POST/GET /api/v1/teacher/assistant/skills` 技能（`guidance` 至少一条），非教师一律 403。
- 学生侧：`POST/GET /api/v1/chat/sessions`、`GET /api/v1/chat/sessions/{id}`、`GET/POST .../messages`；发送消息返回 `text/event-stream`。
- 事件顺序固定：`meta`（引用编号、技能、工具状态、`evidence_missing`）→ `delta` 正文 → `done`（用量、条数）或 `error`。
- 先检索后生成：检索在模型调用之前；检索为空时写入固定说明并**不调用模型**（单测断言 gateway 调用数为 0）。
- 引用编号与列表顺序一致：编号来自 `KnowledgeRetrieval.toCitations` 的 `ordinal`，并原样落库，回读不会漂移。
- 鉴权：新接口同时接受 `Authorization: Bearer <token>` 与同站 `n3_session` Cookie；无令牌 401，角色不符 403，会话不属于本人按 404 处理。
- 文档：`/openapi.json` 与 `/docs`（Swagger UI，可粘令牌试调）；契约覆盖登录、检索、提示词/技能、会话创建与流式消息。
- 接口测试：`apitest/cases/api/v1/...` 按 URL 组织，`python3 apitest/run_all.py` 生成不入库的 HTML 报告。

## 数据与配置

新增迁移 `013_chat.sql`：`assistant_prompts`（教师 + 版本唯一、旧版自动停用）、`assistant_skills`（名称 + 版本唯一，含 `tools` JSON）、`chat_sessions`、`chat_messages`（`session_id + sequence` 唯一，`citations` JSON 原样保存）。

配置：`CHAT_BASE_URL / CHAT_MODEL / CHAT_API_KEY / CHAT_TIMEOUT_SECONDS / CHAT_MAX_TOKENS`，缺任一项则对话接口不挂载；密钥只来自本机 `.env`，`.env.example` 只留键名。

## 证据

```
go test ./internal/service/ -run Chat                 PASS（无证据不调用模型、引用顺序、跨账号 404、提示词约束）
go test ./internal/handler/ -run "Chat|OpenAPI"       PASS（Bearer 401、SSE 首帧 meta、学生改提示词 403、契约可读）
npm test                                              PASS（53 条，含流式解析与“无证据不编答案”）
npm run build                                          PASS
CHAT_REAL_TEST=true go test ./internal/adapter/ -run TestRealChatGatewayStreamsOnlyAnswerText
  real chat answer chars=65 prompt_tokens=99 completion_tokens=201  PASS
```

真实网关验证说明：适配器只转发 `delta.content`，`reasoning_content` 被丢弃（单测 `TestRealChatGatewayStreamsOnlyAnswerText` 断言不出现 `reasoning_content`）。

## 复现

1. 本地 `.env` 填 `CHAT_*`（与 `EMBEDDING_*` 同一把课程密钥）。
2. `docker compose up --build -d --wait`（或本机 `go run ./cmd/server`）。
3. `API_BASE=http://127.0.0.1:18770 STUDENT_USERNAME=... STUDENT_PASSWORD=... TEACHER_USERNAME=... TEACHER_PASSWORD=... python3 apitest/run_all.py`。
4. 浏览器打开 `/docs`，用登录返回的令牌试调 `POST /api/v1/chat/sessions/{id}/messages`，观察 `meta → delta → done`。

## 未完成（依赖环境或第10课）

- 浏览器端“两人同时在线”演示与录屏，需要在可运行 Compose 的机器上完成（云主机无法跑容器）。
- 第10课的 3 人反馈记录需真实使用者。
