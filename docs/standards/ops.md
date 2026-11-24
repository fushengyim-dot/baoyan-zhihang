# 部署运维规范

## O1 可复现构建与环境分级

| 编号 | 约束 | 判据 |
| --- | --- | --- |
| O1.1 | 多阶段 Dockerfile，构建参数固定，禁止 `latest` 基础镜像 | 镜像标签含构建号/提交 SHA |
| O1.2 | 同一镜像换配置即可在 local/test 运行，不改代码 | compose 覆盖文件仅改 `environment` |
| O1.3 | 镜像可反查提交：`APP_VERSION` 注入并出现在 `/health` | `curl /health` 返回版本与提交 |
| O1.4 | 非 root 运行、`read_only`、`cap_drop: ALL`、`no-new-privileges` | compose 静态检查 |

## O2 健康检查与优雅停机

- `/health` 免认证，检查 MySQL Ping 与 Qdrant 就绪，任一失败 503；`/live` 只查存活。
- 探测超时 2 秒，间隔 10 秒，连续 3 次失败标记 unhealthy。
- 收到 SIGTERM 后停止接新请求，等待在途请求 ≤10 秒再退出（`stop_grace_period: 10s`）。

## O3 结构化日志字段（一行一条 JSON）

必填：`time`、`level`、`request_id`、`method`、`route`、`status`、`duration_ms`、`module`；写操作另加 `actor`、`action`、`target`、`result`、`skill`、`tokens`。
判据：`docker compose logs api | jq -c` 每行可解析；403 记录能查到 actor 与目标。

## O4 发布与回滚

1. `make check` + `make check-security` 绿；
2. 记录 `docs/releases/<版本>.md`（命令、结果、镜像 digest、提交 SHA）；
3. 打标签 `v<版本>`；
4. 回滚 = 切回上一标签镜像 + 恢复上一版数据库备份（迁移只增，回滚不删列）。

## O5 数据变更顺序

先备份 → 只增迁移（新表/新列/新索引）→ 部署新版本 → 数据回填脚本 → 清理旧读路径。
禁止同一次发布里“删列 + 改代码”。

## O6 备份与恢复目标

- 目标：RPO ≤ 24h，RTO ≤ 2h（课程环境按日备份，本地演练记录恢复耗时）。
- 备份清单：MySQL 全量、Qdrant 快照、`.env`（离线保管，不入库）。
- 演练：每学期至少一次恢复演练，记录在 `docs/lesson-10/`。
