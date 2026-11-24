## ADDED Requirements

### Requirement: 规范可被 Harness 直接读到
仓库 MUST 包含根目录 `AGENTS.md`、`.cursor/rules/` 常驻规则与 `docs/standards/` 权威判据；无会话历史时只给仓库路径即可产出符合分层的代码。

#### Scenario: 新会话按规则写出合规代码
- **WHEN** 只给仓库路径并要求新增一个教师接口
- **THEN** 代码位于 handler/service/repository/adapter 分层，service 不导入 `net/http` 或 `database/sql`，并同步更新 `openapi.go` 与同路径 `apitest` 用例

#### Scenario: 违反分层被门禁拦下
- **WHEN** service 中导入 `database/sql` 后运行 `python3 scripts/check_architecture.py`
- **THEN** 退出码非零并指出文件与导入项

#### Scenario: 参数非法
- **WHEN** 以非法服务名 `Bad Name` 调用 `POST /api/v1/teacher/mcp/servers`
- **THEN** 返回 400 且 `code=INVALID_ARGUMENT`，库内无新记录

#### Scenario: 无权限
- **WHEN** 学生令牌请求 `GET /api/v1/teacher/mcp/servers`
- **THEN** 返回 403 且 `code=FORBIDDEN`

#### Scenario: 资源不存在
- **WHEN** 教师令牌对不存在的 `server_id` 调用连接接口
- **THEN** 返回 404 且 `code=NOT_FOUND`，连接状态不变

#### Scenario: 依赖不可达
- **WHEN** MCP 服务未启动时执行连接
- **THEN** 返回 502/503 且服务仍为未连接，技能引用校验失败

### Requirement: 配置三处一致
`config.go` 读取的每个键 MUST 在 `compose.yaml` 的 api 服务注入，并在 `.env.example` 有键名；密钥类键只留键名。

#### Scenario: 新增配置项必须同步
- **WHEN** `config.go` 新增读取键而 compose 或 `.env.example` 未同步
- **THEN** `python3 scripts/check_env_parity.py` 退出码非零并列出缺失键；补齐后输出 PASSED

#### Scenario: 密钥类键不允许写值
- **WHEN** `.env.example` 中 `CHAT_API_KEY` 写了真实值
- **THEN** 检查失败并提示“密钥类只留键名”

#### Scenario: 缺失必填配置启动失败
- **WHEN** 未设置 `MYSQL_HOST` 直接启动服务
- **THEN** 进程以非零码退出并说明缺失键，不进入监听状态

### Requirement: 一键验收可在无容器环境执行
`make check` MUST 在有 Docker 时走容器判据、无 Docker 时退回同参数离线流水线，并明确标注模式。

#### Scenario: 云主机无 Docker
- **WHEN** `docker info` 失败时执行 `make check`
- **THEN** 输出 `MODE=offline`，逐项打印结果，全绿时 `RESULT=PASSED` 且退出码 0

#### Scenario: 有 Docker
- **WHEN** 本机 Docker 可用时执行 `make check`
- **THEN** 输出 `MODE=docker` 并运行 `compose.test.yaml` 的 checks 服务

#### Scenario: 任一检查失败
- **WHEN** 前端存在失败用例
- **THEN** 输出 `RESULT=FAILED`、退出码非零，并打印失败项名称

#### Scenario: 集成测试缺少依赖
- **WHEN** 真实库集成测试未配置连接串
- **THEN** 测试显式 skip 并说明缺少的变量，不静默记为通过
