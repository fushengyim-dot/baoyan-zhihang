# 第8课真实异步提取链 CI 评审

- 记录编号：2026-11-17-course8-real-worker-ci
- 对应 PR / 变更：P6 第8课真实异步提取链 CI 验收；PR #17
- 被审提交（40位 SHA）：`4811b5a5eae88fdea160f24b54c5b8a82e601f47`
- 审核人及角色：维护者自审；自动化发现（YAML结构、架构、秘密边界、OpenSpec 检查）
- 检查方式与命令：PyYAML 解析 `.github/workflows/verify.yml` 并检查 MySQL/RabbitMQ service、Tesseract 输入与定向测试；`git diff --check`；`python scripts/check_architecture.py`；`python scripts/check_secrets.py --history`；`openspec validate --all --strict --no-interactive`
- 检查范围（文件/函数/场景）：`.github/workflows/verify.yml` 的临时 MySQL/RabbitMQ 服务、真实 OCR 安装与虚构中文 PNG 生成、`TestRealAsyncHTTPMySQL`、`TestRealExtractionMySQLRabbitOCR`
- 检查日期：2026-11-17

## 第一层：七类代码核查

|类别|意图与实际保证机制|失效条件/证据|结论与改法|
|---|---|---|---|
|接口入口|本次不改产品 HTTP 入口；CI 定向运行现有异步上传/状态真实 MySQL 用例|`TestRealAsyncHTTPMySQL` 显式受隔离标志、固定本机 DSN 与私有临时目录保护|不适用生产接口修改；真实测试待 CI|
|业务逻辑|CI 让现有真实消费者流程连接 MySQL、RabbitMQ 与真实 Tesseract；原件校验行为保持只读|`TestRealExtractionMySQLRabbitOCR` 覆盖并发幂等提交、真实识别、重复消息、旧租约与撤权；修复后 `CheckTeacherOriginal` 分别查已完成资料及待处理任务引用|首轮运行发现引用查询阻断；修复后由精确 head 重新运行|
|数据库操作|复用 job 内 MySQL 8.4.7 专用空库；只创建合成账号、任务和文档|首次真实联测在 `CheckTeacherOriginal` 查任务原件引用时失败；现分开查资料和任务引用|修复代码 head `3b24faa9351c52462839870a03ddb721464613ab` 的 Verify run `44015336403` 中两项真实测试均通过；文档提交后的必需检查待完成|
|公共函数|改动 `CheckTeacherOriginal` 内部查找顺序，保持原有参数、返回值与只读语义|新增测试覆盖异步任务引用回退和已完成资料引用首查|无接口合同变化|
|错误处理|服务健康探测；真实测试有 90 秒超时；OCR 烟测不匹配会使 CI 失败|首轮日志只显示安全包装后的 `original reference unavailable`，未暴露底层 SQL 错误类型；两个测试均在原件引用查询处停止|修复后复跑真实服务测试；不得推断未记录的数据库具体错误|
|安全与隐私|使用每次运行的临时服务、运行级测试账户与合成资料；AMQP 测试队列动态命名|临时 RabbitMQ 用户凭据只对当前 job 服务有效；服务未映射管理端口|不读取本机、预览库、真实文件或仓库 secrets；秘密检查通过|
|性能|仅增加隔离联测时间；没有生产查询或任务处理代码变化|APT 安装 OCR 组件、拉取 broker 镜像将增加 Verify 运行时间|没有吞吐或延迟结论；观察 CI 是否接近 25 分钟超时|

## 第二层：七个评审维度

|维度|覆盖情况|依据（规约/标准/文件/测试/命令）|发现与后续|
|---|---|---|---|
|需求覆盖|部分覆盖|`2026-11-16-extraction-worker` 规约；两个 opt-in 真实测试|修复代码 head `3b24faa9351c52462839870a03ddb721464613ab` 的 Verify run `44015336403` 中两项均 PASS、无 skip；仍需 RabbitMQ 重启、独立进程崩溃/恢复与第8课度量|
|一致性|有证据|`.github/workflows/verify.yml` 使用固定的 `mysql:8.4.7` 与 Docker 官方 RabbitMQ tag `rabbitmq:4.4.0`；测试按正式规约启用|RabbitMQ tag 参考 [Docker Official Image tags](https://hub.docker.com/_/rabbitmq/tags)；服务生命周期由 GitHub Actions 管理|
|失败路径|部分覆盖|RabbitMQ/MySQL 健康检查、Tesseract smoke 检查、Go 测试超时与非零退出|首轮 CI 失败已定位到原件引用读取；修复后两种引用路径通过，底层 SQL 错误未记录|
|查询性能风险|未覆盖|本次没有生产查询修改|需单独测量异步处理吞吐和等待时间|
|重复代码|有证据|复用正式规约已有测试，没有另造生产实现|无新增重复业务逻辑|
|安全漏洞|部分覆盖|固定隔离 DB 名、回环 DSN、每次 run 的 RabbitMQ 账号、合成 PNG；`check_secrets.py --history`|CI 服务端口范围与实际日志待复核；无真实凭据|
|高风险场景|部分覆盖|真实消息投递、重复、租约过期、撤权、事务存储与 OCR|broker 重启、未知提交/断连、独立进程恢复与浏览器仍待验收|

## 发现与处理

静态检查未发现工作流结构、架构分层或秘密边界问题。RabbitMQ 使用固定 `4.4.0` tag；MySQL 使用 `8.4.7`。首次真实 CI 已启动隔离服务，Tesseract 识别合成中文图片成功，但两项集成测试在 `CheckTeacherOriginal` 查询时失败；日志未显示底层 SQL 错误类型。修复为已入库资料与待处理任务分开查询，并分别补了单元测试。修复代码提交 `4811b5a5eae88fdea160f24b54c5b8a82e601f47` 的 Verify run `44015336403` 在 head `3b24faa9351c52462839870a03ddb721464613ab` 上通过；Tesseract 烟测、两项真实测试与干净目录复现均通过，目标测试显式 PASS 且无 skip。结果文档提交后的必需检查仍须成功。合成 PNG 在临时工作目录生成，不进入仓库。

## 总结

- 总评：修复代码有真实测试通过证据；PR 最终文档 head 自动检查待结束
- 阻断项：当前文档更新触发的 PR Verify 必需检查仍须成功。首轮 run `44014201840` 未通过；修复代码证据为 run `44015336403`。
- 非阻断后续项（负责人和关闭条件）：项目维护者在 PR 创建后补编号和实际运行证据；在规定的服务/浏览器/课程验收全部完成前，P1.3 与总验收保持未完成。
- 未验证/不适用及理由：本机没有 Go/MySQL/RabbitMQ/Tesseract 真实联测环境，证据来自隔离远端临时 CI。独立 worker OS 进程重启、RabbitMQ broker 重启、提交断连/未知提交、真实浏览器以及性能测试不属于此工作流用例。
- 是否完成独立同伴复核：否；维护者自审并由自动化检查辅助。

