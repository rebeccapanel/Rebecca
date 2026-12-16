---
title: "Troubleshooting"
weight: 7
description: "Common problems and how to fix them: the dashboard does not open, a node will not connect, a subscription link does not work, a certificate will not issue, or the panel will not start after an update."
adminOnly: true
---

Start with the two commands that answer most questions, then pick the symptom that matches what you see.

```bash
rebecca status
rebecca logs
```

`rebecca status` shows the version, the service state and the install mode. `rebecca logs` shows what the panel wrote last; press Ctrl+C to leave the log view. Inside the panel, the **Diagnostics** page lists current problems by severity and each row has an **Open section** link; see [Errors and diagnostics](../admin/errors-and-diagnostics/).

## The dashboard does not open

| What you see | Likely cause | What to do |
| --- | --- | --- |
| The page never loads at `http://SERVER_IP:8000` | The dashboard is not reachable by IP address. | Open it through a domain with an SSL certificate: `https://YOUR_DOMAIN:8000/dashboard/`. For a quick test only, use an SSH tunnel: `ssh -L 8000:localhost:8000 user@server`, then open `http://localhost:8000/dashboard/`. |
| The domain does not answer | The service is stopped, or the firewall blocks the dashboard port. | Run `rebecca status`; start it with `rebecca up` if needed. Open the dashboard port (8000 by default) in the firewall. |
| "Port already in use" at install or start | Another program uses the dashboard port. | Pick another port during install, or change `UVICORN_PORT` in `/opt/rebecca/.env` with `rebecca edit-env`, then run `rebecca restart`. |
| The script says the install mode is different | A binary install was managed with the Docker script, or the other way round. | Use the binary script for a binary install and the Docker script for a Docker install. |
| You cannot sign in | Wrong password, expired session, or two-factor code problems. | See the sign-in table in [Errors and diagnostics](../admin/errors-and-diagnostics/). If no admin exists yet, create one on the server: `rebecca cli admin create --role full_access`. |

## An SSL certificate will not issue

- Point the domain's DNS record at this server first. The certificate request fails while the domain still points elsewhere.
- Port **80** must be reachable from the internet and not used by another service, because the certificate authority checks the domain on that port.
- Run the request again after fixing DNS or the port: `rebecca ssl issue --email you@example.com --domains panel.example.com`.
- Without a domain you can request a short-lived certificate for the server's IP address (it lasts about a week and must be renewed), or a self-signed one for local use; the browser warns about a self-signed certificate.
- An imported certificate fails when the two files are incomplete, belong to different domains, or the private key does not match. See [SSL certificates](../admin/ssl-certificates/).

## A node stays on Connecting or Error

Work through the list in this order; it is the same one the panel's node guide uses.

1. **Direction.** The connection direction in the node record must match how the node was installed. The node dialog shows the active direction.
2. **Address and port** (Master to node). They must match the node's installation, and the panel server must reach the node's control port (62050 by default).
3. **Listener** (Node to master). The listener under **Settings → Nodes** must show **Listening locally**, and its advertised port must be open in the panel server's firewall, NAT or Docker port mapping.
4. **Node outbound access** (Node to master). The node must reach the panel over HTTPS.
5. **Install command.** It expires. Create a fresh one with **Replace command**.
6. **Service.** `rebecca-node` must be running on the node server; read its service log for the first connection error.
7. **Time.** Both servers need correct system time with NTP active, because certificate checks depend on it.

Use **Test saved connection** in the node dialog; it names the cause or the next check. Details: [Nodes](../admin/nodes/).

## A user says their link does not work

1. Find the user in the Users table (paste their config or subscription link into the search box) and read their **status**.
2. **Limited** means the data cap is reached: add quota or reset usage. **Expired** means the end date passed: add time. If both ran out, fix both.
3. **Disabled** that nobody did manually usually means the owning admin's limit or the per-service limit was reached. Raising that limit re-enables the users automatically.
4. A service marked **Broken** (no enabled host) gives nobody in it any config. Enable a host or fix the inbound.
5. If the client shows one dummy config named with a message, that is the [subscription placeholder](../admin/subscription-placeholders/) for an expired, limited or disabled user, not a fault.
6. Give the user a fresh link or QR code. If the old link must stop working, revoke the subscription first.

See also the [FAQ](../reference/faq/) and the [Status guide](../reference/statuses/).

## The panel will not start after an update

1. Run `rebecca status` and `rebecca logs` and read the last error.
2. Run the migrations by hand: `rebecca migrate`, then `rebecca restart`.
3. Database migrations cannot be rolled back. If the update left the database half-migrated, restore the backup you took before updating; see [Backup, restore and moving servers](../backup-restore/).
4. Check you are on the channel you meant to be on. `rebecca update` keeps the installed channel; `--dev` and `--version vX.Y.Z` change it.
5. The update and restart buttons inside the panel work only on binary installs. On Docker, update and restart with the `rebecca` command.

Always take a backup before updating: `rebecca backup`.

## Backups do not arrive in Telegram

Check that the bot is enabled with a token, the chat ID includes its minus sign for groups, the bot may send files in that chat, and read **Last error** on the Telegram card. A backup larger than 200 MB is not sent at all; switch the scope to **Database only**. More cases are in [Telegram backup](../admin/telegram-backup/).

## Still stuck

Open the **Diagnostics** page and follow the **Open section** link of the most severe problem. If a message is unclear, search for its distinctive words in [Errors and diagnostics](../admin/errors-and-diagnostics/); it lists the common messages with their causes and fixes.
