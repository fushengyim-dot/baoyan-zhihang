# 第4课 可追溯知识检索 验收记录（2026-11-24）

环境：Linux 云主机，Go 1.27.4（工具链自动获取），Node 22，MySQL 8.0.46（本机实例，ngram_token_size=2），Qdrant 1.12.4（本机二进制，cosine），嵌入端点使用本机替身（`POST /embeddings` 返回 2048 维）。生产编排中 Qdrant 仍不映射宿主端口。

## 本轮实现

| 层 | 文件 | 作用 |
|---|---|---|
| 迁移 | `backend/internal/adapter/migrations/012_knowledge_chunks.sql` | `knowledge_chunks` 表：正文、`start_char`/`end_char`、`document_title`、`heading_path`、`index_status`、`active`；`FULLTEXT(body) WITH PARSER ngram` |
| 仓储 | `backend/internal/adapter/knowledge_chunks.go` | 切片写入/替换、状态更新、按文档停用、ngram 关键词检索、按 `chunk_id` 回表、按文档计数 |
| 来源 | `backend/internal/adapter/knowledge_source.go` | 只读取 `published` 修订；`ListPublishedDocuments` 支持重建 |
| 向量 | `backend/internal/adapter/qdrant_index.go` | `campusclaw_chunks` 集合（`size=2048`、`Cosine`）、按 UUID 写入、按 `document_id` 删除、检索时带 `owner_scope` 过滤与 0.35 阈值 |
| 索引 | `backend/internal/service/knowledge_index.go` | 800/80 自动切片 → 写 MySQL → 逐片嵌入 → 写 Qdrant；任一步失败保留原文并把切片标记 `failed`，不写残缺向量 |
| 检索 | `backend/internal/service/knowledge_retrieval.go` | `keyword` / `vector` / `hybrid` 三条独立路径；混合用 RRF `k=60`；结果按主键回表生成带序号引用 |
| 接口 | `backend/internal/handler/knowledge.go` | `POST /api/v1/knowledge/search`，`GET /api/v1/knowledge/chunks/{chunk_id}`；作用域只取会话主体，未知字段/跨站/查询串一律拒绝 |
| 装配 | `backend/cmd/server/main.go` | 学生/教师登录模式下启用；发布/撤回在 `TeacherReviews` 内触发索引与清理 |
| 重建 | `backend/cmd/knowledge-reindex` | 从已发布修订重建全部切片与向量，可重复执行 |

## 真实依赖联调结果

命令（凭据仅在本机进程环境）：

```
KNOWLEDGE_TEST_MYSQL_DSN='kt:***@tcp(127.0.0.1:3306)/knowledge_test?parseTime=true' \
KNOWLEDGE_TEST_QDRANT_URL='http://127.0.0.1:6333' \
go test ./internal/adapter/ -run TestRealKnowledgeRetrievalMySQLQdrant -v
```

输出：

```
indexed chunks=2
keyword citations=1 first="示例大学计算机学院推免实施细则\n\n一、申请条件。申请人须为计算机相…"
vector citations=1 score=1.000
PASS
```

判据对照：

| 课程判据 | 证据 | 结果 |
|---|---|---|
| 切片正文与偏移只在 MySQL | `knowledge_chunks.body` / `start_char` / `end_char`；Qdrant payload 仅 `chunk_id`、`document_id`、`revision`、`sequence`、`owner_scope` | 通过 |
| 集合参数 | `GET /collections/campusclaw_chunks`：`size=2048`、`distance=Cosine`、`points_count=2` | 通过 |
| 原词关键字命中不产生问句向量 | 关键词检索前后替身调用计数不变（用例断言 `embedder.calls` 仅等于索引阶段次数） | 通过 |
| 向量命中后按主键回表 | 向量结果仅返回 `chunk_id`，服务层 `ChunkByID` 取回正文、标题与偏移；越权/失效主键直接跳过 | 通过 |
| 相似度阈值 0.35 | 检索请求体 `score_threshold=0.35`（Qdrant 请求断言） | 通过 |
| 混合 RRF `k=60` | 两条列表按 `1/(60+rank+1)` 融合，命中项保留 `retrievers` 来源 | 通过 |
| Qdrant 停用 | 向量/混合返回 `ErrVectorUnavailable`（HTTP 映射 503）；关键词仍返回 MySQL 结果 | 通过 |
| 撤回后不可检索 | `WithdrawDocument` 先停用 MySQL 切片再删向量；停用后关键词与向量均不再返回该文档 | 通过 |
| 隔离由服务端会话提供 | 作用域固定为 `[platform, 会话主体]`；另一学生私有切片不出现在本学生结果中，本人可检索；请求体带 `actor` 字段被 400 拒绝 | 通过 |
| 嵌入失败保留原文 | 用例 `TestIndexerKeepsTextWhenEmbeddingFails`：切片仍写入、状态 `failed`、Qdrant 无写入 | 通过 |
| 索引可重建 | `go run ./cmd/knowledge-reindex` → `documents=1 indexed_chunks=2 failed=0`，状态全部 `ready` | 通过 |
| 无证据不生成回答 | `TestNoEvidenceProducesEmptyCitationsWithoutEmbedding`：`citations` 为空且不调用网关 | 检索侧通过，问答侧待第5课 |

## 自动化门禁

```
go build ./...                  PASS
go vet ./...                    PASS
go test ./...                   PASS（含新增 service/handler/adapter 用例）
npm test                        PASS（50 条前端用例）
npm run build                   PASS
openspec validate --all --strict PASS（21/21）
python3 scripts/run_course_acceptance.py → 自动检查全部 PASSED，整体仍 INCOMPLETE（待人工/容器项）
```

## 真实课程网关回归

密钥只写入本地 `.env`（`chmod 600`，被 `.gitignore` 覆盖），没有进入仓库、日志或提交。实测结论：

```
POST /v1/embeddings  HTTP 200  model=course-embedding  dim=2048  usage.prompt_tokens=25
KNOWLEDGE_TEST_REAL_EMBEDDING=true go test -run TestRealGatewayVectorRecallSemanticParaphrase
  real-embedding chunks=2
  real-embedding vector hit score=0.447（问句“学院一般什么时间组织线上面试”，片段正文没有同词）
  real-data hybrid retrievers=[keyword]
  real-data keyword hit（问句“申诉渠道”）
  PASS
```

同一次回归暴露并修掉一个真实缺陷：网关对中文短问句返回的 `usage.prompt_tokens` 会略大于 UTF-8 字节数（“申诉渠道怎么走”21 字节 / 22 tokens），而预算预留按字节数估算，导致合法响应被判成 `embedding response usage is invalid`。现改为按 `2×字符数+8` 与 `字节数+8` 取大值预留，并补 `TestEmbeddingGatewayAcceptsTokenCountAboveByteLength` 回归。

阈值 0.35 下的真实分数分布（同一份招生材料，2 个切片）：

| 检索问句 | 最佳分数 | 是否达到 0.35 |
| --- | --- | --- |
| 学院一般什么时间组织线上面试 | 0.446 | 是 |
| 成绩排名要求前百分之多少 | 0.418 | 是 |
| 申诉渠道与材料复核流程 | 0.519 | 是 |
| 九月组织线上面试的具体时间 | 0.340 | 否 |
| 面试大概什么时候进行 | 0.270 | 否 |

说明：`course-embedding` 对措辞较远的改写打分偏低，0.35 阈值会挡掉一部分远距离改写，这正是混合检索存在的意义——关键词仍能命中“面试”“申诉”这类词面线索。本轮不调整阈值，因为 0.35 是课程硬性判据。

## 学生检索页与告知文案

新增 `/knowledge`「可追溯资料检索」页（`frontend/src/KnowledgeSearch.mjs`）：默认混合模式，可切关键词/语义；问句上限 200 字、返回条数 1–20（默认 4）；结果按 `ordinal` 编号、带标题/小节/片段序号/分数/来源检索器，并可点开 `/api/v1/knowledge/chunks/{id}` 核对原文；`VECTOR_DISABLED` 提示切关键词、503 提示“没有生成替代分数”，两种情况都不渲染结果列表。

页面告知文案（用户已确认允许问句外发后落地）：

> 语义或混合检索时，你输入的检索问句会发送到课程提供的向量服务换算成向量；问句原文不落库、不写操作记录，也不会连同你的档案内容一起发送。只想在本机检索时请切换到关键词模式。

## 尚未通过

- 浏览器端到端场景：需要真实 Compose 运行环境，云主机无法跑容器（`CapEff=0`、无 `iptables` 权限、转发开关只读），留待本地 Docker 或 CI。
- 第5课流式问答与引用编号联动未实现，`docs/` 中暂无引用顺序证据。

## 复现步骤

1. `mysql -uroot -e "CREATE DATABASE knowledge_test"`，导入 `backend/internal/adapter/migrations/*.sql`（`MigrateN3` 自动执行）。
2. 启动 Qdrant：`QDRANT__STORAGE__STORAGE_PATH=./storage ./qdrant`。
3. 启动 2048 维嵌入替身（或配置真实 `EMBEDDING_BASE_URL`，仅允许 `https://ai-gateway.devops.hello1023.com/v1`）；真实回归加 `KNOWLEDGE_TEST_REAL_EMBEDDING=true`。
4. 运行上面的 `go test` 命令，再用 `cmd/knowledge-reindex` 重建索引。
