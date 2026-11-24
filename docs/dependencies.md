# 依赖用途
React / React DOM（MIT）：状态页面；TypeScript（Apache-2.0）类型检查；Vite（MIT）前端构建。
Go标准库（BSD）：HTTP、日志、配置；go-sql-driver/mysql（MPL-2.0）：MySQL连接；golang.org/x/crypto/argon2（BSD-3-Clause）：本地账号密码哈希；golang.org/x/term（BSD-3-Clause）：维护者命令中隐藏密码输入。间接依赖 filippo.io/edwards25519（BSD-3-Clause）锁定1.1.1，已修复扫描发现的GO-2026-4503；golang.org/x/sys（BSD-3-Clause）提供x/term间接系统调用支持。
MySQL官方服务镜像（GPL及随附组件许可）、Qdrant官方 `v1.20.2` 二进制和静态界面（Apache-2.0）、Distroless Debian 13 C/C++运行时、NGINX（BSD及随附组件许可）、Node与Go工具镜像用于本地开发与运行；Qdrant最终镜像由 `docker/qdrant.Dockerfile` 从官方镜像提取程序、SPDX软件物料清单、配置和静态界面，使用项目内Go标准库入口保留可选的OOM恢复行为。发布运行镜像前需核对其中的完整许可证清单。
MySQL运行镜像重建容器启动辅助程序 gosu 1.19（Apache-2.0）：使用上游固定源码提交 `6456aaa0f3c854d199d0f037f068eb97515b7513` 和官方 Go `1.27.4` 工具镜像编译，替换上游预编译二进制；镜像构建移除服务不使用的 MySQL Shell。定义见 `docker/mysql.Dockerfile`，真实数据库生命周期测试与镜像扫描需分别通过。
版本锁定见package-lock.json、go.mod/go.sum、Dockerfile与compose.yaml。安全扫描结果另记版本检查记录，不将选定版本视作安全保证。

教师文件提取：go-pdfium v1.21.4（MIT）提供本机PDFium WASM解析与逐页渲染；wazero v1.12.0（Apache-2.0）执行WASM，go-commons-pool/v2 v2.1.2（Apache-2.0）管理解析实例，google/uuid v1.6.0（BSD-3-Clause）与x/text（BSD-3-Clause）为间接依赖。DOCX解包与XML解析使用Go标准库，不获取外部关系、不落盘解压。PDFium嵌入二进制的漏洞范围不能仅由Go模块扫描覆盖，正式镜像验收须单列检查。

本批构建工具链最低Go1.27.4，修复GO-2026-6859；x/crypto更新至v0.59.0以移除旧模块的openpgp告警（应用只使用Argon2id，原扫描未发现调用openpgp）。复扫结果以本批验证记录为准。

独立提取消费者：github.com/rabbitmq/amqp091-go v1.16.0（BSD-2-Clause），官方AMQP客户端，用于显式配置的隔离RabbitMQ；需发布确认及手动消息确认，不自动开启HTTP异步路径。依赖扫描和真实队列验收分别记录。
SQL事务故障测试：github.com/DATA-DOG/go-sqlmock v1.5.2（BSD-3-Clause），仅测试依赖；模拟驱动结果不作为真实MySQL事务/锁验收。


教师资料真实浏览器验收：GitHub Actions 的 ubuntu-24.04 托管运行环境提供 Google Chrome；验收脚本使用 Node.js 22 内置 WebSocket 与 Chrome DevTools Protocol 驱动实际浏览器，不增加 npm 运行或测试依赖。每次检查输出实际 Chrome 版本；浏览器仅连接该 job 的隔离 API 和正式前端镜像，使用一次性教师账号及虚构图片。

定位流程 MCP：官方 `github.com/modelcontextprotocol/go-sdk v1.8.0`（源代码部分为 Apache-2.0/MIT；SDK 文档为 CC-BY-4.0，不打包进应用镜像）。用于定位服务进程内一次性 MCP 客户端/服务端会话；不启用 OAuth、HTTP MCP 端点或额外网络服务。上游模块依赖与校验值取自固定标签 v1.8.0 的 `go.mod`/`go.sum`。直接及传递依赖许可为：`github.com/golang-jwt/jwt/v5`（MIT）、`github.com/google/go-cmp`（BSD-3-Clause）、`github.com/google/jsonschema-go`（MIT）、`github.com/segmentio/encoding`（MIT）、`github.com/segmentio/asm`（MIT）、`github.com/yosida95/uritemplate/v3`（BSD-3-Clause）、`golang.org/x/oauth2`、`golang.org/x/time`、`golang.org/x/tools`、`golang.org/x/sync`、`golang.org/x/sys`（均为 BSD-3-Clause）。当前 Go 工具链缺失，模块整理、编译和依赖扫描待补；`go mod tidy` 后还需按实际解析结果复核传递依赖。
