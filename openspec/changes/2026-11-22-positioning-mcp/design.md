# 定位流程 MCP 工具设计

## 运行路径
账号会话中，定位服务创建一次性 MCP ClientSession；该客户端经 Go SDK 的 in-memory transport 连接本进程的 MCP Server，发现有序工具列表后只调用定位 Skills 需要的工具。每次定位调用结束即关闭 session，不跨请求或账号复用。外部模型调用继续关闭；本地 Agent 负责固定、可追溯的步骤编排。

采用官方 Go SDK `github.com/modelcontextprotocol/go-sdk` v1.8.0，支持 MCP 2026-07-28 及旧版兼容协议；该版本要求 Go 1.25.0，本项目 `backend/go.mod` 当前声明 Go 1.27.4。对照 v1.7.0，v1.8.0增加了消息体/事件/stdio帧大小限制及传输会话泄漏、死锁和关闭流程修复，因此采用较新的稳定版。协议和 SDK 依据：[MCP 官方工具规范](https://modelcontextprotocol.io/specification/2026-07-28/server/tools)、[MCP 官方传输总览](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports)、[官方 Go SDK v1.8.0发布说明](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.8.0)、[官方 Go SDK 与版本兼容表](https://github.com/modelcontextprotocol/go-sdk)。

SDK 的 in-memory transport 仅用于进程内 MCP 消息，不开启网络服务。将来若需跨进程调用，应另行设计 Streamable HTTP、来源校验、认证和部署边界，不得直接改成监听端口。

## 工具白名单

工具按固定名称排序，参数结构严格限制并设置长度/数量上限：

1. `get_own_profile`：读取会话当前学生最新档案；无账号ID参数，教师和匿名调用不可用。
2. `search_published_catalog`：按关键词和目录类型筛选教师已发布的院校、项目或导师记录；最多返回20条及其来源类型、链接和版本；不暴露草稿、撤回记录或内部去向原始数据。
3. `get_approved_positioning_evidence`：读取当前定位允许使用的已审核证据；返回来源和版本元数据。当前若仅有虚构 fixture，结果必须保留合成标记。

每个工具从闭包/服务端会话获取 actor；MCP 参数不含 owner/account/student ID。服务按受限 repository 接口查询，不接受 SQL、表名、任意 URL、路径或写入指令。请求身份按当前会话解析，不因 MCP session 持久化而缓存。

## 安全与故障
- 使用 SDK 自带 JSON Schema 参数校验；学生档案输出限16 KiB，目录/依据每个工具最多20条，单工具结果最多64 KiB；目录字段按现有数据合同校验，查询条件限制为学生本人档案中的专业名称与三种目录类型之一。
- Client/Server 与工具只在背景定位包内组装，信息检索和教师页面不注册 MCP 调用路径。
- MCP 初始化、发现、工具列表或工具调用失败时，定位生成返回通用依赖失败；日志只记录工具名、结果类别和请求ID，不记录档案、工具参数、模型上下文或 evidence 文本。
- 未授权身份、教师角色或主体被篡改时拒绝调用；跨学生请求不泄露档案是否存在。
- Skills 继续负责业务判断与证据解释，MCP 只提供已授权数据读取。学生摘要不包含内部状态、覆盖率或原始证据映射；教师已有受权的详细视图保留内部依据。

## 依赖与兼容
新增 SDK 前须核验其直接及间接依赖的许可证并登记 `docs/dependencies.md`；使用上游精确 `go.mod`/`go.sum`，不得手工编造校验值。运行依赖扫描并审阅锁文件差异。若 Go 工具链/网络不可用，可完成受控源代码与规约，但依赖解析、编译、行为测试和扫描仍标未验证。
