# 交接包内容与边界

本包是当前工作区的开发交接副本，不是发布制品，也不是已验收完成的版本。

包含：

- Go 后端、React/TypeScript 前端、Docker Compose、CI、Makefile 和验收脚本。
- `docs/` 工程规范、发布记录、评审候选记录和验证说明。
- `openspec/` 正式规约、活动变更和归档变更。
- `internal/TASKS.md`、`internal/REPORT-DRAFT.md` 和 `.verification/` 当前记录。
- `.env.example` 空白配置模板。

明确排除：

- `.git` 和工作树指针；交接包不承诺提交历史可用。
- `.env`、API key、cookie、token、证书、私钥和其他凭据。
- `node_modules`、Python 缓存、构建产物、运行数据、上传原件、数据库数据和临时目录。

复制时没有修改原工作区的文件，也没有提交、推送或合并任何改动。

