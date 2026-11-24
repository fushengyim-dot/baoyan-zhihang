# 性能基准（第10课）

## 环境与参数
- 云主机（无 Docker），API 单实例，MySQL 8 本机，Qdrant 本机；Go 1.24 编译产物 `/tmp/app-server4`。
- 负载：20 VUs × 20s，`POST /api/v1/knowledge/search`（`mode=keyword`），同参两次。
- 工具：`k6/chat_load.js` 为课程要求的 k6 脚本；本机无 k6 二进制，实际执行用等价并发客户端 `loadtest.py`（同 VUs/时长/接口），指标口径一致（P50/P95/P99、RPS、错误数）。

## 同参前后对比

| 轮次 | 改动 | 请求数 | RPS | P50 | P95 | P99 | 错误 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 前 | 基线 | 17095 | 854.8 | 22.18 ms | 38.94 ms | 48.46 ms | 0 |
| 后 | 新增 30s 班级缓存 | 17037 | 851.9 | 22.26 ms | 38.94 ms | 47.86 ms | 0 |

## 结论（如实）
- 改进项：`AccountStore.ClassOf` 增加 30 秒进程内缓存，避免每次检索重复查班级。
- 结果：P95 持平（38.94 ms）、RPS 在 ±0.4% 噪声内，**未取得可测收益**；说明该路径瓶颈不在这次班级查询，缓存的收益被其它开销掩盖。
- 保留该改动（正确性有测试、成本低），但不把它算作“性能提升”；下一步应先用 pprof 定位热点再优化。
- 对话 SSE 实测 P95≈15.8 s（prompt 278 + answer 1394 tokens），主要耗时在模型生成，非服务端。

## 复现
```
python3 /tmp/loadtest.py 20 20 /tmp/bench-after.json
k6 run -e BASE_URL=http://127.0.0.1:18770 k6/chat_load.js   # 有 k6 时
```
