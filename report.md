# 保研智航 · 课程作业总报告（第1–10课）

## 结论
第1–10课按课程站要求逐课实现并留下可复跑证据：接口与鉴权、检索与班级隔离、教师助手/MCP、规范与规则、安全预检与修复、测试门禁、容器与可观测、压测与告警。当前主线提交 `caee675`（后续修复提交见 git log），标签 `v0.0.4-acceptance` 起。

## 各课证据索引

| 课 | 交付 | 证据 |
| --- | --- | --- |
| 1–5 | 骨架、登录、检索、教师助手 | `docs/`、`backend/`、提交 `a51ae86`…`c61b2e4` |
| 6 | MCP 工具服务与真实 E2E | `docs/reviews/review-20261124-lesson6-mcp.md` |
| 7 | 五类规范、六类规则、治理变更 | `docs/lesson-07/README.md`、`openspec/` |
| 8 | 预置身份、七项安全预检 | `reports/security-precheck.md`、`risk-authz.md`、`review-01.md` |
| 9 | SEC-02/07 修复、CSRF、注入反例 | `reports/security-fix-log.md`、`sec08-experiment.md`、`gate-red-green.md` |
| 10 | CI、容器、面板、告警、压测 | `reports/bench.md`、`dashboard.html`、`alert-rule.md`、`feedback.md`、`review-02/03.md` |

## 关键实测
- `make check` → `RESULT=PASSED`；`make check-security` → secret PASS、6 条变异拒绝、npm audit 0。
- 跨班：A1 命中 A 班讲义、B1 命中 B 班讲义，互查 0 条。
- 审计：`actor=acct-student-a1 action=chat.message result=success skill=解题引导 tokens=278+1394`。
- 压测：200 VUs 下缓存前 1219 req/s、P95 315 ms；缓存后 2477 req/s、P95 189 ms，0 错误；饱和约 2470 req/s。
- 告警：40 次 403 触发，记录在 `reports/alerts.log`。

## 未完成与阻塞（如实）
1. **远端推送/镜像反查**：GitHub 连接器只能单文件读写，本机无 PAT，`git push` 失败；因此远程仓库只有初始化 README，CI 未真实跑过，镜像编号反查未完成。需要用户提供 fine-grained PAT（Contents: Read and write）或在本地 push。
2. **Docker 实机**：云主机无 Docker 权限（CapEff=0、iptables 受限），`docker compose up -d` 与三服务健康检查未实机验证；`compose.yaml` 已修复结构并通过 YAML 解析。
3. **H5 四步**：未在手机浏览器走通（提交作业 202/轮询/跨班 404），只完成接口级验证。
4. **3 名独立使用者**：无组员，只有 3 个账号的自测记录，不冒充真人反馈。
5. **SEC-08 恶意讲义**：语料备好但未灌库，仅完成 3 条诱导提问（3/3 拒答）。

## 复跑入口
```
make check
make check-security
python3 scripts/check_env_parity.py
node /tmp/node_load.mjs 200 10 /tmp/bench-warm-200.json
./scripts/alert_once.sh 40
```
