# 课程项目平台基础工程

软件开发课程的可运行工程。目前提供系统状态页、合成信息检索样例，以及仅本地/测试启用的合成背景定位演示。

## 用户与场景
页面包括 `/` 系统状态、`/status/details` 状态详情，以及学生端三项主栏目：`/information` 信息检索、`/positioning` 背景定位和 `/simulation` 推免志愿模拟；`/information` 的“项目与导师”子页只展示教师审核发布的有来源资料。教师工作区包含 `/teacher-documents` 资料审核、`/teacher-catalog` 结构化院校/项目/导师目录和 `/teacher-students` 学生情况，显示最近提交档案、定位报告与现有依据、志愿方案及业务操作记录。目录记录需教师显式审核发布；公开案例和机构宣传会标为案例线索，内部数据不进入学生目录。登录学生直接检索会记录服务端时间和本页结果条数，不保存检索词或筛选内容；匿名检索不归属到学生。当前定位依据仍是本地合成演示内容，不能据此当作真实覆盖率或冲、稳、保结论。未知路径返回 404。志愿模拟支持按账号保存、调整有序方案，估算数据接入和校准仍在建设中。学生页面会说明授权教师可查看的档案、定位结果、志愿方案及操作元数据。演示内容不是实际升学建议。技术栈采用 React / TypeScript / Go / MySQL / Qdrant / Docker Compose。

## 从零启动
需要 Git、Docker Desktop（Linux 容器，Compose v2）。首次构建需要网络下载公开依赖，无外部业务请求。

1. `git clone https://github.com/fushengyim-dot/course-platform.git group-project`，进入 `group-project`。
2. 复制 `.env.example` 为 `.env`，填写两个不同的随机数据库密码；其他值按样例设置。不要使用真实业务账号。端口冲突时修改 `WEB_PORT`，并为并行副本设置不同 `COMPOSE_PROJECT_NAME`。
3. `docker compose up --build -d --wait`。
4. 打开 `http://127.0.0.1:18770/`；访问 `/health` 应为 HTTP 200、code 为 OK，包含版本、UTC 时间和 mysql/qdrant 状态。`/live` 只检查进程存活。

开发提交前安装本地检查钩子：`git config core.hooksPath .githooks`（需要 Python 3）；手动全历史检查：`python scripts/check_secrets.py --history`。这会检查暂存边界、已配置的本地秘密和私钥标记，不替代完整安全审计。

停止：`docker compose down`（保留数据卷）。不使用 `down -v` 清除资料。仅入口绑定本机，数据库与后端不映射宿主机端口。

## 测试
`docker compose config --quiet` 检查 Compose 配置。本地故障演练：`python scripts/verify_runtime.py`，需要 Python 3；该命令只操作当前 Compose 项目，会短暂停止并恢复两个依赖、重建后端，请勿在演示中途执行。独立目录启动检查（需要 Python 3.12 或更新版本）：`python scripts/verify_release.py --ref HEAD --port 18772`。它从指定提交导出源码、生成临时测试配置并启动独立服务，结束后停止验证项目并保留数据卷；记录位于不入库的 `.verification/`。

## 课程门禁

`make check` 运行隔离容器中的后端测试、分层检查、前端类型检查与构建；`make check-security` 运行全历史秘密扫描、架构/授权违规注入检查及前端高危依赖审计。两条命令与 CI 使用同一入口，任一检查失败都会返回非零。容器测试不需要业务数据库凭据或额外外部服务，测试使用本机替身。课程本地验收总控（不启动 Docker）：`python scripts/run_course_acceptance.py`。它按序运行 Go 测试/vet、架构、前端测试/构建/依赖扫描、OpenSpec、违规注入和秘密历史检查；独立步骤失败也会继续，并在 `.verification/course-acceptance-last.json` 留本地记录。真实数据库/队列/OCR/浏览器、镜像和教师原始评分条款未完成时，总状态保持 `INCOMPLETE` 且退出非零。

对已运行实例跑接口用例：`make check-api`（或用 `API_BASE=https://… make check`，`check_all.sh` 会把 `apitest/` 一并执行）。账号与地址全部走环境变量：`API_BASE`、`STUDENT_USERNAME`、`STUDENT_PASSWORD`、`TEACHER_USERNAME`、`TEACHER_PASSWORD`；未设置 `API_BASE` 时该条显式跳过并打印原因，不静默通过。

## 协作与版本
项目由一名开发者维护。主干 `main`，开发分支 `codex/<短横线名称>`；变更目录 `openspec/changes/YYYY-MM-DD-name`。每项改动通过分支提交 Pull request，完成检查后合并；提交信息说明改动及规约名称。版本验收后打标签。源码仓库：https://github.com/fushengyim-dot/course-platform 。仓库为私有，应用仅在本地运行。主干启用保护规则：通过 Pull request 合并，且 `verify` 自动检查必须成功。许可：尚未选择，许可方案待确定。

## 本地账号模式
当前账号能力只支持本地/测试环境。要使用学生账号注册，在 `.env` 中设置 `APP_ENV=local`（或 `test`）、`SYNTHETIC_AUTH_ENABLED=false`、`ACCOUNT_AUTH_ENABLED=true`，然后重建服务。学生用 3–32 位 ASCII 用户名及 15–128 个 Unicode 字符的密码注册；注册不核验学校身份，也不收集手机号或邮箱。教师账号只能由维护者在本机创建：`docker compose exec -it api /server account create-teacher <用户名>`。维护者也可用 `reset-password <用户名>` 重置，或用 `delete <用户名>` 删除账号及其档案/报告。密码输入在终端隐藏。用户没有自助找回入口；登录后可凭旧密码改密。账号和数据不会自动过期，显式删除账号会删除主数据库中关联记录。

账号模式和合成身份模式互斥。账号密码以 Argon2id 哈希保存；数据库连接密码放在本机 `.env`，不得放入日志、镜像、前端或 Git。当前没有自动备份功能；账号删除语义覆盖主数据库，不承诺清除运维人员另行制作的备份。发现凭据泄露时由项目维护者立即撤销并轮换，检查日志、镜像及提交历史中的影响范围；历史清理应保留恢复备份并协调已有克隆。

## 配置与安全

教师上传候选功能仅在账号模式中显式设置 `TEACHER_SOURCE_DIR` 和 `TEACHER_OCR_EXECUTABLE` 两个绝对路径后启用；前者为私有原件目录，后者为真实 Tesseract 程序（需安装 `chi_sim`）。不提供运行时假 OCR。支持 PNG、PDF 和 DOCX（文件上限25 MiB，PNG最多2500万像素，PDF最多200页；DOCX提取正文和表格，不含图片OCR、页眉与脚注），通过 `POST /api/v1/teacher-information/documents` 发送 multipart 字段 `title`、`file` 和 `Idempotency-Key` 请求头。文件仅进入待审核区，不自动发布。可选 `TEACHER_OCR_SCALE_DIVISOR=1|2|3|4`（默认1）只缩小OCR临时输入，不改变原件。中文大字合成样例在设置2时通过逐字核对和真实HTTP/MySQL验收；默认1时仍出现错字。缩小可能降低小字清晰度，须按输入样本验证，不能将提取文字直接作为可信发布内容。

上传者可通过 `GET /api/v1/teacher-information/documents/{id}/integrity` 检查原件；本机维护者可运行 `server teacher-originals reconcile` 读取完整对账清单。对账不删除文件；`unreferenced-retained` 表示暂时没有数据库引用，不能据此判断可删除。数据库提交确认丢失时先查询已提交记录，无法确认则返回503并保留原件。并发重复请求可能留下额外无引用原件，后续人工处理需单独核对。测试替身仅位于测试代码中，真实 OCR 的逐字测试需显式设置合成夹具路径并单独运行。
教师页面为 `/teacher-documents`，沿用 `/positioning` 登录。上传后可读取、校正文稿和来源，通过审核保存后显式发布；新草稿不替换已发布版本，撤回移除检索结果但保留原件与历史。来源链接只校验HTTPS格式，真实性仍需教师核实。`GET /api/v1/published-documents?q=...` 为登录用户提供最多20条文字片段匹配，不是语义检索。教师账号删除不删除已发布知识。默认运行镜像尚未打包Tesseract，启用上传需单独准备含真实OCR的运行环境。

配置字段见 `.env.example`。`HTTP_ADDR` 与 `API_UPSTREAM` 的端口须一致。合成身份仅当 `APP_ENV=local|test` 且 `SYNTHETIC_AUTH_ENABLED=true` 时启用；演示身份可由访问者选择，不能用于实际认证。其他环境设置启用标志会拒绝启动。

## 回退
已有两个经过验证的版本时，在独立目录检出上一标签，使用独立 Compose 项目名和端口，按上述步骤启动并核对 `/health`，再切换入口。自动演练命令：`python scripts/verify_release.py --ref v0.0.2-foundation --previous v0.0.1-skeleton --port 18772`。按上一版、当前版、上一版顺序启动并记录版本、健康检查与耗时；版本可用性见 Tags。数据库结构变更必须先设计兼容及恢复方案。

## 目录与验证记录
`backend/` 为分层服务，`frontend/` 为状态页，`openspec/` 为能力规约，[工程规范索引](docs/standards/README.md)覆盖产品、后端、安全、测试、运维、AI、数据与评审，`docs/releases/` 为版本验证记录。

## 自动检查
Pull request 和开发分支触发 GitHub Actions 的 `verify` 检查：提交边界检查、后端与前端测试、构建，以及全新 Linux 环境中的应用与依赖启动。检查采用独立的随机配置，运行结果可在 Actions 查看。

隔离读写接口示例位于 `backend/examples/`，用于验证认证、资源归属、输入边界和幂等约定，不挂载到正式服务。验证命令与结果见 [验证记录](docs/verification.md)。

## 独立提取消费者（候选）

`backend/cmd/extraction-worker` 独立运行，尚未替换同步上传接口。仅支持 `APP_ENV=local|test`，要求显式配置 `MYSQL_HOST/PORT/DATABASE/USER/PASSWORD`、`TEACHER_SOURCE_DIR`、`TEACHER_OCR_EXECUTABLE`、`EXTRACTION_AMQP_URL` 和 `EXTRACTION_QUEUE`。AMQP地址须包含账号密码并指向专用测试队列；配置放本机私密环境，不写入命令示例、日志或Git。原件目录必须已经存在，OCR路径必须指向真实Tesseract。默认OCR缩放为1。

在隔离库备份及恢复验证后，从backend目录显式执行 `go run ./cmd/extraction-worker migrate`，再执行 `go run ./cmd/extraction-worker`。普通启动不自动迁移；007只新增任务与待发送消息表，不删除旧资料。任务接收仓储提供Enqueue；异步上传/状态接口须显式设置TEACHER_ASYNC_ENABLED=true，原同步上传接口保留，教师页面已改用异步任务接口。不能仅启动worker就认定页面上传已改为异步。消费者按任务租约防重复写，提取结果仍待教师审核，不自动发布。撤销本次启用时停止worker，保留新表和原件，原同步服务继续可用。

无Docker检查：`go test ./...`、`go vet ./...`。真实链测试 `TestRealExtractionMySQLRabbitOCR` 仅在隔离环境标志、专用数据库、专用AMQP地址、真实OCR路径和虚构图片及期望文字均明确配置时运行；默认跳过。它覆盖实际提取、重复消息和旧租约/撤权拒绝，尚不能代替真实代理重启、提交断连和独立进程恢复验收。
真实联测还要求 EXTRACTION_REAL_ORIGINAL_DIR 为预先准备的私有绝对目录；每次测试创建独立子目录并保留原件、测试表记录和专用队列，不自动清理。


## 教师异步上传接口（候选）

本机账号模式及教师存储/OCR配置完整时，服务器进程设置 `TEACHER_ASYNC_ENABLED=true` 才注册异步接口，默认关闭。独立worker使用同一数据库和私有原件目录，需单独启动。默认镜像尚未包含真实OCR；当前Compose使用者仍需单独准备教师运行环境与环境变量覆盖，不能只改.env就认为镜像可运行。

- `POST /api/v1/teacher-information/extraction-tasks`：与同步上传相同的multipart字段title/file和Idempotency-Key。返回202/ACCEPTED、任务ID、状态、尝试次数及Location查询地址；不在请求内执行OCR或连接消息队列。PDF/DOCX在此仅检查文件标识，完整提取失败会体现在任务状态。
- `GET /api/v1/teacher-information/extraction-tasks/{id}`：仅本人教师可读，其他教师与不存在均404。返回pending/processing/succeeded/failed；成功附document_id，用现有教师资料审核/发布接口继续。失败只给安全分类，不包含正文、文件路径或内部错误。响应禁止缓存。
- 同一教师同一编号、相同标题/文件名/内容重试返回原任务；内容变化或同步/异步跨路径复用编号返回409。跨路径同时提交在账号行锁内检查，只有一个路径能持久化。
- 原件先独占保存并校验，再写任务及待发送消息。数据库结果不确定时保留原件，只有查到匹配任务且原件完整才返回202，否则503；可用同一编号重试。原件及任务不会自动清理。

新增接口目前完成无Docker回归、自审和候选接入；真实HTTP/MySQL、队列恢复和浏览器异步交互仍须单独验收。`TestRealAsyncHTTPMySQL` 需要专用隔离库和 `EXTRACTION_REAL_ORIGINAL_DIR`，默认跳过；测试保留虚构原件和记录。


教师页面现在显示等待、提取中、失败和完成状态，每2秒查询一次、最多60次，单次状态请求10秒超时。查询失败或超过自动查询上限后，点击“查询 / 继续查询”只读取任务，不重复上传。上传响应丢失后再次“提交提取任务”沿用同一编号；任务明确失败后，“重新提交提取”使用新编号，需要保留或重新选择原文件。提取成功自动读取审核内容，读取失败可单独重试。未保存审核时禁止任务重查覆盖草稿；切换文件/任务和退出页面会停止旧查询。刷新后可输入任务编号继续查询，不在浏览器持久存储原件或任务信息。后端未显式开启异步接口时，页面提示服务未启用，不自动回退同步上传。
