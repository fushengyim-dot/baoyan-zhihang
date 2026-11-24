# 云端等价验收（不依赖 Docker）

## 结论
在没有 Docker 的云主机上，用同一份代码、同一套环境变量直接拉起 MySQL、Qdrant 与 API，第 10 课的关键判据 **9/9 通过**。命令：`./scripts/verify_cloud.sh`。

```
PASS health mysql/qdrant up
PASS config parity (.env.example/compose/config.go)
PASS login student_a1
PASS login student_b1
PASS A1 sees class A (1 doc-a-lecture-01)
PASS B1 sees class B (1 doc-b-lecture-01)
PASS A1 cross-class empty
PASS chat SSE done
PASS audit skill+tokens
RESULT passed=9 failed=0
```

## 配置一致性
```
config.go=31 项，compose=31 项，.env.example=36 项
PASSED: 三处配置一致，且 .env.example 无密钥值
```
- `config.go`、`compose.yaml` 的 api 服务、`.env.example` 三处键集合一致（31/31/36），`.env.example` 不含密钥值。
- 运行态用 `ACCOUNT_AUTH_ENABLED=true`，与 `SYNTHETIC_AUTH_ENABLED` 互斥；启动缺 `MYSQL_HOST` 会 exit=1。
- 认证、班级、助手配置全部来自数据库，不写死进程变量。

## 审计实测
```
actor=acct-student-a1 action=chat.message result=success skill=解题引导 tokens=262+653
```

## 与 Docker 路径的差异
- Compose 只验证了结构与健康检查声明（YAML 可解析、5 服务齐全）；实际容器启动在无 Docker 主机上无法执行。
- 云端脚本覆盖了 Compose 会做的“起依赖、等就绪、跑关键接口”，因此功能判据等价；镜像构建仍只能在有 Docker 的机器/CI 上验证。
