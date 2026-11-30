# 定位流程 MCP 受控工具链

## Why
学生背景定位目前由本地合成 Skill 直接读取硬编码 fixture；产品规约要求 MCP 工具和定位 Agent，但仓库没有 MCP 客户端、服务端或受控工具注册。需要把工具边界落到可互操作的协议实现，并保持账号归属由服务端决定。

## What Changes
- 定位流程通过官方 Go MCP SDK 建立客户端与服务端；工具只限读取当前学生档案、教师已发布的院校/项目/导师目录和已审核定位证据。
- MCP 调用只在平台后端进程内运行，不新增监听端口或外部服务；工具身份从当前已认证学生会话绑定，不从模型或工具参数接受账号标识。
- Agent 只协调受控 MCP 工具与版本化定位 Skills；学生信息检索仍直接使用已发布信息接口。
- 增加协议、工具白名单、跨账号隔离、工具错误和敏感数据边界验证；更新第三方依赖登记。

## Non-Goals
- 不开放任意 SQL、文件系统、外部 URL 抓取、教师写入、审核、发布、撤回或删除工具。
- 不启用外部模型调用，不导入尚未提供的历年去向数据库，不把合成 fixture 称为真实估算。
- 不增加公网 MCP 端点、独立 MCP 容器或额外网络监听端口。

## Impact
- Affected capability: `student-functional-foundation` 的定位 Agent、MCP 与 Skills 要求。
- Affected code: backend positioning service、MCP tool registry/client、account-auth integration and tests.
- Dependency: official `github.com/modelcontextprotocol/go-sdk` pinned to v1.8.0; license, transitive dependencies, `go.sum`, and security scan must be recorded before implementation is accepted.
- Security: each request is bound to the authenticated student identity; model-controlled inputs cannot change the actor or access another account.
