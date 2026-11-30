# Project rules

## 开发入口
修改前阅读 README.md、openspec/specs/ 中的正式规约、当前 OpenSpec 变更及 docs/standards/README.md 索引及本次涉及的八类工程规范。先更新规约，再实现对应任务。

## 常驻规则（Harness 每次改代码都会读到）
- `.cursor/rules/00-project.mdc` 起为常驻规则，按 globs 覆盖项目、后端、安全、测试、运维、AI、数据七类（00–60）；
- 与之冲突时以 `docs/standards/` 的判据为准，并同步修正规则文件。

## 工程约束
- 依赖方向为 handler → service → repository 接口；adapter 实现接口，cmd 负责组装。
- 配置从环境变量读取。凭据、本地配置、原始资料和运行数据不得提交，外部服务只能使用显式配置的地址。
- 基础工程不接入额外外部服务；新增外部依赖或公网部署须在独立变更中说明配置、安全和验证方案。
- 实现与规范冲突时修正实现；必要的设计例外应说明适用范围、理由和验证依据。

## 检查与交付
- 实现后按 `docs/workflows/verification.md` 检查；本地版本按 `docs/workflows/release.md` 核验。
- 代码评审按 `docs/code-review/checklist.md` 逐项覆盖七类核查与七个评审维度；面向 `main` 的 PR 附 `docs/reviews/` 记录。八类工程规范仍由 `docs/standards/` 权威定义。
- 检查失败时修复原因，不降低断言或将失败记为通过。
- 提交按独立变更组织，说明改动内容和对应规约。版本验证结果保存在 `docs/releases/`。
- 公开文档只保留项目说明、工程约定、设计依据和可复现的验证结论。会话记录、操作授权及个人工作记录存放在不入库的 `internal/`。

## 七类核查口径

接口入口、业务逻辑、数据库操作、公共函数、错误处理、安全与隐私、性能——每类的核查问题与检查手段以 `docs/code-review/checklist.md` 为唯一权威，本文件不再另立一套口径。每份规则文件末尾附检查命令，`make check` 与 `make check-security` 为统一入口。
