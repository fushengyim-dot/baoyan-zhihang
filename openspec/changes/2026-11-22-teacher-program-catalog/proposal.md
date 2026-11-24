# 教师结构化院校与导师目录

## Why
学生背景定位和志愿模拟需要结构化院校、项目与导师资料。当前公开院校列表是合成样例，教师文档审核也不能保存可筛选、带来源的结构化记录。

## What Changes
- 增加教师维护的院校、项目、导师候选记录，保存来源类型、来源名称、来源链接和核验时间。
- 新记录默认为草稿，教师显式发布后才进入学生只读目录；修改已发布记录时回到待审核状态。
- 服务端以MySQL为准；未审核内容不暴露给学生。当前不实现自动抓取或将记录自动转换成冲稳保结论。

## Impact
- Affected specs: `teacher-program-catalog`
- Affected code: backend migration/repository/service/handler, teacher UI, student read-only UI
- Data compatibility: additive migration only; no existing records are rewritten or deleted.
- External collection and internal outcome imports remain separately gated.
