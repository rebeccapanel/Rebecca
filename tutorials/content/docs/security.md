---
title: "Security and hardening"
weight: 9
description: "Protect the panel: two-factor authentication, API keys, sudo permission areas, login sessions, backups, node ports and a short checklist."
adminOnly: true
---

Most of the security of a Rebecca panel comes from a few settings you control: who has which role, whether two-factor authentication is on, how API keys are handed out, and what is reachable from the internet. This page gathers them in one place and links to the full guides.

## Give the least access that works

- Use the lowest role that does the job. **Standard** admins see only their own users; **Sudo** admins are global but can be narrowed; **Full access** bypasses every key and should belong to as few people as possible. Compare roles in [Admin roles](../admin/roles/).
- A full-access admin can only be created on the server (`rebecca cli admin create --role full_access`) or by another full-access admin.
- Treat the permissions marked ⚠️ in [Admins](../admin/admins/) as sensitive, for example creating admins, managing admin 2FA, managing API keys and host access.
- Deleting users needs the **Delete** user permission. That includes the bulk clean-up of expired and limited users, which marks them as deleted.
- Set limits (data, expiry, users, per-service) on admins who resell or share the panel, so a mistake or a leaked account has a ceiling.

## Narrow what a sudo admin can do

Every sudo gets all areas by default. Turn off the ones they do not need under **Sudo access**:

| Area | Controls |
| --- | --- |
| `sudo.nodes` | Creating, editing and deleting nodes |
| `sudo.xray` | The Xray configuration and inbounds |
| `sudo.settings` | Panel settings, including subscription and Telegram settings |
| `sudo.backups` | Creating, downloading and restoring backups |
| `sudo.maintenance` | Panel and system maintenance |

Backups contain every secret of the panel, so keep `sudo.backups` for people you would trust with the server. The **Defaults** tab and its permission templates are visible only to full access and to sudo admins with `sudo.settings`.

## Turn on two-factor authentication

1. Open **My Account → Security** and click **Enable 2FA**.
2. Scan the QR code with an authenticator app (Google Authenticator, Aegis and similar), or type the secret by hand.
3. Enter the 6-digit code and confirm. 2FA is not active until you confirm.

You can make 2FA mandatory for an admin with **Require two-factor authentication** in the admin dialog. Setting up or removing another admin's 2FA needs `manage_2fa`; the setup key is shown only once, so hand it over through a secure channel. Removing someone else's 2FA opens the way into their account, so grant `manage_2fa` rarely. Both phone and server clocks must be accurate for codes to work. See [My Account](../admin/my-account/).

## Handle API keys like passwords

- An API key (`rk_…`) acts as that admin with their role, permissions, service scope and limits. Create one key per integration, so you can revoke one without breaking the rest.
- An API key **bypasses two-factor authentication**. Only grant `self_api_keys` to admins who need it, and choose a short lifetime (1, 3, 6 or 12 months) rather than forever.
- Send keys only in the `Authorization: Bearer` header over HTTPS. Never put them in a URL, a shared chat or a Git repository.
- Revoke a key the moment it may have leaked. Changing an admin's password does **not** revoke their API keys.

Examples and details are in [API documentation](../admin/api-docs/) and [API recipes](../admin/api-recipes/).

## Watch login sessions

- After a leaked password or a lost device, close the admin's sessions from the **Sessions and 2FA** dialog (needs `manage_sessions`).
- Changing your own password closes all your sessions.
- A session younger than 24 hours cannot change the password or close other sessions while another active session exists. This stops a fresh, unknown sign-in from locking the owner out.

## Protect the server

- Use HTTPS with a real certificate for the dashboard; see [SSL certificates](../admin/ssl-certificates/).
- Restrict the node control port (62050 by default) in the firewall to the panel server's IP. For nodes without a public IP use the reverse direction, which needs no open port on the node.
- Keep the clocks of the panel and nodes synchronised with NTP, because certificate checks depend on time.
- Keep database ports private: MySQL and MariaDB installed by the script listen only on `127.0.0.1`.
- Turn on the AI access (MCP) feature only if you need it, and pick the categories carefully; **Panel settings**, **Backups** and **External apps** can expose secrets or run code. See [AI access (MCP)](../admin/mcp/).
- Keep the panel updated, and take a backup first: [Backup, restore and moving servers](../backup-restore/).

## Keep an audit trail

**Recent Actions** records administrator changes with before and after values and lets you roll a change back while nothing newer touched the same resources. Check it after you hand an account to someone new, and when something changed unexpectedly. See [Recent Actions](../admin/recent-actions/).

## Checklist

1. Every admin uses the lowest role that works; few have full access.
2. 2FA is enabled for every full-access and sudo admin.
3. Each API key has an owner, a purpose and an expiry.
4. Sudo admins have only the areas they need.
5. Backups are taken, stored away from the server, and a restore has been tested.
6. Only the ports you need are open; the node control port is limited to the panel IP.
7. The panel and nodes are on a current release.
