# 门禁在 CI 上先红（第 11 课第 5 节证据）

## 一、手段
GitHub Actions，工作流 `.github/workflows/ci.yml`（触发条件 `on: [push, pull_request]`），在 GitHub 提供的干净 runner 上执行仓库 `Makefile` 的 `check` 目标。

## 二、查了什么
推送提交 `ced51a4` 到 `master` 后自动触发，依次执行：配置三处一致（`check_env_parity.py`）、密钥零命中（`check_secrets.py`）、后端 `go test ./...`、工具服务 `go test ./...`、前端 `npm test`、前端 `npm run build`。

## 三、判据
任一步非零即失败（`Makefile:10` 的 `check` 目标 → `Error 1`），失败时日志留存、合并被挡。

## 四、结果
- 运行编号 `46268782998`，分支 `master`，结论 **failure**，耗时 **1m29s**。
- 失败点在“单元与离线检查”步骤的 `go vet` 环节（copylocks）：
  - `internal/adapter/account_store.go:119` `CreateAccountSession passes lock by value`
  - 同文件 `:143` `ResolveAccountSession`、`:152` `RevokeAccountSession`、`:157` `RevokeAccountSessions`、`:162` `UpdatePassword`、`:185` `ResetPassword`、`:197` `DeleteAnyAccount`、`:212` `DeleteAccountByUsername`
  - 根因：`AccountStore` 含 `sync.Map`，这些方法用**值接收者**，等于复制了锁。
  - 同类问题：`internal/adapter/account_n3_authorization_integration_test.go:86`、`:87` 从 `accounts` 复制了含锁的值。

## 五、与本机结果的差异（关键）
同一提交在本机 `make check` 为 `RESULT=PASSED`，在 CI 上却是 `failure`。查清后不是“环境玄学”，而是两套模式的检查项不同：

- 本机无 Docker，`scripts/check_all.sh` 走 `MODE=offline`，只执行：配置一致性、密钥扫描、后端 `go test ./...`、工具服务 `go test ./...`、前端测试与构建。
- CI runner 自带 Docker，同一脚本走 `MODE=docker`，执行 `compose.test.yaml` 的 `checks` 服务（`deploy/checks.Dockerfile`），其中包含 `go vet ./...`。
- `copylocks` 属于 `go vet` 的检查，`go test` 默认启用的 vet 子集不包含它，所以 offline 模式永远不会报。

单独在本机执行 `go vet ./internal/adapter/` 可以复现同一批报错，说明缺陷客观存在，不是版本差异造成的误报。

结论：门禁要求“本地与 CI 跑同一条命令”，本项目实际是两套检查清单，这条链本身不成立。

## 五之二、收口要做的三件事
1. offline 模式补上 `go vet ./...`，使两种模式检查项一致。
2. 修 `AccountStore` 的值接收者为指针接收者，测试同步改为取地址。
3. 重跑 CI 至绿，作为“先红后绿”的后半段证据。

## 六、处置
待修（放在第 4 步“收口”统一处理）：把相关方法改为指针接收者，测试里改为取地址传递；改完重跑 CI 至绿。

## 收口后的三次真实 CI run（按顺序）

| run | 提交 | 结论 | 失败原因 |
|---|---|---|---|
| 46268782998 | ced51a4 | failure / 1m29s | `go vet` copylocks：`AccountStore` 值接收者复制 `sync.Map` |
| 46274085008 | 22cb8bd | failure / 短 | 容器内无 `bash`：`check_all.sh` 用 `bash -c` 调步骤 |
| 46274331097 | 7c08223 | failure / 短 | 容器内缺 `compose.yaml` 与 `git`：配置一致性与密钥扫描两项在镜像里跑不了 |

三次失败原因完全不同，且逐次都在往“环境差异”深处走：第一次是静态检查缺项、第二次是 shell 差异、第三次是镜像内容缺文件。这条链本身就是第 6 节复盘要的“为什么只有换环境才炸”。

下一步（未做）：容器模式需要补 `git` 与仓库级文件（`compose.yaml`、`.env.example` 等），或把这两项标记为“仅宿主模式”，并在报告里说明为什么容器里不做历史密钥扫描。

## 第一次真实绿

| run | 提交 | 结论 | 耗时 |
|---|---|---|---|
| 46274766291 | 1bec912 | **success** | 约 2 分钟 |

修的是第三次失败的两个硬缺：镜像里装了 `git`、拷进 `compose.yaml` 与 `.env.example`、纳入 `mcp-server`，并把 `.dockerignore` 的排除规则补齐（`**/.git`、`**/.env*` 会把需要的东西也挡在构建上下文外，必须显式反向放行）。

至此三种环境的检查项一致：宿主 offline、CI 的 docker 模式、容器内 `--inner` 走同一个 `run_checks()`。红→绿完整记录：

- 红：`46268782998`（copylocks）
- 红：`46274085008`（缺 bash）
- 红：`46274331097`（缺 compose.yaml / git）
- 绿：`46274766291`

## 分支保护已开启（master）

设置（2026-11-29，`gh api ... branches/master/protection`）：

- 必须通过 PR 合并（`required_pull_request_reviews` 存在，要求 0 个批准，单人仓库也能合）
- 必须通过 2 个检查：`gate`、`verify`，且 **strict**（分支落后于基线时也要重跑）
- 管理员同样受限（`enforce_admins=true`）
- 禁止强推、禁止删除分支

### 当场验证：直推被拒（原文照录）

```
git commit --allow-empty -m "probe: 验证分支保护是否拦住直推"
git push origin HEAD:master

remote: - Changes must be made through a pull request.
remote: - 2 of 2 required status checks are expected.
 ! [remote rejected] HEAD -> master (protected branch hook declined)
error: failed to push some refs to 'https://github.com/fushengyim-dot/baoyan-zhihang.git'
```

探针提交已 `git reset --hard` 回退，远端历史未受影响（HEAD 仍为 `f88f52d`）。

这就是“门禁三件套”的第三件——**不可绕过的规则**：命令（`make check`）与执行者（Actions）之前都有了，但没有这条规则时，谁都能把红着的东西推上去；有了它，服务端直接拒收。

### 副作用（要写进报告）

保护开启后，本仓库的任何改动（包括这份报告本身）都不能直推 `master`，必须走：开分支 → 提交 → 开 PR → `gate` + `verify` 通过 → 合并。下一次提交因此会是一条 PR 记录，而不是一条 push 记录。

## 第二轮：PR #1 上的连续失败与修复（2026-11-29）

| 序 | 失败点 | 根因 | 修复 |
| --- | --- | --- | --- |
| 5 | verify 启动验收环境 180s 超时 | compose.yaml 的 mcp-tools 引用 `internal` 网络，但根级未定义 | 补 `networks: internal: driver: bridge` |
| 6 | qdrant 容器 unhealthy | 镜像为 distroless（无 shell），`CMD-SHELL ... /dev/tcp` 健康检查必然失败 | 删除该健康检查，容器就绪由 api 的 `/health` 探针覆盖 |
| 7 | Trivy 扫 Web 镜像 13 项高危 | 基础镜像 libxml2 旧版本（可修） | `apk update && apk add --upgrade libxml2 libxslt` + 基础镜像换 `nginx:1.30.8-alpine3.24` |
| 8 | Trivy 扫 Qdrant 镜像 2 项高危 | `libssl3t64` CVE-2026-107494 / CVE-2026-124709，Debian 标记 `fix_deferred`（上游暂无修复） | 待定：记名豁免（带到期日）或暂缓合并 |

结论：Web 镜像已扫干净；Qdrant 的 2 项属上游未修复，改为限定豁免（见下）。

| 9 | verify 到“真实浏览器账号生命周期验收”失败 | 脚本在新账号上直接点“提交档案并生成定位报告”，但新账号档案表单为空，前端校验先拦下，根本没发出请求 | 按真实用户路径补填「本科院校/年级/专业/成绩概况」四个必填项，断言一条不动 |
| 10 | verify 到“从当前版本复现”失败（0.4 秒） | `scripts/verify_release.py` 自己起 Compose，但没有提供 `MCP_AUTH_TOKEN`，必填变量缺失直接起不来 | 用项目名派生令牌 `verify-<project>`（不额外消耗随机值，避免打破该脚本自己的单测） |

### 限定豁免（第 8 项的处理）
`.trivyignore.yaml` 只放 CVE-2026-107494、CVE-2026-124709 两条，写明“Debian 标记 fix_deferred，上游无补丁”，到期日 2026-12-31；`trivyignores` 只挂在 Qdrant 镜像那一步，其余镜像仍是零豁免。到期不复查即失效，属于有期限的有据豁免，不是把高危扫描关掉。

### 结果
- run `46283497301`：`gate` 两路 pass，`verify` **pass（5m28s）** —— 本项目第一次把“构建镜像 → 起全套容器 → 真实浏览器跑完整账号生命周期 → 从当前版本独立复现”这条路走通。
- PR #1 `https://github.com/fushengyim-dot/baoyan-zhihang/pull/1` 于 2026-11-29T16:26:38Z **合并**，合并提交 `acf76ec`。分支保护未放行任何绕过：全程必须走 PR，且 `gate`、`verify` 双绿才点的合并。
- `release rollback` 仍红：它要 `v0.0.2-foundation` 这个标签，远端一个标签都没有。属非必需检查，不阻塞合并；已记录为待办。
