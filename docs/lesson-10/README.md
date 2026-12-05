# 第10课验收记录：测试、交付与运行验证

## 已交付
- CI：`.github/workflows/ci.yml`（检出 → `make check` → `make check-security` → 构建镜像），与本地同一条命令。
- 先红后绿：`reports/gate-red-green.md`（删 `MCP_TOKEN_KEY` exit=1，恢复 exit=0；SEC-02/07 前后对比；修复提交 `e426b8a`、`86c4cf4`）。
- 容器：多阶段 `backend/Dockerfile`；`compose.yaml` 五服务（web/api/mysql/qdrant/mcp-tools），mysql/qdrant/mcp-tools 均有健康检查，api 等依赖就绪。
- 观测：`reports/dashboard.html`（技能调用量 / 错误率 / P95 与队列深度），数据 `reports/metrics.json`。
- 告警：`reports/alert-rule.md` + `reports/alerts.log`，已真触发 40 次 403 并留记录。
- 压测：`scripts/bench_search.mjs`（脚本入库、参数走环境变量）；最终口径以 `reports/bench.md` 为准——200 VUs × 10s 同参两轮（公网 HTTPS、教师账号、只切缓存开关）：冷 49.72 RPS / P95 6360.12 ms → 热 129.75 RPS / P95 2772.22 ms（吞吐 +161%，P95 −56%，0 错误）。11 月 30 日的本机数字因 `knowledge/search` 权限收紧已无法复跑，整组作废。
- 反馈：`reports/feedback.md`（无组员，未取得 3 名真实使用者）。
- 风险与评审：`risk-authz.md`、`risk-concurrency.md`、`risk-dependency.md`、`review-01..03.md`。
- 规则：`.cursor/rules/00–60` 七类，`AGENTS.md` 写明七类核查口径。

## 四技能行为检查落点（如实）

| 技能 | 现有落点 | 状态 |
| --- | --- | --- |
| 解题引导不给最终答案 | `backend/internal/service/chat_test.go` 仅桩数据，未断言“不给答案” | 缺行为断言 |
| 教师改分优先 | 无 | 缺 |
| 错题讲解不贴标准答案 | 无 | 缺 |
| 知识库跨班为空 | `reports/risk-authz.md` 手工复测（A1 查 B 班 0 条） | 有手工证据，无自动化 |

## 未完成
- 云主机无法运行 Docker，`docker compose up -d` 一键启动与镜像编号反查提交未实机验证。
- H5 手机端四步验收（登录取令牌 → 提交作业 202 → 轮询状态 → 跨班 404）未在真机走通。
- k6 未安装，用等价客户端；SEC-08 恶意讲义未灌库；3 名使用者反馈缺失。
