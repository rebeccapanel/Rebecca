<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca" target="_blank" rel="noopener noreferrer">
    <img width="160" height="160" src="./dashboard/src/assets/logo.svg" alt="Rebecca logo">
  </a>
</p>

<h1 align="center">Rebecca</h1>

<p align="center">
  A self-hosted panel for running a proxy and VPN service, powered by <a href="https://github.com/XTLS/Xray-core">Xray</a>
</p>

<p align="center">
  <a href="https://github.com/rebeccapanel/Rebecca/actions/workflows/build.yml"><img src="https://img.shields.io/github/actions/workflow/status/rebeccapanel/Rebecca/build.yml?style=flat-square" alt="Build status"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/github/license/rebeccapanel/Rebecca?style=flat-square" alt="License"></a>
  <a href="https://t.me/rebeccapanel_rebecca"><img src="https://img.shields.io/badge/telegram-channel-blue?style=flat-square&logo=telegram" alt="Telegram channel"></a>
</p>

<p align="center">
  <a href="./README.md">English</a> /
  <a href="./docs/README-fa.md">فارسی</a> /
  <a href="./docs/README-zh-cn.md">简体中文</a> /
  <a href="./docs/README-ru.md">Русский</a>
</p>

## What is Rebecca?

Running a proxy service by hand means editing server configs for every account, tracking quotas and expiry dates yourself and repeating it on each server. Rebecca does that from one web dashboard: you define the inbounds once, group them into services, and create users with their own limits. Each user gets a single subscription link that stays current as your servers change.

The backend is written in Go, the dashboard in React.

## Features

- **Protocols:** VLESS (TLS, REALITY, Vision), VMess, Trojan, Shadowsocks, Hysteria2, MASQUE, WireGuard, AmneziaWG, OpenVPN, IKEv2, L2TP/IPsec, SSTP, AnyConnect, SSH and more. See the [inbound guide](tutorials/content/docs/admin/inbounds.md) for the full list and the limits of each.
- **Nodes:** run inbounds on many servers and manage them from one panel.
- **User limits:** data quota, expiry, periodic reset, on-hold activation, device (IP) limit and speed limit.
- **Subscriptions:** share links, QR codes, Clash, Clash Meta, sing-box, Outline and Xray/V2Ray JSON.
- **Admins:** roles and permissions, per-admin quotas, two-factor authentication and API keys.
- **Operations:** traffic statistics, diagnostics, logs, Telegram backups and notifications, webhooks, HAProxy shared ports.
- **Automation:** REST API, command-line tool and an MCP server for AI assistants.
- **Dashboard languages:** English, Persian, Russian and Chinese.

A separate Premium edition adds admin wallets, resellers, custom panel logic and automatic node installation. Everything else listed here is in this open-source edition.

## Requirements

- A Linux server with systemd and root access (amd64, 386, arm64, armv5/6/7 or s390x).
- A domain with an SSL certificate to open the dashboard from outside the server.
- SQLite, MySQL or MariaDB.

## Installation

The binary installer creates a systemd service and downloads the release for your architecture:

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/master/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install
```

For the dev channel (newest changes, less tested):

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/dev/scripts/rebecca/rebecca-binary.sh | sudo bash -s -- install --dev
```

Pipe the script into `sudo bash -s --` as shown. `sudo bash -c "$(curl ...)"` can fail with `Argument list too long`.

The installer asks which database to use. To skip the question, pass `--database sqlite`, `--database mysql` or `--database mariadb`. To add more servers, install the [Rebecca node](https://github.com/rebeccapanel/rebecca-node) on each one.

## First sign-in

The application lives in `/opt/rebecca`, its settings in `/opt/rebecca/.env` and its data in `/var/lib/rebecca`. Create a full-access admin:

```bash
rebecca cli admin create --role full_access
```

Then point a domain at the server, get a certificate and open `https://YOUR_DOMAIN:8000/dashboard/`. The dashboard is not reachable by IP address.

To test without a domain, open an SSH tunnel and visit `http://localhost:8000/dashboard/` while it is open:

```bash
ssh -L 8000:localhost:8000 user@server
```

## Usage

A working account takes five steps in the dashboard:

1. **Inbound:** choose the protocol and port the server listens on.
2. **Host:** set the address clients connect to.
3. **Service:** group hosts into a plan.
4. **User:** create an account with its data and expiry limits.
5. **Link:** give the user their subscription link or QR code.

The [quick start](tutorials/content/docs/quick-start.md) walks through each step.

Everyday commands on the server:

```bash
rebecca status
rebecca logs
rebecca restart
rebecca backup
rebecca update
rebecca ssl
rebecca --help
```

## Configuration

Settings come from `/opt/rebecca/.env` or environment variables. [`.env.example`](.env.example) lists them with their defaults. Most installs only change these:

| Variable | Description |
| --- | --- |
| `SQLALCHEMY_DATABASE_URL` | Database URL. Required. The name is kept for compatibility. |
| `UVICORN_HOST` | Address the panel listens on. Default `0.0.0.0`. |
| `UVICORN_PORT` | Port the panel listens on. Default `8000`. |
| `UVICORN_SSL_CERTFILE`, `UVICORN_SSL_KEYFILE` | TLS certificate and key for the panel. |
| `USERS_AUTODELETE_DAYS` | Delete expired users after this many days. `-1` (default) disables it. |
| `USER_AUTODELETE_INCLUDE_LIMITED_ACCOUNTS` | Also auto-delete limited accounts. |

## Documentation

The same guides are available inside the panel.

- [Overview](tutorials/content/docs/_index.md)
- [Installation](tutorials/content/docs/installation.md)
- [Quick start](tutorials/content/docs/quick-start.md)
- [Administration](tutorials/content/docs/admin/_index.md)
- [Nodes](tutorials/content/docs/admin/nodes.md)
- [Backup and restore](tutorials/content/docs/backup-restore.md)
- [Security](tutorials/content/docs/security.md)
- [Troubleshooting](tutorials/content/docs/troubleshooting.md)
- [Node management connections](docs/node-control-transport.md)

<details>
<summary>Manual install from source (advanced)</summary>

1. Install Xray-core with [Xray-install](https://github.com/XTLS/Xray-install).
2. Clone the project and build the dashboard and the Go binaries:

```bash
git clone https://github.com/rebeccapanel/Rebecca.git
cd Rebecca/dashboard
npm ci
VITE_BASE_API=/api/ npm run build -- --outDir=build --assetsDir=statics
cp ./build/index.html ./build/404.html
cd ..
bash scripts/build_binary.sh
```

3. Create the settings file and edit it: `cp .env.example .env`.
4. Run the database migrations. Downgrades are not supported, so check `./dist/rebecca-cli migrate status` before upgrading an existing database:

```bash
./dist/rebecca-cli migrate up
```

5. Run the server. For a systemd service, use this unit and adjust the paths to your clone:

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

Then run `sudo systemctl daemon-reload && sudo systemctl enable --now rebecca`.

</details>

## Contributing

Pull requests and issues are welcome. Read the [contributing guide](docs/CONTRIBUTING.md), branch from `dev` and open your pull request against `dev`. Run the checks before you push:

```bash
go test ./...
cd dashboard && npm ci && npm test && npm run build
```

For bugs, include your version, database type, node and Xray versions and the relevant logs in an [issue](https://github.com/rebeccapanel/Rebecca/issues). Remove secrets first. For questions, use the [Telegram channel](https://t.me/rebeccapanel_rebecca).

## Security

Do not report vulnerabilities in public issues. Use [private vulnerability reporting](https://github.com/rebeccapanel/Rebecca/security/advisories/new).

## Donation

If Rebecca is useful to you, you can support its development:

- TRON (TRC20): `TGftLESDAeRncE7yMAHrTUCsixuUwPc6qp`
- ETH, BNB, MATIC (ERC20, BEP20): `0x413eb47C430a3eb0E4262f267C1AE020E0C7F84D`
- TON: `UQDNpA3SlFMorlrCJJcqQjix93ijJfhAwIxnbTwZTLiHZ0Xa`

## License

Released under the [AGPL-3.0](./LICENSE) license.
