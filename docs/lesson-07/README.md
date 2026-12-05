# 第7课验收记录：仓库 → 规约 → 规范 → 骨架

时间：2026-11-24　环境：云主机 Linux（无 Docker，`MODE=offline`）

## 一、核查清单逐条

| 项 | 判据 | 结果 | 证据 |
| --- | --- | --- | --- |
| 仓库地址可访问、教师有权限 | 远端仓库 + 主干保护 | 通过 | `https://github.com/fushengyim-dot/baoyan-zhihang`；分支保护必需检查 `gate`/`verify`、`enforce_admins=true`、禁强推；合并走 PR（#16 等）；6 个 tag 已推到 origin |
| 按 README 从零跑起来 | clone → 填 `.env` → 一条命令 → `/health` | 本机通过 | 下方第三节命令与输出；容器一键待本地 Docker |
| 提交历史无密钥明文 | `check_secrets.py --history` 零命中 | 通过 | `make check` 输出“密钥零命中” |
| 变更四份文件齐全 | proposal/design/specs/tasks | 通过 | `openspec/changes/2026-11-24-lesson-07-governance/` |
| `--strict` 校验通过 | `openspec validate --strict` | 通过 | 该变更 `is valid`；仓内 18 个变更全部 valid |
| 每条能力 ≥1 Scenario，失败路径 ≥4 条 | 见 spec | 通过 | 治理变更 3 条能力、13 条 Scenario，其中失败路径 5 条（非法参数/无权限/不存在/依赖不可达/检查失败） |
| 能力与 Scenario 两列对应 | 表格可列出 | 通过 | 见第四节 |
| 五类规范成文且 Harness 可读 | `.cursor/rules/` + `docs/standards/` | 通过 | 六份规则文件 + 八份规范；`AGENTS.md` 指向 |
| 改一次代码验证规范生效 | 生成代码按分层/命名 | 部分 | 第6课代码已按 handler→service→adapter 落地，`check_architecture.py` 通过；独立新会话复测待做 |
| 骨架分层无反向依赖 | service 不导入 http/sql/adapter | 通过 | `scripts/check_architecture.py` |
| 配置全外置且缺失即失败 | 缺 `MYSQL_HOST` 启动非零退出 | 通过 | 输出 `invalid configuration: MYSQL_HOST`，`exit=1` |
| `/health` 免认证 + 依赖状态 | 200 + mysql/qdrant | 通过 | 下方 JSON |
| 日志一行一条 JSON 带请求标识 | 每行可解析、含 `request_id` | 通过 | 下方日志行 |
| 骨架标签存在 | `v0.0.1-skeleton` … `v0.0.6-cloud` | 通过 | `git ls-remote --tags origin` 返回 6 个（2026-12-05 推送） |
| 交叉评审（另一人从零启动） | 独立会话复现 | 不适用 | 本作业为个人作业，无组员；以“无历史独立会话复现 + 提交记录”代替，如实标注非人工审批 |

## 二、规约校验

```
$ openspec validate 2026-11-24-lesson-07-governance --strict
Change '2026-11-24-lesson-07-governance' is valid
```

## 三、骨架启动（本机）

```
$ APP_VERSION=0.0.1-skeleton APP_ENV=local HTTP_ADDR=127.0.0.1:18770 \
  MYSQL_HOST=127.0.0.1 MYSQL_PORT=3306 MYSQL_DATABASE=knowledge_test \
  MYSQL_USER=kt MYSQL_PASSWORD=*** QDRANT_URL=http://127.0.0.1:6333 \
  ACCOUNT_AUTH_ENABLED=true ./server

$ curl -s http://127.0.0.1:18770/health
HTTP 200
{"code":"OK","message":"服务正常","data":{"version":"0.0.1-skeleton",
 "time":"2026-11-24T05:33:09Z","dependencies":{"mysql":"up","qdrant":"up"}},
 "request_id":"105caf0666bb5caa5cce859e56735387"}

$ curl -s -o /tmp/r.json -w '%{http_code}' http://127.0.0.1:18770/api/v1/teacher/mcp/servers
401
{"code":"UNAUTHORIZED","message":"UNAUTHORIZED","data":null,
 "request_id":"b6b3965bdea29641e5bd74415b06a42c"}
```

日志（一行一条，含请求标识）：

```
{"time":"2026-11-24T13:33:09.950601127+08:00","level":"INFO","msg":"request",
 "module":"http","request_id":"105caf0666bb5caa5cce859e56735387",
 "method":"GET","route":"/health","status":200,"duration_ms":1}
```

缺必填配置：

```
$ env -i ... （不设 MYSQL_HOST）./server
invalid configuration: MYSQL_HOST
exit=1
```

## 四、能力与 Scenario 对应

| 能力 | Scenario |
| --- | --- |
| 规范可被 Harness 直接读到 | 新会话写合规代码、违反分层被拦、参数非法、无权限、不存在、依赖不可达（6） |
| 配置三处一致 | 新增键必须同步、密钥类键不许写值、缺必填启动失败（3） |
| 一键验收无容器可跑 | 无 Docker、有 Docker、检查失败、集成测试缺依赖（4） |

## 五、未完成与下一步

- 容器模式 `make check`（`MODE=docker`）与镜像构建：需本地 Docker。
- 独立新会话复测与组内交叉评审：需另一人或另一会话实操。
