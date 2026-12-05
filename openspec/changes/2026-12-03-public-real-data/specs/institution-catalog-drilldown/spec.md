# institution-catalog-drilldown

## ADDED Requirements

### Requirement: 公开目录只含可核验真实条目

学生端公开目录（院校库、直接检索、日历）MUST 只来自同一批通过 `source_url`(https) 与 `verified_at` 核验的条目。虚构演示院校、缺核验日期或非 https 来源的记录 MUST NOT 出现在学生端任何公开视图；教师端补录视图不受此限制。

#### Scenario: 虚构演示院校不进公开目录
- **WHEN** 学生请求 `GET /api/v1/public-institutions`
- **THEN** 响应中不得出现演示用虚构院校名称
- **AND** 只保留来源可核验的真实院校

#### Scenario: 检索与日历和院校库同源
- **WHEN** 学生请求直接检索或日历视图
- **THEN** 返回条目 MUST 与院校库三级目录中通过核验的条目一致
- **AND** 不得为检索或日历单独编造通知正文或发布日期

## MODIFIED Requirements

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
