# 部署指南

本文按 Linux 主机上的 systemd 服务编写。公开访问 Web 工作台时，应在前面配置 TLS 反向代理。代理入口使用原始 TCP 连接，不能套普通的 HTTP 反向代理规则。

## 端口和流量

| 监听项 | 默认值 | 协议 | 用途 |
|---|---:|---|---|
| Web 工作台 | `8080` | HTTP | 账户、设置和代理管理 |
| 共享代理入口 | `18792` | 原始 TCP | HTTP 代理和 SOCKS5 客户端 |
| 独立端口 | `20000–20999` | 原始 TCP | 按代理分配的监听端口 |

只开放实际使用的端口。管理工作台应留在内网，或限制为受信任的来源地址；代理入口按需单独开放。如果不使用独立端口，就无需开放整个端口段。

## 编译

项目使用 Go 1.23，SQLite 驱动为纯 Go 实现。Linux x86-64 编译命令：

```sh
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
  go build -trimpath -ldflags='-s -w' -o unicorn ./cmd/server
```

编译 ARM64 时将 `GOARCH=amd64` 改成 `GOARCH=arm64`。也可以运行 `./scripts/build_deploy.sh` 一次生成两种架构的二进制，文件会写入 `dist/`。前端资源已嵌入二进制。

## 使用 systemd

创建运行账户和数据目录。把二进制安装到 `/opt/unicorn/unicorn`，数据库放在独立的数据目录中：

```sh
sudo useradd --system --home-dir /var/lib/unicorn --shell /usr/sbin/nologin unicorn
sudo install -d -o unicorn -g unicorn -m 0750 /var/lib/unicorn
sudo install -d -o root -g root -m 0755 /opt/unicorn
sudo install -o root -g root -m 0755 ./unicorn /opt/unicorn/unicorn
```

创建 `/etc/systemd/system/unicorn.service`：

```ini
[Unit]
Description=Unicorn Proxy
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
User=unicorn
Group=unicorn
WorkingDirectory=/var/lib/unicorn
ExecStart=/opt/unicorn/unicorn \
  -addr 127.0.0.1:8080 \
  -db /var/lib/unicorn/unicorn.db \
  -shared-port 18792 \
  -port-start 20000 \
  -port-end 20999 \
  -idle-minutes 60 \
  -per-user-limit 200
Restart=on-failure
RestartSec=3
LimitNOFILE=65535
NoNewPrivileges=true
PrivateTmp=true
ProtectSystem=strict
ProtectHome=true
ReadWritePaths=/var/lib/unicorn

[Install]
WantedBy=multi-user.target
```

这里把工作台绑定在 `127.0.0.1`，供同一台机器上的反代访问。若需要直接从其他设备访问，应绑定到私有网卡地址，并用防火墙限制来源。

启动服务并查看状态：

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now unicorn
sudo systemctl status unicorn
sudo journalctl -u unicorn -n 100 --no-pager
```

首次初始化时创建的账户会成为管理员。请从 HTTPS 或可信网络完成初始化；账户创建完成后，如无注册需求，可在工作台关闭注册。

## 为工作台启用 HTTPS

Caddy 配置示例：

```caddyfile
proxy.example.com {
    reverse_proxy 127.0.0.1:8080
}
```

Nginx 示例：

```nginx
server {
    listen 443 ssl;
    server_name proxy.example.com;

    # 按实际证书路径配置 ssl_certificate 和 ssl_certificate_key。

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_http_version 1.1;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_read_timeout 90s;
        proxy_send_timeout 90s;
    }
}
```

共享代理和独立端口不是 HTTP 服务，不能用普通 `reverse_proxy` 代理。它们应由客户端直接连接，并按需通过主机防火墙和云安全组放行。

## 防火墙

如果工作台只通过同机上的 Caddy 或 Nginx 对外提供服务，不要把它的 loopback 端口开放到公网。以下 UFW 规则仅开放代理入口：

```sh
sudo ufw allow 18792/tcp
sudo ufw allow 20000:20999/tcp
```

能限制来源地址时，尽量使用白名单。云平台安全组也要配置相同的限制；不使用独立端口时，省略对应规则。

## 配置项

环境变量用于提供默认值；对应的命令行参数优先级更高。程序支持 `-addr`、`-db`、`-public-host`、`-shared-port`、`-port-start`、`-port-end`、`-idle-minutes` 和 `-per-user-limit`。

| 环境变量 | 默认值 | 说明 |
|---|---:|---|
| `UP_ADDR` | `:8080` | 工作台监听地址 |
| `PORT` | — | 托管平台提供的 HTTP 端口，仅在未设置 `UP_ADDR` 时使用 |
| `UP_DB` | `unicorn.db` | SQLite 数据库路径 |
| `UP_PUBLIC_HOST` | 空 | 导出配置中使用的对外主机名 |
| `UP_SHARED_PORT` | `18792` | 共享代理入口端口 |
| `UP_PORT_START` / `UP_PORT_END` | `20000` / `20999` | 独立端口池范围 |
| `UP_IDLE_MINUTES` | `60` | 独立端口空闲多久后可回收 |
| `UP_PER_USER_PORT_LIMIT` | `200` | 单账户独立端口数上限 |
| `UP_SESSION_TTL_HOURS` | `336` | 登录会话有效期 |
| `UP_CHECK_TIMEOUT_SECONDS` | `15` | 代理链路检测超时 |
| `UP_MAX_IMPORT_KB` | `2048` | 单次导入内容上限 |
| `UP_MAX_IMPORT_ROWS` | `2000` | 单次导入行数上限 |
| `UP_MAX_EXPORT_ROWS` | `1000` | 单次导出行数上限 |
| `UP_ALLOW_REGISTRATION` | `true` | 初始注册开关 |
| `UP_INVITATION_REQUIRED` | `true` | 注册时是否需要激活码 |
| `UP_ACTIVATION_REQUIRED` | `true` | 是否需要激活账户后使用 |
| `UP_UPSTREAM_TIMEOUT_SECONDS` | `30` | 连接上游代理的超时 |

部分设置会在工作台保存到 SQLite；再次启动时，已保存值可能优先于启动默认值。需要调整持久化设置时，请通过工作台修改。

部分托管环境会提供 `PORT`。如果需要使用该值且不打算手动指定监听地址，请不要设置 `UP_ADDR`；显式设置后者时，`PORT` 不会覆盖它。

## 首次启动检查

确认本机工作台可达、监听端口符合预期：

```sh
curl -fsS http://127.0.0.1:8080/api/setup
sudo ss -lntp | grep -E ':8080|:18792|:20000'
```

在工作台中设置对外主机名，导入一个上游并完成检测，再导出客户端配置。随后从客户端测试：

```sh
curl -x 'http://<username>:<password>@<proxy-host>:18792' https://api.ipify.org
```

将占位符替换为工作台实际生成的凭据和地址。不要把有效凭据写入公开 issue 或提交到仓库。

## 备份和恢复

SQLite 使用 WAL 模式。服务运行时，使用 SQLite 的在线备份命令，不要只复制主数据库文件：

```sh
sqlite3 /var/lib/unicorn/unicorn.db \
  ".backup '/path/to/backup/unicorn-$(date +%F).db'"
```

备份目录也应限制访问。恢复时先停止服务，再替换数据库并检查文件权限，最后重新启动：

```sh
sudo systemctl stop unicorn
sudo install -o unicorn -g unicorn -m 0640 /path/to/backup.db /var/lib/unicorn/unicorn.db
sudo systemctl start unicorn
```

确认恢复后的服务正常之前，保留当前数据库副本。

## 升级

先备份数据库，再用新版本二进制替换旧文件：

```sh
sudo systemctl stop unicorn
sudo install -o root -g root -m 0755 ./unicorn /opt/unicorn/unicorn
sudo systemctl start unicorn
sudo journalctl -u unicorn -n 100 --no-pager
```

## 常见问题

| 现象 | 检查方向 |
|---|---|
| 工作台无法打开 | 检查 `systemctl status`、监听地址、反代上游和防火墙规则。 |
| 客户端提示连接被拒绝 | 确认代理监听已经启动，主机防火墙和云安全组均已放行对应端口。 |
| 客户端返回 `407` | 重新从工作台导出入口；凭据可能已轮换或复制不完整。 |
| 链路检测失败 | 检查服务器到上游的网络连通性、代理地址、端口、协议和认证信息。 |
| 独立端口申请失败 | 检查端口范围、已占用端口和该账户的端口配额。 |
| 导出的主机名不正确 | 在工作台设置对外主机名后重新导出。 |
| 反代后的请求超时 | 检查反向代理读超时，并查看服务日志。 |

## 本地集成测试

端到端脚本默认访问本机 `18080`，并将测试数据放入 `/tmp/up_e2e/up.db`。在一个终端启动独立实例：

```sh
mkdir -p /tmp/up_e2e
UP_ADDR=127.0.0.1:18080 \
UP_DB=/tmp/up_e2e/up.db \
UP_SHARED_PORT=18792 \
UP_PORT_START=21000 \
UP_PORT_END=21050 \
./run.sh
```

在另一个终端运行所需检查：

```sh
python3 scripts/e2e.py
python3 scripts/api_contract.py
python3 scripts/isolation.py
python3 scripts/frontend_contract.py
python3 scripts/route_audit.py
```

`e2e.py` 会创建测试管理员和代理记录；其后的部分脚本会继续使用这份测试数据库。请确保启动的是临时实例，不能把这些脚本指向真实服务或生产数据库。`live_tunnel.py` 和 `soak.py` 会通过该临时实例建立本机测试连接。
