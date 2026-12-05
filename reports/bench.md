# 性能基准（第10课）

## 环境与参数
- 目标：公网演示实例 `https://118.178.176.32.sslip.io`（阿里云 2 vCPU / 4 GiB，nginx → api，MySQL 8 与 Qdrant 同机）。
- 负载：200 VUs × 10s，`POST /api/v1/knowledge/search`（`mode=keyword`，查询词 `面试`）；教师账号登录一次、复用 Cookie，登录成本不计入。
- 脚本：`scripts/bench_search.mjs`（已入库，参数全走环境变量）；冷路径由服务端 `SEARCH_CACHE_DISABLED=1 CLASS_CACHE_DISABLED=1` 控制，两轮之间各重启一次服务（就绪 26 ms）。

## 同参前后对比（200 VUs × 10s，公网入口）

| 轮次 | 改动 | 请求数 | RPS | P50 | P95 | P99 | 错误 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 前（冷） | 无检索缓存 | 620 | 49.72 | 3443.83 ms | 6360.12 ms | 8087.04 ms | 0 |
| 后（热） | 30s 检索结果缓存（按 actor+query+mode+topK） | 1435 | 129.75 | 1341.33 ms | 2772.22 ms | 3452.53 ms | 0 |

- 吞吐 **+161%**，P95 **−56%**，错误率 0；两轮除缓存开关外参数完全一致。
- **口径变更（重要）**：上表取代 11 月 30 日的本机数字（RPS 1219 → 2477、P95 315 → 189 ms）。那组是本机直连、无 TLS，且当时学生账号可直调该接口；A 批权限收紧后 `knowledge/search` 改为教师接口，学生调用返回 403，旧命令已不能复跑，故整组作废，按同一脚本在现有权限与公网入口下重测。答辩与报告只引用本表。
- 归因：命中缓存的请求不再查 MySQL、不再做切片拼装，这部分在冷路径下占单请求大头；缓存键含 actor，跨班隔离不受影响（A1 查「申诉」0 条、B1 命中 `doc-b-lecture-01`）。
- 代价：30 秒内新入库内容不会被立即检索到；入库后需等 TTL 或重启，已在 `security-fix-log.md` 登记。

## 复现
压测客户端已入库：`scripts/bench_search.mjs`（零依赖 Node，参数全走环境变量）。账号口令从本机 `.env` 注入，仓库里没有明文。

```
# 热路径（服务端开着 30s 检索缓存）
BASE_URL=http://127.0.0.1:18770 BENCH_USERNAME=$BENCH_USERNAME BENCH_PASSWORD=$BENCH_PASSWORD \
BENCH_VUS=200 BENCH_DURATION=10 node scripts/bench_search.mjs --out /tmp/bench-warm-200.json

# 冷路径：先用 SEARCH_CACHE_DISABLED=1 CLASS_CACHE_DISABLED=1 重启服务，再跑同一条命令
BASE_URL=http://127.0.0.1:18770 BENCH_USERNAME=$BENCH_USERNAME BENCH_PASSWORD=$BENCH_PASSWORD \
BENCH_VUS=200 BENCH_DURATION=10 node scripts/bench_search.mjs --out /tmp/bench-cold-200.json

# 饱和点：改 BENCH_VUS=400，其余不变
# k6 版本（同一检索接口，参数同为环境变量）
BASE_URL=http://127.0.0.1:18770 K6_USERNAME=$BENCH_USERNAME K6_PASSWORD=$BENCH_PASSWORD k6 run k6/chat_load.js
```

两轮数字的采集时间、机器规格与提交号见本节表格；`--out` 写出的 JSON 就是上表的三列原始值。
