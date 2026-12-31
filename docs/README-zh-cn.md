<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca" target="_blank" rel="noopener noreferrer">
    <img width="160" height="160" src="../dashboard/src/assets/logo.svg" alt="Rebecca logo">
  </a>
</p>

<h1 align="center">Rebecca</h1>

<p align="center">
  用于运营代理和 VPN 服务的自托管面板，基于 <a href="https://github.com/XTLS/Xray-core">Xray</a>
</p>

<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/rebeccapanel/Rebecca/build.yml?style=flat-square" alt="Build status"></a>
  <a href="../LICENSE"><img src="https://img.shields.io/github/license/rebeccapanel/Rebecca?style=flat-square" alt="License"></a>
  <a href="https://t.me/rebeccapanel_rebecca"><img src="https://img.shields.io/badge/telegram-channel-blue?style=flat-square&logo=telegram" alt="Telegram channel"></a>
</p>

<p align="center">
  <a href="../README.md">English</a> /
  <a href="./README-fa.md">فارسی</a> /
  <a href="./README-zh-cn.md">简体中文</a> /
  <a href="./README-ru.md">Русский</a>
</p>

## Rebecca 是什么？

手动运营代理服务，意味着要为每个账户修改服务器配置、自己记录流量和到期时间，并在每台服务器上重复一遍。Rebecca 在一个网页面板中完成这些工作：入站只需定义一次，组合成服务，再为每个用户设置各自的限制。每个用户拿到一条订阅链接，服务器变化时链接内容随之更新。

后端使用 Go 编写，面板使用 React。

## 功能

- **协议：** VLESS（TLS、REALITY、Vision）、VMess、Trojan、Shadowsocks、Hysteria2、MASQUE、WireGuard、AmneziaWG、OpenVPN、IKEv2、L2TP/IPsec、SSTP、AnyConnect、SSH 等。完整列表和各协议的限制见[入站指南](../tutorials/content/docs/admin/inbounds.md)。
- **节点：** 在多台服务器上运行入站，并在一个面板中管理。
- **用户限制：** 流量、到期时间、周期重置、首次连接后激活、设备（IP）限制和速度限制。
- **订阅：** 分享链接、二维码、Clash、Clash Meta、sing-box、Outline 以及 Xray/V2Ray JSON。
- **管理员：** 角色与权限、独立配额、两步验证和 API 密钥。
- **运维：** 流量统计、诊断、日志、Telegram 备份与通知、Webhook、HAProxy 端口共享。
- **自动化：** REST API、命令行工具，以及供 AI 助手使用的 MCP 服务器。
- **面板语言：** 英语、波斯语、俄语和中文。

另有独立的 Premium 版本，增加管理员钱包、分销商、自定义面板逻辑和节点自动安装。上述其他功能均包含在本开源版本中。

## 环境要求

- 带 systemd 且有 root 权限的 Linux 服务器（amd64、386、arm64、armv5/6/7 或 s390x）。
- 从服务器外部访问面板需要域名和 SSL 证书。
- SQLite、MySQL 或 MariaDB。

## 安装

安装脚本会创建 systemd 服务，并下载对应架构的版本：

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/master/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install
```

安装 dev 通道（改动最新，测试较少）：

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/dev/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install --dev
```

请按上面的方式通过 `sudo bash -s --` 执行。使用 `sudo bash -c "$(curl ...)"` 可能报 `Argument list too long`。

安装程序会询问使用哪种数据库。可用 `--database sqlite`、`--database mysql` 或 `--database mariadb` 跳过询问。要增加服务器，请在其上安装 [Rebecca 节点](https://github.com/rebeccapanel/rebecca-node)。

## 首次登录

程序位于 `/opt/rebecca`，配置位于 `/opt/rebecca/.env`，数据位于 `/var/lib/rebecca`。创建一个完全权限管理员：

```bash
rebecca cli admin create --role full_access
```

然后将域名解析到服务器、申请证书，打开 `https://YOUR_DOMAIN:8000/dashboard/`。面板无法通过 IP 地址访问。

没有域名时可用于测试：建立 SSH 隧道，隧道保持期间访问 `http://localhost:8000/dashboard/`：

```bash
ssh -L 8000:localhost:8000 user@server
```

## 使用方法

在面板中五步即可得到一个可用账户：

1. **入站：** 选择服务器监听的协议和端口。
2. **主机：** 设置客户端连接的地址。
3. **服务：** 将主机组合成套餐。
4. **用户：** 创建带流量和到期限制的账户。
5. **链接：** 把订阅链接或二维码交给用户。

[快速开始](../tutorials/content/docs/quick-start.md)逐步说明。

服务器上的常用命令：

```bash
rebecca status
rebecca logs
rebecca restart
rebecca backup
rebecca update
rebecca ssl
rebecca --help
```

## 配置

配置来自 `/opt/rebecca/.env` 或环境变量。[`.env.example`](../.env.example) 列出全部变量及默认值。通常只需修改以下几项：

| 变量 | 说明 |
| --- | --- |
| `SQLALCHEMY_DATABASE_URL` | 数据库地址，必填。变量名为兼容而保留。 |
| `UVICORN_HOST` | 面板监听地址，默认 `0.0.0.0`。 |
| `UVICORN_PORT` | 面板监听端口，默认 `8000`。 |
| `UVICORN_SSL_CERTFILE`, `UVICORN_SSL_KEYFILE` | 面板的 TLS 证书和私钥。 |
| `USERS_AUTODELETE_DAYS` | 过期用户在这些天后删除。`-1`（默认）表示关闭。 |
| `USER_AUTODELETE_INCLUDE_LIMITED_ACCOUNTS` | 自动删除时包含受限账户。 |

## 文档

这些指南在面板内也可查看（下列链接为英文版）。

- [概述](../tutorials/content/docs/_index.md)
- [安装](../tutorials/content/docs/installation.md)
- [快速开始](../tutorials/content/docs/quick-start.md)
- [管理](../tutorials/content/docs/admin/_index.md)
- [节点](../tutorials/content/docs/admin/nodes.md)
- [备份与恢复](../tutorials/content/docs/backup-restore.md)
- [安全](../tutorials/content/docs/security.md)
- [故障排查](../tutorials/content/docs/troubleshooting.md)
- [节点管理连接](../docs/node-control-transport.md)

<details>
<summary>从源码手动安装（高级）</summary>

1. 使用 [Xray-install](https://github.com/XTLS/Xray-install) 安装 Xray-core。
2. 克隆项目并构建面板和 Go 程序：

```bash
git clone https://github.com/rebeccapanel/Rebecca.git
cd Rebecca/dashboard
npm ci
VITE_BASE_API=/api/ npm run build -- --outDir=build --assetsDir=statics
cp ./build/index.html ./build/404.html
cd ..
bash scripts/build_binary.sh
```

3. 创建并编辑配置文件：`cp .env.example .env`。
4. 执行数据库迁移。不支持降级，升级现有数据库前请先查看 `./dist/rebecca-cli migrate status`：

```bash
./dist/rebecca-cli migrate up
```

5. 运行服务端。如需 systemd 服务，使用以下单元文件并按克隆位置调整路径：

```ini
[Unit]
Description=Rebecca
After=network.target

[Service]
WorkingDirectory=/opt/rebecca
EnvironmentFile=/opt/rebecca/.env
ExecStart=/opt/rebecca/dist/rebecca-server
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

然后执行 `sudo systemctl daemon-reload && sudo systemctl enable --now rebecca`。

</details>

## 参与贡献

欢迎提交 Pull Request 和 Issue。请先阅读[贡献指南](CONTRIBUTING.md)，从 `dev` 分支开发并向 `dev` 提交 PR。推送前运行：

```bash
go test ./...
cd dashboard && npm ci && npm test && npm run build
```

报告问题时，请在 [Issue](https://github.com/rebeccapanel/Rebecca/issues) 中附上版本、数据库类型、节点和 Xray 版本以及相关日志，并删除敏感信息。提问请前往 [Telegram 频道](https://t.me/rebeccapanel_rebecca)。

## 安全

请勿在公开 Issue 中报告漏洞，请使用[私密漏洞报告](https://github.com/rebeccapanel/Rebecca/security/advisories/new)。

## 捐助

如果 Rebecca 对您有帮助，欢迎支持它的开发：

- TRON (TRC20): `TGftLESDAeRncE7yMAHrTUCsixuUwPc6qp`
- ETH, BNB, MATIC (ERC20, BEP20): `0x413eb47C430a3eb0E4262f267C1AE020E0C7F84D`
- TON: `UQDNpA3SlFMorlrCJJcqQjix93ijJfhAwIxnbTwZTLiHZ0Xa`

## 许可证

以 [AGPL-3.0](../LICENSE) 许可证发布。
