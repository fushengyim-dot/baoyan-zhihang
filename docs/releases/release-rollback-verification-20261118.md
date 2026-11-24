# 发布回退流程验收记录

- 状态：最终 PR head `2b65ccd2b22d42c86688874cfaae44d57b2cd286` 的 Verify run `44291579459` 中，主验证与 release rollback 两个 job 均成功；目标 OpenSpec strict、评审记录检查、真实三轮 Compose启动和报告归档通过。
- PR：#30；本记录描述的代码提交在私有仓库内等待合并。
- 最终检查：GitHub Actions Verify run `44291579459`，head 为 `2b65ccd2b22d42c86688874cfaae44d57b2cd286`；release rollback job实际针对PR合并预览提交 `9548f44692187ce1772f4afc0469931f5f49b49d`运行。两项job状态均success。
- OpenSpec：`2026-11-18-release-rollback-verification` strict校验通过。全仓库strict校验仍被既有published-information两条超过500字符的条款挡住，见内部清单P20。
- 隔离范围：GitHub托管的一次性Ubuntu runner；只使用独立项目名和随机数据库密码的Compose服务。没有启动或修改本机Docker、数据卷、缓存或磁盘。
- 证据归档：artifact `release-rollback-44291579459-1`，ID `14421247515`，大小532字节，SHA-256 `22d79d3d1371ca9654780d69453564092d726d8954209acbff155be49deb1472`。仅包含 `.verification` 下的 `report.json`；没有上传密码或Compose日志。

## 启动顺序与结果

|顺序|引用|实际提交|健康状态|耗时|
|---|---|---|---|---:|
|1|`v0.0.2-foundation`|`bce7245e5a3c1aea1b98849954c9211ff76368be`|MySQL、Qdrant均up|104.13秒|
|2|PR合并预览|`9548f44692187ce1772f4afc0469931f5f49b49d`|MySQL、Qdrant均up|154.97秒|
|3|`v0.0.2-foundation`|`bce7245e5a3c1aea1b98849954c9211ff76368be`|MySQL、Qdrant均up|12.17秒|

每轮都经过`/health`版本核对及首页检查，并在轮次结束后停止该轮的隔离Compose项目。第三轮复用runner已构建的相同旧版镜像，因此其耗时不代表干净下载或构建时间。

## 失败与修正

- 首轮CI的全仓库OpenSpec strict命令被两条既有长条款挡住；日志确认本次变更自身通过strict校验。PR门禁改为只严格校验本次变更，历史全仓库问题单独列入内部任务P20；没有放宽本次变更规约。
- 第一次上传报告时，Artifact默认忽略隐藏目录`.verification`；改为仅上传`report.json`并显式允许该隐藏路径，最终artifact已生成且摘要可核验。
- 一次中间工作流更新误带入Node工具提示文本，导致对应push检查未生成作业；发现后移除文本并重新运行PR检查。该中间失败没有作为验收通过证据。

## 验收边界

- 运行事实由run `44291579459`两个job及release rollback日志、artifact元数据支持；报告使用的提交和耗时取自脚本逐轮JSON输出。
- 本项证明隔离环境中的版本启动、健康依赖、首页及隔离项目清理；不代表课程第1–10课整体验收、生产负载能力或数据库迁移回滚安全。
