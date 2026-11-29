# college-catalog-provenance

## ADDED Requirements

### Requirement: 院校目录三层结构

#### Scenario: 进入院校看到本年度开放学院
- **WHEN** 学生或访客选择一所院校
- **THEN** 展示本年度开放招生的学院列表
- **AND** 每个学院显示名称与可报名项目数

#### Scenario: 进入学院看到招生信息与来源
- **WHEN** 打开某学院
- **THEN** 展示报名起止时间、招生说明、材料要求
- **AND** 每段内容标注来源名称、原文链接、抓取日期
- **AND** 链接可在新窗口打开且带 `rel="noopener"`

#### Scenario: 报名截止后内容仍可访问
- **WHEN** 当前日期晚于该学院报名截止日期
- **THEN** 页面显示“已截止”标识
- **AND** 原文内容与归档链接仍可打开，不返回 404

### Requirement: 来源缺失不得发布

#### Scenario: 无来源记录不出现在学生端
- **WHEN** 某条招生信息缺少来源链接或抓取日期
- **THEN** 该条不出现在学生端列表
- **AND** 教师端显示“待补来源”状态
