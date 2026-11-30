# flow 流程门禁（观察版）

## 为什么

技术门禁（gate/verify）拦住的是代码与测试；但改版流程本身可能被跳过：只交代码不留规约、tasks 勾着已完成却没写评审记录、归档后基线缺失。需要一道检查"步骤有没有走完"的门禁，先以观察版接入 CI，输出报告但不阻塞合并，跑稳后再决定是否转必需。

## 改什么

1. 新增 `scripts/check_flow.py`：扫描未归档 change，核对四件套、tasks 勾选状态、`reports/` 引用是否存在。
2. 两种模式：`--mode observe`（只报告、退出 0）与 `--mode strict`（缺项退出 1）。
3. CI 新增非必需 job `flow`，跑 observe 模式；分支保护的必过名单暂不加入。

## 不改什么

- 不改动既有 `gate`/`verify` 作业的判定与必过状态。
- 不自动勾选 tasks、不代写评审记录，只做检查。
- 观察期内不把 `flow` 写进分支保护 required contexts。
