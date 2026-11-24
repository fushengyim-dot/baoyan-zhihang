# 定位演示接口安全边界复验

- 日期：2026-11-16
- 范围：本地合成登录接口 `/api/v1/synthetic-sessions` 的请求边界。
- 依据：`openspec/specs/runtime-foundation/spec.md` S6（探针/接口参数边界）及 `docs/standards/security.md` 参数白名单要求。

新增 handler 测试覆盖错误 HTTP 方法、查询参数、超过 4096 字节请求体和未知字段。四种拒绝场景均断言未创建会话。既有合成角色权限用例一并复测。

- 定向 handler 测试：通过。
- `go test ./...`：通过。
- `go vet ./...`：通过。
- 架构检查：通过。
- 历史秘密边界检查：通过。
- Docker、真实数据库及真实浏览器未参与。

这是第9课安全底座的一项本地证据；不代表恶意文件、容器镜像或完整课程安全验收通过。

Additional coverage: a teacher is denied report retrieval (403), the owning student succeeds (200), and another student receives 404. The fake repository now enforces ownership and returns the contract's not-found error, so the handler test cannot accidentally pass because the fake ignores the subject.

账号路由日志新增脱敏断言：携带包含合成秘密标记的查询请求，接口拒绝查询参数，日志中既不出现标记也不出现查询键。定向测试、全量Go测试和go vet均通过。
