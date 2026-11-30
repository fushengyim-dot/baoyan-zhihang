# institution-catalog-drilldown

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
