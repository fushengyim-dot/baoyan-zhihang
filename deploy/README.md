# 部署配置（阿里云 ECS 单机）

演示环境是一台 2 vCPU / 4 GiB 的 Ubuntu 22.04。4 GiB 装不下完整 Go 工具链，所以构建发生在别处，服务器只接收产物。

## 拓扑

| 组件 | 位置 | 说明 |
| --- | --- | --- |
| nginx 1.18 | `0.0.0.0:80` / `:443` / `:8080` | 80 只做 ACME 校验并 301 到 443；443 承载全站；8080 只 301，兼容旧链接 |
| api | `127.0.0.1:18090` | 静态二进制，systemd 托管，只被 nginx 反代访问 |
| mysql | `127.0.0.1:3306` | 库 `group_platform`，账号与知识库元数据 |
| qdrant | `0.0.0.0:6333` | 向量库，安全组未放行，仅本机使用 |

## 构建与投放

```bash
# 后端：静态二进制
cd backend && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags "-s -w" -o /tmp/baoyan-api ./cmd/server
# 前端
cd frontend && npm run build && tar czf /tmp/baoyan-web.tgz -C dist .
```

服务器侧落盘位置：`/opt/baoyan/bin/api`、`/opt/baoyan/web/dist`、`/opt/baoyan/api.env`、`/opt/baoyan/teacher-sources`（700）。

## systemd 与就绪门

`systemd/baoyan-api.service` 里除了 `ExecStart`，还有一条 `ExecStartPost=/opt/baoyan/bin/api probe`：probe 会轮询 `/health` 直到 200 才返回，因此 `systemctl restart` 成功就等于接口已经能接流量，不会出现“服务是 active、nginx 还在返 502”的窗口。

这条门是为了修一个实测问题：pdfium 的 WASM runtime 原先在注册路由时同步编译，单这一步 13.5 秒，重启后 nginx 有十几秒的 502。现在 PDF 池改成懒初始化 + 后台预热，`listen` 打点落在 26 ms。

## HTTPS

```bash
apt-get install -y certbot
certbot certonly --webroot -w /var/www/acme -d <域名> --agree-tos --register-unsafely-without-email
```

证书路径 `/etc/letsencrypt/live/<域名>/{fullchain,privkey}.pem`，续期由 `certbot.timer` 每日检查；`baoyan-tls.conf` 的 80 server 块保留 `/.well-known/acme-challenge/`，否则续期会失败。

## 回滚

- 二进制：`/opt/baoyan/bin/api.old` 换回 `api` 再 restart
- 8080 恢复成完整站点：`/etc/nginx/sites-available/baoyan.8080-origin.bak` 换回 `baoyan` 再 reload
