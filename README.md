# Unicorn Proxy

Unicorn Proxy 是一个自托管代理网关，带有用于管理代理和账户的 Web 工作台。导入上游代理后，客户端连接共享入口，网关根据接入凭据把请求转发到对应上游；需要时也可以给代理分配独立端口。

```text
客户端（HTTP / SOCKS5）──> 代理网关 ──> 对应的上游代理
                              └── Web 工作台
```

客户端入口支持 HTTP 代理和 SOCKS5；上游支持 HTTP、HTTPS、SOCKS5 和 SOCKS5H。

## 本地运行

需要 Go 1.23 或更新版本。

```sh
git clone <repository-url>
cd <repository-directory>
go test ./...
./run.sh
```

打开 <http://127.0.0.1:8080>。首次初始化创建的账户会成为管理员。默认情况下，工作台监听 `8080`（`:8080` 会绑定所有网卡），共享代理入口监听 `18792`，独立端口从 `20000–20999` 中分配。部署到公网前，请按部署文档限制工作台的访问地址。

`run.sh` 默认把 `unicorn.db` 放在项目目录。可以用 `UP_DB` 把本地数据放到别处：

```sh
UP_DB="$HOME/.local/share/unicorn/unicorn.db" ./run.sh
```

也可以直接编译并启动单个二进制：

```sh
go build -o unicorn ./cmd/server
./unicorn -addr 127.0.0.1:8080 -db ./unicorn.db -shared-port 18792
```

前端资源在编译时嵌入程序，不需要另行构建。Linux amd64 和 arm64 发布包可通过 `./scripts/build_deploy.sh` 生成，输出在 `dist/`。

## 功能概览

- 混合导入常见的 `host:port:user:pass`、`user:pass@host:port` 和代理 URL 格式。
- 检查上游连通性，并在工作台查看状态。
- 按 URL、文本、用户名密码或主机密码格式导出客户端配置。
- 通过接入凭据在共享端口上选择上游，也可为单条代理申请独立端口。
- 查看代理流量和当前连接数。
- 管理账户、激活码、中转节点、订阅及服务器节点。

## 代码结构

```text
cmd/server/        服务启动与退出
internal/api/      HTTP 接口和认证中间件
internal/auth/     密码哈希与凭据生成
internal/config/   环境变量和启动参数
internal/core/     共享及独立代理监听
internal/exporter/ 配置导出
internal/parser/   上游代理文本解析
internal/relay/    中转节点选择
internal/store/    SQLite 持久化
internal/upstream/ 上游协议握手
web/               嵌入式工作台
scripts/           本地测试与构建脚本
```

## 测试

```sh
go test ./...
python3 scripts/frontend_contract.py
python3 scripts/route_audit.py
```

前两个 Python 检查脚本会直接读取源码，不启动服务。端到端脚本需要单独启动一个本地测试实例；命令和数据库隔离说明见[部署文档的本地集成测试](DEPLOY.md#本地集成测试)。不要让测试脚本连接生产数据库。

## 部署

Linux systemd 部署、网络规则、TLS 反代、数据库备份和升级步骤见 [DEPLOY.md](DEPLOY.md)。

## 数据与安全

账户、会话、代理凭据和设置保存在 SQLite 数据库中；数据库及其备份应限制访问。公开访问时，为工作台配置 HTTPS，并限制管理页面的来源地址。完成所需账户创建后，关闭开放注册。服务器节点订阅链接本身具有访问权限，应当按凭据保管。

仓库目前没有 `LICENSE` 文件。公开发布前，请补上你选择的许可证。
