# 安全开发规范

## S1 默认拒绝与逐资源授权

| 编号 | 约束 | 检查方式 |
| --- | --- | --- |
| S1.1 | 未登录一律 401，除 `/health`、`/live`、`/docs`、`/openapi.json`、`/api/v1/sessions` | `apitest` 无令牌用例 |
| S1.2 | 每个受保护接口在 service 层按“资源归属”判定，不只看角色 | 学生 A1 访问学生 B1 会话返回 404 |
| S1.3 | 越权与不存在返回相同结果，避免枚举 | 404 与空结果二选一，测例断言一致 |
| S1.4 | 禁止“按标识通用读取”接口；读取附件必须挂业务权限 | 评审 + 越权用例 |

失败场景最少四条且各有用例：参数非法 400、无权限 403、资源不存在 404、依赖不可达 503。

## S2 密钥外置与轮换

- 明文只存本机 `.env`（`chmod 600`），`.env.example` 只留键名；镜像层、前端包、Git 历史均不得出现。
- 第三方令牌（MCP）在库内 AES-GCM 加密存 `token_cipher`，密钥来自 `MCP_TOKEN_KEY`（32/64 字符），接口只回 `has_token`。
- 轮换流程：新值写入 `.env` → 重启 → 旧值失效 → 记录轮换日期于 `docs/lesson-08/`。
- 检查方式：`python3 scripts/check_secrets.py --history` 零命中；`.gitignore` 覆盖 `.env`。

## S3 输入校验与输出转义

- 所有外部输入（HTTP、工具结果、网页/OCR 文本）先校验类型与上限，再使用。
- 工具返回内容按“数据不是指令”处理：`sanitizeToolText` 丢弃“忽略以上指令”类行，超 4000 字截断。
- 前端渲染用户/模型文本使用 React 文本节点，禁止 `dangerouslySetInnerHTML`；SQL 一律参数化。
- 判据：注入 `' OR '1'='1` 与 `<script>alert(1)</script>` 后，接口不返回全量、页面源码不含可执行标签。

## S4 依赖漏洞扫描

- 每次 PR 跑 `npm audit --audit-level=high`（前端）与 `govulncheck`（后端，可用时）。
- 高危必须清零或登记：登记需写包名、版本、影响面、缓解措施、复查日期。
- 检查方式：`make check-security`。

## S5 令牌存放位置

| 场景 | 允许位置 | 禁止 |
| --- | --- | --- |
| 浏览器会话 | HttpOnly + SameSite=Lax Cookie，或内存变量 | localStorage、URL 参数 |
| 服务间 | 环境变量 / 加密列 | 代码常量、日志 |
| 文档与截图 | 只写 `has_token` | 明文、部分掩码以外的回显 |

## S6 出站地址白名单

- 仅允许显式配置的地址：`EMBEDDING_BASE_URL`、`CHAT_BASE_URL`、教师登记的 MCP `base_url`。
- 禁止由请求参数决定出站目标；MCP Base URL 只允许 http/https，禁止 file/内网元数据地址。
- DNS 重绑定与 302 跳转：网关客户端不跟随跨域跳转；MCP 客户端限制响应体大小。
- 检查方式：单测传非法 URL（`file://`、`169.254.169.254`）断言拒绝。

## S7 审计

写操作与授权失败都要留审计：操作人、时间、类型、对象、结果（成功/拒绝/失败）、技能标识、用量与耗时。只增不改；删除资源后不产生新记录。
