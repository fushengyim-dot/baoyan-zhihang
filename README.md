# 保研智航 · 课程作业

按 https://devops.hello1023.com/ 第 1–10 课要求交付的单人项目（个人作业，无小组分工）。

## 从零启动（本机）

1. 复制 `.env.example` 为 `.env`，填入数据库密码与课程网关密钥（密钥只放本机）。
2. 有 Docker：`docker compose up --build -d --wait`，访问 `http://127.0.0.1:18770/health`。
3. 无 Docker：`cd backend && go build -o server ./cmd/server`，按 `.env.example` 注入环境变量后启动；`make check` 会自动选择 `MODE=docker|offline`。

## 一键验收

- `make check`：配置三处一致、密钥扫描、后端/工具服务/前端测试与构建（自动标注模式）。
- `make check-security`：全历史密钥扫描、变异检查、前端依赖审计。

## 目录

- `backend/`：Go 分层（handler → service → repository → adapter）
- `frontend/`：React 页面（检索、对话、教师助手与 MCP 管理）
- `mcp-server/`：独立 JSON-RPC 工具服务（`/mcp`、`/health`）
- `openspec/`：规约与变更
- `docs/standards/`：八类工程规范；`.cursor/rules/`：常驻规则
- `reports/`：安全自查与风险记录
- `apitest/`：按 URL 组织的接口用例
