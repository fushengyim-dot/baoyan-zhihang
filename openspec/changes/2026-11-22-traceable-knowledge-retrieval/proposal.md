# 可追溯知识检索与问答

## Why
课程第4课要求材料切片、嵌入、关键词/向量/混合检索及原文溯源；本仓库当前只保存提取段落并检查Qdrant健康，没有实际向量索引或检索。课程第5课要求在检索后才生成回答并显示引用。本项目不采用课程示例中的班级模型；学生明确要求每位学生只能检索自己的私有资料，公开且已审核发布的招生资料可供所有用户检索。

## What Changes
- 为已审核来源建立可重建的MySQL切片记录，并将向量和最少编号写入Qdrant；MySQL保持正文与来源状态的唯一权威。
- 接入课程网关的`course-embedding`（2048维）和可配置的对话模型；凭据仅由服务端本地环境读取。
- 提供关键词、向量、混合三种独立检索路径及有引用的问答；无依据不调用对话模型。
- 私有材料按服务端会话中的学生主体ID隔离；忽略请求提供的其他主体标识。公开结果只来自已审核发布来源。

## Impact
- Affected specs: `traceable-knowledge-retrieval`
- Affected code: backend retrieval/embedding adapters, additive MySQL migration, Qdrant collection, teacher indexing workflow, student information UI and verification evidence.
- Compatibility: only additive tables/indexes and new opt-in routes/configuration; no source document or student record is rewritten.
- No external Go dependency is needed. Real private student text remains excluded from external model requests until the owner approves the input scope and in-product notice. Synthetic acceptance tests may call only local fakes; a separate synthetic gateway probe already confirmed the model endpoint and 2048 dimension.
