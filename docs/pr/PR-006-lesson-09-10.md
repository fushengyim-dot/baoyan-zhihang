# PR-006：第9–10课 安全修复、可观测与性能

## 改动
- 安全：班级作用域（SEC-02）、七字段审计（SEC-07）、同源 CSRF 校验、三类注入反例用例。
- 缺陷：MySQL DSN 补 `ParseTime=true`（对话 `created_at` 扫描失败的根因）；内置 `knowledge_search` 引用放行。
- 可观测：`reports/gate-red-green.md`、`reports/bench.md`、`reports/dashboard.html`、`reports/metrics.json`、`reports/feedback.md`、`reports/risk-concurrency.md`、`reports/risk-dependency.md`、`reports/review-02/03.md`。
- 工程：`.github/workflows/ci.yml` 并列 `make check` 与 `make check-security`；修复 `compose.yaml` 结构并为 mysql/qdrant/mcp-tools 补健康检查；新增 `.cursor/rules/60-data.mdc`。

## 验证
- `make check`：PASSED。
- `make check-security`：secret PASS、6 条变异拒绝、npm audit 0。
- 实测：20 VUs×20s 检索 P95 38.94 ms、0 错误；对话 done（tokens 278+1394）且审计含 skill/tokens。

## 未完成/局限
- 云主机无 Docker：镜像构建与编号反查未实机验证；k6 未安装，用等价客户端。
- SEC-08 恶意讲义未灌库；无组员，未取得 3 名真实使用者反馈。
