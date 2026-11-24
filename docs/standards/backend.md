# 后端开发规范

## B1 分层与依赖方向

`handler → service → repository 接口`；`adapter` 实现接口；`cmd` 组装。

| 编号 | 约束 | 检查方式 |
| --- | --- | --- |
| B1.1 | service 不得导入 `net/http`、`database/sql`、`adapter` | `python3 scripts/check_architecture.py` |
| B1.2 | handler 不得导入驱动或 adapter 实现 | 同上 |
| B1.3 | 迁移只在 `adapter/migrations` 内，按编号只增 | 目录文件名连续且无删除 |

## B2 接口命名与版本

- 路径 `/api/v1/<资源>`，资源用复数名词；动作用 HTTP 方法表达，禁止 `/doXxx`。
- 教师专属接口前缀 `/api/v1/teacher/`，学生 `/api/v1/chat/`、`/api/v1/knowledge/`。
- 新增接口必须同时进 `openapi.go` 与 `apitest/cases/api/v1/...` 同路径目录。

## B3 请求与响应结构

成功：`{"code":"OK","data":{...}}`；失败：`{"code":"<错误码>","data":null,"message":"<可读说明>"}`。
列表统一 `{"items":[...]}`；分页用 `limit`（默认 20、上限 100），不接受无上限查询。

## B4 错误码清单（唯一来源）

| 码 | HTTP | 含义 |
| --- | --- | --- |
| `INVALID_ARGUMENT` | 400 | 参数缺失/类型/范围/格式错误 |
| `UNAUTHORIZED` | 401 | 无令牌或令牌无效 |
| `FORBIDDEN` | 403 | 身份不对（学生调教师接口等） |
| `NOT_FOUND` | 404 | 资源不存在或不属于当前账号（越权一律 404） |
| `CONFLICT` | 409 | 版本/唯一键冲突 |
| `VECTOR_DISABLED` | 403 | 向量能力关闭或问句不允许外发 |
| `DEPENDENCY_UNAVAILABLE` | 503 | MySQL/Qdrant/网关不可达 |
| `INTERNAL` | 500 | 未预期错误，不返回内部细节 |

判据：同一语义不得出现两个码；`apitest` 断言必须匹配码，不能只看 HTTP 状态。

## B5 参数校验位置

- 语法与类型：handler 解码时校验，失败 `INVALID_ARGUMENT`；
- 业务规则（上限、格式、引用是否存在）：service 校验；
- 数据库约束：迁移里写 `CHECK`/唯一键，作为最后一道。
- 非法筛选必须明确报错，禁止“忽略非法条件返回全量”。

## B6 数据访问与事务

| 编号 | 约束 | 判据 |
| --- | --- | --- |
| B6.1 | 事务内不得夹带外部调用（HTTP/网关/向量库） | 代码评审 + 单测注入慢依赖观察事务时长 |
| B6.2 | 排序必须有唯一兜底键（如 `created_at, id`） | 分页两次请求无重复/漏项 |
| B6.3 | 并发写用唯一键或行锁保证幂等 | 并发用例只产生一条记录 |
| B6.4 | 多表写按“先主后从、先约束后数据”顺序 | 迁移评审记录 |

## B7 幂等声明

每个写接口在 Swagger `description` 写明：是否幂等、幂等键是什么、重复提交的结果。
示例：技能保存按“教师+名称+版本”唯一，重复提交返回同一版本。

## B8 配置外置

- 全部来自环境变量，`config.Load` 启动即校验，缺必填项直接失败退出（不带着空值运行）。
- 配置键三处一致：`config.go`、`compose.yaml`（api 服务）、`.env.example`。
- 检查方式：`python3 scripts/check_env_parity.py`（已纳入 `make check`）。
