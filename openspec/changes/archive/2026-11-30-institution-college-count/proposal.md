# Why

院校列表此前"N 个院系"取自遗留的 `colleges` 名称数组长度，与三级下钻目录（`CollegeDirectory`）可能不一致。基线已要求"列表返回本年度开放学院数量"，需要把计数口径落到明确字段 `college_count`。

# What Changes

- 后端 `PublicInstitution` 增加 `college_count` 字段；列表返回时按三级目录计数，无目录的演示院校回退名称数组长度。
- 前端院校列表优先展示 `college_count`，缺字段时回退 `colleges.length`。
- 补服务层用例：有目录取目录长度，仅名称数组取数组长度。
