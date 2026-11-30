# institution-catalog-drilldown Specification

## Purpose
院校库按「院校 → 本年度开放学院 → 学院招生信息」三级下钻，且"无来源不入学生端"由服务端一处判定。改版第 2 批（B 批）成果，2026-11-30 归档。

## Requirements
### Requirement: 院校库必须三级下钻

系统 MUST 提供「院校 → 本年度开放学院 → 学院招生信息」三级只读接口，且三级之间的归属关系 MUST 由服务端确定，不得由前端拼接。院校列表 MUST 通过 `college_count` 字段返回每所院校的本年度开放学院数量；该计数 MUST 与三级目录一致，目录为空时回退名称数组长度。学院列表 MUST 返回该学院今年的招生信息条数。

#### Scenario: 从院校进入学院
- **WHEN** 学生请求 `GET /api/v1/public-institutions/{institution}/colleges`
- **THEN** 返回 200，数组中每项含 `id`、`name`、`year`、`entries`
- **AND** 不属于该院校的学院不得出现

#### Scenario: 从学院进入招生信息
- **WHEN** 学生请求 `GET /api/v1/public-institutions/{institution}/colleges/{college}/entries`
- **THEN** 返回 200，数组中每项含 `title`、`source_url`、`verified_at`，`source_date` 可为空
- **AND** 学院不属于该院校时返回 404，不返回空数组冒充成功

#### Scenario: 列表返回学院计数
- **WHEN** 学生请求院校列表
- **THEN** 每所院校响应含 `college_count`
- **AND** 有三级目录时计数等于目录学院数，无目录时等于名称数组长度

### Requirement: 无来源的招生信息不得进入学生端

每条招生信息 MUST 同时具备 `source_url` 与 `verified_at`；`source_date`（页面发布日期）在原始数据缺失时 MAY 为空。缺 `source_url`、缺 `verified_at` 或来源不是 https 的记录 MUST 在服务端被过滤，学生端列表与详情都不得出现。前端 MUST NOT 承担这项过滤。

#### Scenario: 缺核验日期的条目被服务端丢弃
- **WHEN** 仓储中存在一条 `verified_at` 为空的招生信息
- **THEN** 学生端三级列表中都不出现该条目
- **AND** 教师端仍能读到它，便于补录

#### Scenario: 来源不是 https 的条目被拒绝
- **WHEN** 条目 `source_url` 不是 `https://` 开头
- **THEN** 该条目不进学生端，并记录一条可查的拒绝原因

### Requirement: 报名截止后条目仍可访问

条目 MUST 带 `status`（`open`/`closed`）。`status=closed` 的条目 MUST 仍可被读取，页面 MUST 标注"本年度报名已截止"，MUST NOT 返回 404 或从列表移除。

#### Scenario: 截止条目仍可打开
- **WHEN** 学生打开一条 `status=closed` 的招生信息
- **THEN** 返回 200，正文与来源链接照常展示
- **AND** 页面显示"本年度报名已截止"，不显示"已下线"
