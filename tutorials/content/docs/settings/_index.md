---
title: "Settings"
weight: 4
adminOnly: true
description: "The Panel, Telegram, Subscriptions, and Nodes tabs: license, runtime options, bot and backups, subscription defaults, and node usage recording."
---

Settings controls shared panel behaviour and integrations. It has four tabs — **Panel**, **Telegram**, **Subscriptions**, and **Nodes** — but the **Nodes** tab is shown only to **full_access** admins and to **sudo** admins with the settings permission, and the Node-to-Master listener card on it is **full_access** only. Other available actions depend on your administrator permissions and installation mode. SSL certificates are not a Settings tab; they have their own page, covered in [SSL certificates](../admin/ssl-certificates/).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#panel">Open settings</a></p>

## Before you change anything

- Settings are shared. A change can affect other admins, generated subscriptions, usage history, or node operations.
- The single **Save Settings** button applies every pending change across all Settings tabs, including admin subscription overrides. It stays disabled until something changes, and switching tabs does not discard edits. A few actions are separate and take effect immediately instead: **Apply listener settings** on the Nodes tab, the phpMyAdmin **Install and enable** / **Disable** buttons, and the license **Save and check** / **Remove key** buttons.
- Take a current backup from the Dashboard before importing data, changing subscription templates, or running maintenance actions.
- Options marked as binary-only are unavailable on Docker installations.

## Panel tab {#panel-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#panel">Open Panel tab</a></p>

The Panel tab holds the license, runtime options, and phpMyAdmin:

{{< panel-shot "settings-panel" "Panel tab {#panel-tab}" >}}

### License

Premium features — such as the [Wallet](../admin/wallet/) and [Resellers](../admin/resellers/) — work only while a valid license key is active.

{{< panel-shot "settings-license-card" "License" >}}

1. The card shows the license status, the masked key with the features it unlocks, and the expiry date with the days left. A license may also never expire.

2. **License key**: paste a new key and click **Save and check** to validate and activate it.

3. **Remove key** deactivates the license on this panel; premium features lock again until a valid key is entered.

### Default subscription link format

This chooses which subscription link format is shown by default in the dashboard. All formats remain valid; changing the default does not invalidate existing links.

| Format | When to use it |
| --- | --- |
| `username/key` | A readable path that identifies the user and includes the key. |
| `key only` | A shorter path that does not expose the username. |
| `key#username` | The key in the path with the username after `#`, so the username stays readable without being part of the path. |
| `token` | A token-based link for integrations or existing client workflows. |

### Runtime settings

| Option | What it changes | Trade-off |
| --- | --- | --- |
| **Dashboard path** | Changes the path served by the Rebecca binary, such as `/dashboard/`. | Update the reverse proxy and bookmarks at the same time or the dashboard may appear unavailable. |
| **Do not update subscription last-used metadata** (subscription read-only mode) | Serves subscriptions without updating their last-used metadata. | Useful behind external caches, monitors, or probes; last-use information will no longer reflect every fetch. |
| **User speed limits** | Master switch for per-user speed limits. | When off, speed limit fields are disabled for everyone, even admins who have permission. |
| **Enable API docs** | Serves the embedded OpenAPI/Swagger UI from `/docs`. | Enable it when admins or integrations need to inspect the API; see [API Docs](../admin/api-docs/). API authentication and permissions still apply. |

Usage recording switches live on the [Nodes tab](#nodes-tab), not here.

### phpMyAdmin

The phpMyAdmin section installs phpMyAdmin on the host and opens it from its dedicated panel page. It is available for MySQL and MariaDB binary installations, not for SQLite.

1. **Install and enable** installs and enables phpMyAdmin; once it is enabled the same button becomes **Disable**. **Open phpMyAdmin page** and **Open external link** open it inside the panel or directly, and stay disabled until phpMyAdmin is enabled and supported. On an unsupported installation the card warns that phpMyAdmin is available only for MySQL or MariaDB installations.

2. **Path** sets its route, such as `/phpmyadmin/`. Keep the route private. Path and login changes are saved with **Save Settings**.

3. **Login credentials** chooses **Login with Rebecca database account** or **Login with custom username password**. **Username** and **Password** are editable only in custom mode, and custom credentials are used only for the embedded phpMyAdmin login; the external endpoint still requires a phpMyAdmin login. Do not expose database credentials to other admins.

## Dashboard maintenance and backup {#dashboard-maintenance}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/">Open Dashboard</a></p>

The panel version, **Restart panel**, **Backup**, and **Update panel** controls are in the **System overview** header on the Dashboard, not in Settings. These host-level actions require the matching admin permission and a binary installation.

### Maintenance

- **Update panel** opens the maintenance menu and lets you choose the installed channel, latest release, or dev build. Dev updates require a second click because they may contain unfinished changes or migrations.
- Keep the update progress dialog open. It shows the live process and refreshes the page automatically when the panel returns.
- **Soft Reload** reloads panel configuration without intentionally interrupting connections.
- **Restart panel** briefly makes the dashboard and API unavailable.
- Docker installations show host-level actions as unavailable; run lifecycle operations outside the dashboard.

### Backup

Rebecca exports a portable `.rbbackup` file that can be restored across SQLite, MySQL, and MariaDB installations.

| Scope | Included data |
| --- | --- |
| **Database only** | Rebecca database records. Server files are left untouched. |
| **Database + Rebecca files** | Database plus Rebecca configuration and data directories, including `/etc/rebecca` and `/var/lib/rebecca`. |

Open **Backup** beside **Restart panel**, then choose **Export backup** or **Import backup**. Export asks for the backup scope. Import does not ask for a scope: Rebecca inspects the uploaded archive, always restores its database, and restores Rebecca files only when the archive contains them. Import replaces current data, so verify the file and keep a separate known-good backup. Export and import are available only in binary mode.

## Telegram tab {#telegram-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#telegram">Open Telegram tab</a></p>

The Telegram tab connects the admin bot, schedules backups, and chooses notification events:

{{< panel-shot "settings-telegram" "Telegram tab {#telegram-tab}" >}}

1. **Enable Telegram bot** turns the bot on or off without clearing the API token. Paste the **Bot API Token** from BotFather and treat it as a password.

2. **Admin Chat IDs** lists the comma-separated numeric chat IDs that receive admin messages. **Logs Chat ID** sends logs to a different chat or channel; if that destination is a forum, enable **Logs chat is a forum** so report messages go into a forum topic, and map the topics in the **Forum Topics** card: each topic has a **Topic Title** and a **Topic ID**, and an empty topic ID lets the bot (re)create the topic.

3. **Proxy URL** is only needed when the panel host cannot reach Telegram directly. **Default VLESS Flow** sets the flow the bot uses when creating users.

4. **Send test message** verifies the token and chat IDs before you enable notifications or scheduled backups.

5. **Periodic backup** sends Rebecca backups to Telegram on a schedule. Turn on the switch in the card header, then choose the **Backup scope** (**Database only** or **Database + Rebecca files**), **Every** plus the **Interval unit** (minutes, hours, or days), and optionally a dedicated **Backup Chat ID** — leave it empty to use the admin chat IDs. Enable **Backup chat is a forum** if backup files should go into the configured Telegram topic. **Send backup now** is the quickest way to verify delivery, and the card shows **Last sent** and, when a send failed, **Last error**. Periodic backup delivery is available only on binary installations, and the Telegram cards stay disabled while the bot itself is off.

6. **Bot commands** is currently marked **Coming Soon** and is not usable yet; do not plan workflows around bot commands.

7. **Notifications** groups events into user, admin, node, login, and error events. Enable only events that require action; sending every event to one chat makes operational alerts harder to notice.

The full workflows are in [Telegram bot and notifications](../admin/telegram-bot/) and [Telegram backup activation](../admin/telegram-backup/).

## Subscriptions tab {#subscriptions-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#subscriptions">Open Subscriptions tab</a></p>

Global subscription settings are defaults applied to every admin unless that admin has an override:

{{< panel-shot "settings-subscriptions" "Subscriptions tab {#subscriptions-tab}" >}}

1. **Subscription URL prefix** is the public base domain for generated links; leave it empty for relative URLs. **Custom templates directory** is the directory on disk used by templates whose **Use built-in default** switch is off; built-in defaults are served from the panel binary and never read from disk (see [Templates](#templates)).

2. **Subscription profile title**, **Support URL**, and **Profile update interval (hours)** are sent to compatible clients in the `profile-title`, `support-url`, and `profile-update-interval` headers and shown on subscription pages. Leave **Support URL** empty to rely on the admin's Telegram instead.

3. **Announcement** is a short note (max 128 characters) shown in clients such as v2box and Throne; variables like `{USERNAME}`, `{DAYS_LEFT}`, and `{DATA_LEFT}` are supported. **Announcement link** is an optional link opened from the announcement. See [Announcement](#announcement).

4. The eleven template fields choose the output for the subscription page, home page, Clash, V2Ray, Happ, Incy, Sing-box, and Mux. Clash, V2Ray, and Sing-box each have a subscription template and a settings template. Each template can stay on **Use built-in default** or point at a file in the custom templates directory. See [Templates](#templates).

5. **Subscription web push alerts** let users opt into browser push alerts on subscription pages for usage thresholds (80% / 95%), expiry warnings (24h), depletion, and expiration. Zero background work runs when it is disabled.

6. **Subscription alias URLs** adds compatible route aliases, one per line (for example `/mypath/`). **Subscription ports** adds extra ports to generated subscription URLs, separated by comma or space; the parsed **Active ports** are shown under the field.

7. **Subscription Rules** are client-detection rules in order of priority: each rule pairs a **Pattern** (regex matched against the client) with a **Result** (client type, including the `v2ray-json` and `xray-json` results). **Add Rule** appends a rule, the arrow buttons move a rule up or down in priority, the trash button deletes it, and **Reset to Default** restores the built-in set.

### Templates {#templates}

Rebecca ships its default templates inside the panel binary instead of installing them as files next to it. Every template field has its own **Use built-in default** switch:

- Switch **on** (the default for every template): the file field is disabled, the panel serves the template from the binary, and nothing is read from disk. Every panel update brings the newest default template, including changes to the subscription page, with no manual step.
- Switch **off**: the file field becomes editable and the panel reads the named file from the **Custom templates directory**. If that file is missing, it falls back to the built-in template.
- Files already on disk are never deleted by an update. After updating from an older version every template starts on the built-in default; your directory and file names stay saved, so turning a switch off again returns to your own file.
- A custom template is not updated automatically. When a new release changes a default template, compare your copy with it.
- An admin override can set its own switch and file names; an admin without an override inherits the global choice.

To use a custom template, set **Custom templates directory** to a directory on the server, turn that template's switch off, enter the file name, and click **Save Settings**.

### Announcement {#announcement}

Some clients (v2box, Throne, and others) show a short note that arrives with the subscription, sent as the `announce` and `announce-url` headers.

1. Enter the text in **Announcement** (up to 128 characters). **Announcement link** is an optional URL the client can open from the note.
2. Click **Save Settings**. Clients receive it on their next subscription update.
3. Leave a field empty to omit its header; leave both empty to send nothing.

The text and link can use user variables such as `{USERNAME}`, `{DAYS_LEFT}`, `{DATA_LEFT}`, `{DATA_USAGE}`, `{DATA_LIMIT}`, `{EXPIRE_DATE}`, `{JALALI_EXPIRE_DATE}`, `{TIME_LEFT}`, `{STATUS_TEXT}`, and `{REMAINING_DATA}`. Unknown variables are sent as written. Whether and how the note appears depends on the client.

### Admin overrides

Below the global settings, **Admin-specific overrides** assign a dedicated domain and templates to each admin. Choose the admin under **Choose admin** (search by name or domain), set only the fields that differ — **Custom domain**, **Custom templates directory**, **Profile update interval (hours)**, **Subscription profile title**, **Support URL**, and the template fields with their **Use built-in default** switches — and save with the global **Save Settings** button; there is no separate save button for overrides. Empty fields inherit the panel defaults. **Reset** at the top of the admin's card and **Use panel defaults** at the bottom both clear that admin's overrides back to the global values, again taking effect on **Save Settings**. Keep overrides the exception: common values belong in the global settings.

## Nodes tab {#nodes-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#nodes">Open Nodes tab</a></p>

The Nodes tab holds the reverse-connection listener and the usage recording switches:

{{< panel-shot "settings-nodes" "Nodes tab {#nodes-tab}" >}}

1. **Node-to-Master listener** (full_access only) is where reverse nodes connect back to the panel. Rebecca uses the panel hostname, its TLS certificate, and TCP port 62443 by default. The card shows whether it is **Listening locally**, **Disabled**, **Not configured**, or in **Configuration error**, plus the **Advertised endpoint** nodes dial, the **Local TCP port**, and the TLS certificate with its expiry and renewal mode. **Refresh** reloads the status and **Manage certificates** opens certificate management. **Listener options** holds **Enable Node-to-Master**, the **Configuration mode** (**Automatic (recommended)** with an optional **Primary panel domain**, or **Custom** with host/IP, certificate, public and local TCP ports, and bind address), and **Apply listener settings**; the step-by-step setup is in [Nodes](../admin/nodes/). If the listener is managed by environment variables, the options are not editable here, and while nodes depend on the route, disabling or changing it is blocked until they move to a verified **Master to node** connection.

2. If nodes cannot connect, check the advertised TCP port in your firewall, NAT, or Docker port mapping from the node's network. **Listening locally** only proves the local socket is bound. Creating nodes and choosing direct or reverse mode is covered in [Nodes](../admin/nodes/).

3. **Node usage recording**: **Record node usage** saves node traffic history for the Usage page, and **Record user usage samples** saves per-user, admin, and service usage samples. Leave both enabled when you need historical charts; disable only the samples you do not use if database write volume matters more than history. These switches are saved with **Save Settings**, unlike the listener's own **Apply listener settings**.

## SSL certificates {#ssl-tab}

There is no SSL tab in Settings. Certificates are issued, imported, renewed, and served from the SSL page; see [SSL certificates](../admin/ssl-certificates/) for the full workflow.

## Suggested order for a new panel

1. Enter the license key and set the dashboard and default subscription behaviour in **Panel**.
2. Export a baseline backup from the Dashboard **Backup** menu.
3. Configure and test Telegram before enabling event notifications.
4. Set global subscription values, then add only necessary admin overrides.
5. Check the Node-to-Master listener and usage recording in **Nodes**, then issue or import certificates on the SSL page and verify the generated links with the clients you support.
