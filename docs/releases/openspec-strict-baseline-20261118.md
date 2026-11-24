# OpenSpec严格校验基线验收记录

- 状态：PR #31精确head `26a3a45a4bcf1dcb336ea02089a89432622abd74` 的Verify run `44303511220` 与release rollback job均成功；全仓OpenSpec strict验证步骤通过。
- 变更：缩短两条过长的Requirement概述；对应场景文本未修改。全仓strict验证已加入Verify，后续PR会持续检查。
- 范围：私有仓库 `fushengyim-dot/course-platform`，分支 `codex/openspec-strict-baseline-20261118`；基础提交 `a856d3be8123b4a28a224c9555dd987ea4238853`。
- 手工对照：教师文档接收概述689→480字符；公开院系检索概述644→479字符。用户/角色、文件大小页数、官方来源、保留原件与来源、页码/结构定位、本地简体中文OCR、匿名/学生检索、院校院系筛选、别名标题正文匹配、教师专属项目/方向过滤、结果说明及不保证全面等原有要求均保留；对应Scenario逐字未改。
- 自动验收：PR #31精确head `26a3a45a4bcf1dcb336ea02089a89432622abd74` 的Verify run `44303511220` 成功，包含全仓命令 `npx --yes @fission-ai/openspec@1.15.0 validate --all --strict --no-interactive` 和评审记录门禁；release rollback job同步成功。此前精确head `baaad448820b48aadb6c24206dcc2897171dc9ce` 的run `44296846936` 也通过全仓严格校验。
- 证据：最终回退job报告artifact `release-rollback-44303511220-1`，ID `14427606151`，529字节，SHA-256 `b533c5124b5b588eef0b93251073c3996979f2ff6c7fa10a8b782c4d01e3adf5`。
- 验收边界：本变更只修复OpenSpec规范格式并加严格验证门禁，不代表相关业务功能或第1–10课整体验收通过。
