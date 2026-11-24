# PR-001 配置三处一致 + 无 Docker 一键验收

## 背景

第6课新增 `MCP_AUTH_TOKEN` / `MCP_TOKEN_KEY`，第4课新增若干 `EMBEDDING_*`。`config.go` 读 31 个键，`compose.yaml` 只注入 26 个，`.env.example` 也缺键——同一份代码在容器里和在本机跑会出现“某些开关静默为空”的不一致，属于第7课“环境统一”与第10课“一键验收”的前置问题。

## 改动

1. 新增 `scripts/check_env_parity.py`：比对 `config.go` 读取键、`compose.yaml` 的 `api` 服务注入键、`.env.example` 键名；并检查密钥类键不允许写值。
2. `compose.yaml` 补齐 `EMBEDDING_LOCAL_BASE_URL`、`TEACHER_SOURCE_DIR`、`TEACHER_OCR_EXECUTABLE`、`TEACHER_OCR_SCALE_DIVISOR`、`TEACHER_ASYNC_ENABLED`（默认空/关闭，行为不变）。
3. `.env.example` 补齐上述键与 `QDRANT__TELEMETRY_DISABLED`，键名去重。
4. 新增 `scripts/check_all.sh`，`make check` 改为调用它：有 Docker 走 `compose.test.yaml` 容器判据，没有则退回同参数离线流水线，并打印 `MODE=docker|offline`。
5. `make check-env` 单独跑配置一致性。

## 验证

```
$ python3 scripts/check_env_parity.py
config.go=31 项，compose=31 项，.env.example=36 项
PASSED: 三处配置一致，且 .env.example 无密钥值

$ bash scripts/check_all.sh
MODE=offline
== 配置三处一致 … PASSED
== 密钥零命中 … PASSED
== 后端测试 … ok
== 工具服务测试 … ok
== 前端测试 … 54 pass / 0 fail
== 前端构建 … built
RESULT=PASSED
```

## 风险

- 离线模式不覆盖容器网络与镜像构建；这部分仍需在本地 Docker 跑一次 `make check`（MODE=docker）留证据。
