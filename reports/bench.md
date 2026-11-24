# 性能基准（第10课）

## 环境与参数
- 云主机（无 Docker），API 单实例，MySQL 8 与 Qdrant 本机；Go 1.24 编译产物同一份二进制，用环境开关切换缓存：`SEARCH_CACHE_DISABLED=1 CLASS_CACHE_DISABLED=1` 为冷路径。
- 负载：200 VUs × 10s，`POST /api/v1/knowledge/search`（`mode=keyword`，查询词 `面试`，命中 1 条 A 班讲义），Node 并发客户端、keep-alive、同参数两轮。
- 课程要求的 k6 脚本在 `k6/chat_load.js`（参数走 `BASE_URL`）；本机无 k6，用等价 Node 客户端执行，口径同为 RPS/P50/P95/P99/错误数。

## 同参前后对比（200 VUs × 10s）

| 轮次 | 改动 | 请求数 | RPS | P50 | P95 | P99 | 错误 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 前 | 无检索缓存 | 12190 | 1219.0 | 151.50 ms | 315.18 ms | 416.23 ms | 0 |
| 后 | 30s 检索结果缓存（按 actor+query+mode+topK） | 24770 | 2477.0 | 68.38 ms | 189.28 ms | 262.86 ms | 0 |

- 吞吐 +103%，P95 -40%，错误率 0；改进提交号见本轮 PR-008 提交。
- 饱和点：400 VUs 时 RPS 2476（与 200 VUs 持平），P95 升到 378.63 ms → 饱和吞吐约 2470 req/s，瓶颈在单实例 CPU/MySQL 读放大。
- 归因：命中缓存的请求不再查 MySQL、不再做切片拼装，冷路径下这部分占单请求大头；缓存键含 actor，因此跨班隔离不受影响（A1 查“申诉”0 条、B1 命中 `doc-b-lecture-01`）。
- 代价：30 秒内新入库内容不会被立即检索到；入库后需等 TTL 或重启，已在 `security-fix-log.md` 登记。

## 复现
```
node /tmp/node_load.mjs 200 10 /tmp/bench-cold-200.json   # 冷路径
node /tmp/node_load.mjs 200 10 /tmp/bench-warm-200.json   # 热路径
k6 run -e BASE_URL=http://127.0.0.1:18770 k6/chat_load.js
```
