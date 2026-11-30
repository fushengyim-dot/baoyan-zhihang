# process-gate Specification

## Purpose
流程门禁检查未归档变更的四件套、勾选状态与评审记录引用；观察期只报告不阻塞合并，转必需需单独决议。2026-12-02 归档。

## Requirements

### Requirement: 未归档变更必须四件套齐全

每个位于 `openspec/changes/<变更目录>/` 且未移入 `archive/` 的 change MUST 包含 `proposal.md`、`tasks.md`、`verify.md`，以及至少一个 `specs/<能力>/spec.md`。缺件 MUST 被检查脚本列出。

#### Scenario: 缺 proposal 被列出
- **WHEN** 某个未归档 change 目录下没有 `proposal.md`
- **THEN** 脚本输出该 change 名称与缺失文件清单
- **AND** observe 模式退出码为 0，strict 模式退出码为 1

### Requirement: tasks 勾选状态可被核对

脚本 MUST 解析 `tasks.md` 中 `- [ ]` 与 `- [x]` 条目，并在报告中列出未勾选项；MUST NOT 自行修改勾选状态。

#### Scenario: 未勾选项进入报告
- **WHEN** tasks.md 存在 `- [ ]` 条目
- **THEN** 报告逐条列出条目文本与所属 change

### Requirement: 变更引用的评审记录必须存在

change 的 `tasks.md`/`verify.md` 中引用的 `reports/<记录>.md` MUST 真实存在于仓库；MUST 记录手段、判据、结果三类信息之一可识别标记。

#### Scenario: 引用了不存在的记录
- **WHEN** verify.md 写了 `reports/<记录编号>.md` 但文件不存在
- **THEN** 脚本在报告中标注该引用悬空

### Requirement: 观察版不阻塞合并

`flow` 作业在观察期 MUST 以 observe 模式运行，退出码 0；MUST NOT 出现在分支保护的必过检查名单中。转必需需要单独决议，并在归档时写明模式切换依据。

#### Scenario: 观察 job 始终通过
- **WHEN** 某次 PR 的 change 存在流程缺项
- **THEN** `flow` 作业输出警告但状态为通过，不阻止合并
