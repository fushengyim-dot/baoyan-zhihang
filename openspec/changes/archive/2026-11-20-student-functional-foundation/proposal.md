# 学生端功能底座

## Why
当前页面仍把个人中心列为学生主栏目，并将志愿模拟留作占位。主干已有手填档案、定位报告、公开信息和教师审核的部分后端基础，但它们尚未组成清楚的学生与教师业务流程，也没有把数据库、MCP、Skills 和 Agent 的边界落实到功能规约。

## What Changes
- 将学生入口收敛为信息检索、背景定位、推免志愿模拟三项；档案填写和报告查看归入背景定位流程。
- 定义定位中的院校/项目/导师匹配与冲稳保估算边界，结果必须引用已审核证据并展示用户确认的估算说明。
- 规定仅定位流程可调用受控 MCP 工具、产品 Skills 和定位 Agent；信息检索继续使用审核发布的数据接口。
- 明确教师侧维护院校、项目、导师、通知和知识内容，并核验、审核、发布；咨询功能暂缓。
- 明确 MySQL 是结构化业务数据权威源；Qdrant 只保存经批准内容生成的派生向量；模型和自动采集维持关闭，直至各自启用条件满足。

## Non-Goals
- 不引入学生简历 PDF/DOCX 导入、咨询申请或自动外发消息。
- 不在缺少正式来源、允许访问依据、保留政策和模型合同的情况下启动真实采集或模型调用。
- 不把合成演示数据、关键词命中或未经校准的规则称为真实推荐或录取预测。
- 不改变现有技术栈，不开放任意 SQL 或通用写工具。

## Impact
- Affected capability: `student-functional-foundation`.
- Related active changes: `2026-11-04-published-info-search`, `2026-11-08-n3-location-profile`.
- Documentation: student navigation, data ownership, AI/MCP/Skill/Agent contracts and implementation sequence.
