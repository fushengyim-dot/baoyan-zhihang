# 第10课验收记录：可观测与性能

- CI：`.github/workflows/ci.yml`（`make check` + `make check-security`）。
- 先红后绿：`reports/gate-red-green.md`。
- 压测：`k6/chat_load.js`、`reports/bench.md`（20 VUs×20s，P95 38.94 ms，0 错误；改进项未取得可测收益）。
- 面板：`reports/dashboard.html`，指标数据 `reports/metrics.json`。
- 反馈：`reports/feedback.md`（无组员，未取得 3 人反馈，已如实登记）。
- 风险：`reports/risk-authz.md`、`reports/risk-concurrency.md`、`reports/risk-dependency.md`。
- 评审：`reports/review-01..03.md`。

## 局限
云主机无法运行 Docker，镜像构建与“按镜像编号反查提交”未实机验证；k6 二进制缺失，用等价客户端替代。
