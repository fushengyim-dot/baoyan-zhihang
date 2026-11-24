# 档案白名单边界复验

- 日期：2026-11-16；基于主干合并版 `c56a4c96b5f9eb6c45d150a8c4bf62b028a75e71`。
- 规约：`synthetic-location-report` 的 required fields、limits、enums 与 body bounds。
- 新增服务层用例拒绝外部院校、未登记专业/成绩/经历/偏好及9项偏好，并接受经历/偏好各8项的上限。
- 定向测试、全量 `go test ./...`、`go vet ./...` 与 `git diff --check` 通过。
- 使用合成字段，不代表教师逐课要求映射或真实定位有效性。
