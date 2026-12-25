---
title: "Settings"
weight: 4
adminOnly: true
description: "All five Settings tabs field by field: Panel, Telegram, Subscriptions, Nodes, and Defaults for new users, admins, nodes, hosts, and services."
---

Settings controls shared panel behaviour, integrations, and the values pre-filled for new items. It has five tabs:

| Tab | What it holds | Who sees it | How it saves |
| --- | --- | --- | --- |
| **Panel** (`/settings#panel`) | License, runtime options, phpMyAdmin | Admins with the integrations section, sudo, and full_access | **Save Settings** (license and phpMyAdmin install buttons act immediately) |
| **Telegram** (`/settings#telegram`) | Admin bot, periodic backup, forum topics, notification events | Same as Panel | **Save Settings** (test message and **Send backup now** act immediately) |
| **Subscriptions** (`/settings#subscriptions`) | Global subscription values, templates, client rules, per-admin overrides | Same as Panel | **Save Settings** |
| **Nodes** (`/settings#nodes`) | Node-to-Master listener, usage recording | full_access, or sudo with the **Settings** sudo permission; the listener card itself is full_access only | **Save Settings** for usage recording; **Apply listener settings** for the listener |
| **Defaults** (`/settings#defaults`) | Pre-filled values for new users, admins, nodes, hosts, and services | full_access, or sudo with the **Settings** sudo permission | Its own **Save Settings** button at the top of the tab |

SSL certificates are not a Settings tab; they have their own page, covered in [SSL certificates](../admin/ssl-certificates/). Xray core options live on the separate Xray Settings page.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#panel">Open settings</a></p>

## Before you change anything

- Settings are shared. A change can affect other admins, generated subscriptions, usage history, or node operations.
- One **Save Settings** button in the header applies every pending change on the Panel, Telegram, Subscriptions, and Nodes tabs, including admin subscription overrides. It stays disabled until something changes, and switching between those tabs does not discard edits. Saving requires full_access or a sudo admin with the **Settings** sudo permission.
- The **Defaults** tab is the exception: it has its own **Save Settings** button, and unsaved Defaults edits are lost if you switch to another tab before saving. There is no reset button on the Defaults tab; clear the fields (or set them back to **Not set**) and save to remove a default.
- A few actions are separate and take effect immediately: **Apply listener settings** on the Nodes tab, the phpMyAdmin **Install and enable** / **Disable** buttons, the license **Save and check** / **Remove key** buttons, **Send test message**, and **Send backup now**.
- Take a current backup from the Dashboard before importing data, changing subscription templates, or running maintenance actions.
- Options marked as binary-only are unavailable on Docker installations.

## Panel tab {#panel-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#panel">Open Panel tab</a></p>

The Panel tab holds the license, runtime options, and phpMyAdmin:

{{< panel-shot "settings-panel" "Panel tab {#panel-tab}" >}}

### License

Premium features — such as the [Wallet](../admin/wallet/) and [Resellers](../admin/resellers/) — work only while a valid license key is active.

{{< panel-shot "settings-license-card" "License" >}}

| Field / action | What it does | Values / default | Effect |
| --- | --- | --- | --- |
| License status (read-only) | Shows whether a key is configured and valid, the masked key, the features it unlocks, and the expiry date with days left | A license may also never expire | Premium features lock again when the license expires or is removed |
| **License key** | Paste a new key | Empty until you type | Nothing changes until you save |
| **Save and check** | Validates and activates the key immediately, outside **Save Settings** | — | Unlocks the premium features named on the card |
| **Remove key** | Deactivates the license on this panel immediately | — | Premium features stay locked until a valid key is entered again |

### Runtime settings

| Field | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Default subscription link format** | Chooses which subscription link format is shown by default in the dashboard | `username/key`, `key only`, `key#username`, or `token`; built-in default is `key only` | Display only: all formats remain valid, and changing the default does not invalidate existing links. `username/key` is readable, `key only` hides the username, `key#username` keeps the username readable after `#` without putting it in the path, and `token` suits integrations |
| **Dashboard path** | Path the Rebecca binary serves the dashboard on | Text such as `/dashboard/`; built-in default `/dashboard/` | Update the reverse proxy and bookmarks at the same time or the dashboard may appear unavailable |
| **Do not update subscription last-used metadata** | Serves subscriptions without updating their last-used metadata (read-only mode) | On/off; built-in default off | Useful behind external caches, monitors, or probes; last-use information will no longer reflect every fetch |
| **User speed limits** | Master switch for per-user speed limits | On/off; built-in default on | When off, speed limit fields are disabled for everyone, even admins who have permission |
| **Enable API docs** | Serves the embedded OpenAPI/Swagger UI from `/docs` | On/off; built-in default off | Enable it when admins or integrations need to inspect the API; see [API Docs](../admin/api-docs/). API authentication and permissions still apply |
| **Refresh** (card button) | Reloads the runtime and panel values from the server | — | Discards unsaved edits in this card |

Usage recording switches live on the [Nodes tab](#nodes-tab), not here.

### phpMyAdmin

The phpMyAdmin section installs phpMyAdmin on the host and opens it from its dedicated panel page. It is available for MySQL and MariaDB binary installations, not for SQLite; on an unsupported installation the card warns that phpMyAdmin is available only for MySQL or MariaDB installations.

| Field / action | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Install and enable** / **Disable** | Installs and enables phpMyAdmin, or disables it; acts immediately | Disabled until installed | **Open phpMyAdmin page** and **Open external link** stay disabled until phpMyAdmin is enabled and supported |
| **Open phpMyAdmin page** | Opens phpMyAdmin inside its dedicated panel page | — | Uses the panel session; see login mode below |
| **Open external link** | Opens the phpMyAdmin endpoint directly | — | The external endpoint still requires a phpMyAdmin login, even in custom-credentials mode |
| **Path** | Route phpMyAdmin is served on | Text such as `/phpmyadmin/`; built-in default `/phpmyadmin/` | Keep the route private. Saved with **Save Settings** |
| **Login credentials** | Chooses which account the embedded page logs in with | **Login with Rebecca database account** (built-in default) or **Login with custom username password** | Custom credentials are used only for the embedded phpMyAdmin login |
| **Username** | Custom login username | Editable only in custom mode; placeholder `root` | Saved with **Save Settings** |
| **Password** | Custom login password | Editable only in custom mode | Do not expose database credentials to other admins |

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

The Telegram tab connects the admin bot, schedules backups, maps forum topics, and chooses notification events. While the bot is off, the cards below the switch are disabled with an overlay; their saved values are kept.

{{< panel-shot "settings-telegram" "Telegram tab {#telegram-tab}" >}}

### Bot connection

| Field | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Enable Telegram bot** | Turns the bot on or off without clearing the API token | On/off; built-in default on (but nothing is sent until a token and chat IDs are set) | Off stops notifications, reports, and periodic backups |
| **Bot API Token** | Token from BotFather | Text such as `123456:ABC`; empty by default | Treat it as a password. Anyone holding it controls the bot |
| **Proxy URL** | Proxy the bot uses to reach Telegram | URL such as `socks5://user:pass@host:port`; empty by default | Only needed when the panel host cannot reach Telegram directly |
| **Admin Chat IDs** | Chats that receive admin messages | Comma-separated numeric IDs; empty by default | Also the fallback destination for periodic backups |
| **Logs Chat ID** | Separate destination for log/report messages | Numeric group or channel ID (often negative, e.g. `-100123456789`); empty by default | Keeps reports out of the admin chats |
| **Logs chat is a forum** | Sends report messages into a Telegram forum topic | On/off; built-in default off | Uses the **Forum Topics** mapping below |
| **Default VLESS Flow** | Flow the bot uses when creating users | Text such as `xtls-rprx-vision`; empty by default | Applies to bot-created users only |
| **Send test message** | Verifies the token and chat IDs immediately | — | Use it before enabling notifications or scheduled backups |

### Periodic backup

Periodic backup delivery is available only on binary installations, and the card stays disabled while the bot itself is off.

| Field / action | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| Card-header switch | Enables scheduled backup delivery | On/off; built-in default off | The interval fields below are editable only while it is on |
| **Backup Chat ID** | Dedicated destination for backup files | Numeric ID; empty by default | Leave empty to use the **Admin Chat IDs** |
| **Backup chat is a forum** | Sends backup files into the configured Telegram topic (the **Backup** topic) | On/off; built-in default off | Needs a forum destination and topic mapping |
| **Backup scope** | What each backup contains | **Database only** (built-in default) or **Database + Rebecca files** | Same scopes as the Dashboard **Backup** menu |
| **Every** | Interval length | Number, minimum 1; built-in default 24 | Combined with the unit below |
| **Interval unit** | Interval unit | **Minutes**, **Hours** (built-in default), or **Days** | Default schedule is therefore every 24 hours once enabled |
| **Send backup now** | Sends one backup immediately with the selected scope | — | Quickest way to verify delivery |
| **Last sent** / **Last error** (read-only) | Time of the last successful send, and the last failure reason when one occurred | `-` until the first send | Check here first when backups stop arriving |

### Bot commands

The **Bot commands** card is currently marked **Coming Soon** and is not usable yet; do not plan workflows around bot commands.

### Forum Topics

When a logs or backup destination is a forum, each report category goes to its own topic. There are seven built-in topics: **Users**, **Admins**, **Nodes**, **Login**, **Errors**, **Auto renew**, and **Backup**.

| Field (per topic) | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Topic Title** | Name of the forum topic | Built-in titles listed above | Renaming here renames the topic the bot looks for or creates |
| **Topic ID** | Numeric ID of an existing topic | Empty by default | Leave empty to let the bot (re)create the topic; fill it to reuse a topic you made by hand |

### Notifications

**Notifications** chooses which events send a Telegram message. Every event is on by default; enable only events that require action, because sending everything to one chat makes operational alerts harder to notice.

| Group | Events (each is an on/off toggle, default on) |
| --- | --- |
| **User events** | **User created**, **User updated**, **User deleted**, **User status change**, **User usage reset** (manual), **User auto reset** (by the next plan), **Auto renew set**, **Auto renew applied**, **Subscription revoked** |
| **Admin events** | **Admin created**, **Admin updated**, **Admin deleted**, **Admin usage reset**, **Admin data limit reached**, **Admin users limit reached** |
| **Node events** | **Node created**, **Node deleted**, **Node usage reset**, **Node connected**, **Node connecting**, **Node error**, **Node disabled**, **Node limited** |
| **Login events** | **Login notifications** (administrator login attempts) |
| **Error events** | **Node error logs** (node errors reported by the system) |

The full workflows are in [Telegram bot and notifications](../admin/telegram-bot/) and [Telegram backup activation](../admin/telegram-backup/).

## Subscriptions tab {#subscriptions-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#subscriptions">Open Subscriptions tab</a></p>

Global subscription settings are defaults applied to every admin unless that admin has an override (see [Admin overrides](#admin-overrides)).

{{< panel-shot "settings-subscriptions" "Subscriptions tab {#subscriptions-tab}" >}}

### Global subscription settings

| Field | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Subscription URL prefix** | Public base domain for generated links | URL such as `https://sub.example.com`; empty by default | Leave empty for relative URLs. A wrong prefix breaks every copied link |
| **Custom templates directory** | Directory on disk used by templates whose **Use built-in default** switch is off | Path such as `/var/lib/rebecca/templates`; empty by default | Built-in defaults are served from the panel binary and never read from disk; see [Templates](#templates) |
| **Subscription profile title** | Name shown for the profile | Text; built-in default `Subscription` | Sent in the `profile-title` header and shown on subscription pages |
| **Support URL** | Support link shown to users | URL such as `https://t.me/support`; built-in default `https://t.me/` | Sent in the `support-url` header. Set it to your real support address; the built-in value points at Telegram's home page |
| **Announcement** | Short note shown in clients such as v2box and Throne | Text, max 128 characters; empty by default | Sent in the `announce` header; supports user variables. See [Announcement](#announcement) |
| **Announcement link** | Optional link opened from the announcement | URL; empty by default | Sent in the `announce-url` header |
| **Profile update interval (hours)** | How often clients should refresh the subscription | Number of hours; built-in default `12` | Sent in the `profile-update-interval` header |
| Template fields (11) | Output template per client type | Each has a file name plus a **Use built-in default** switch (on by default) | See the template table under [Templates](#templates) |
| **Subscription web push alerts** | Lets users opt into browser push alerts on subscription pages | On/off; built-in default off | Covers usage thresholds (80% / 95%), expiry warnings (24h), depletion, and expiration. Zero background work runs when disabled |
| **Subscription alias URLs** | Extra compatible route aliases for subscription links | One alias per line, e.g. `/mypath/`; empty by default | Old or alternative paths keep working alongside the standard path |
| **Subscription ports** | Extra ports added to generated subscription URLs | Ports separated by comma or space, e.g. `443, 8443`; empty by default | The parsed **Active ports** are shown under the field; invalid or duplicate ports are dropped |
| **JSON subscription format** | Xray outbound layout used in `v2ray-json` subscriptions | **New format** (default): server settings sit directly under `settings`, as current Xray cores expect. **Legacy**: the older `vnext`/`servers` layout | A rule result of `v2ray-json-flat` or `v2ray-json-legacy` overrides this choice for the matching client |
| **Subscription Rules** | Client-detection rules in order of priority | 18 built-in rules; see below | Decides which output format a client receives |

### Templates {#templates}

Rebecca ships its default templates inside the panel binary instead of installing them as files next to it. Every template field has its own **Use built-in default** switch:

| Template field | Used for | Built-in file name |
| --- | --- | --- |
| **Subscription page template** | The web page a subscription link opens | `subscription/index.html` |
| **Home page template** | The panel home page | `home/index.html` |
| **Clash subscription template** | Clash/Mihomo subscription output | `clash/default.yml` |
| **Clash settings template** | Clash settings output | `clash/settings.yml` |
| **V2Ray subscription template** | V2Ray subscription output | `v2ray/default.json` |
| **V2Ray settings template** | V2Ray settings output | `v2ray/settings.json` |
| **Happ subscription template** | Happ subscription output | `v2ray/default.json` |
| **Incy subscription template** | Incy subscription output | `v2ray/default.json` |
| **Sing-box subscription template** | Sing-box subscription output | `singbox/default.json` |
| **Sing-box settings template** | Sing-box settings output | `singbox/settings.json` |
| **Mux template** | Mux configuration output | `mux/default.json` |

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

### Subscription Rules

Rules are checked top to bottom; the first rule whose **Pattern** (a regex matched against the client) matches decides the **Result** (the output format). The built-in set has 18 rules covering Clash/Mihomo, Clash Mi, Clash/Stash, Karing, Hiddify, Sing-box (SFA/SFI/SFM/SFT), V2RayTun, Shadowrocket, NekoBox, PassWall, Throne, Outline/Shadowsocks, v2rayN, v2rayNG (versions older than 2.3 get the legacy JSON layout), Happ, Incy, and Streisand.

| Control | What it does |
| --- | --- |
| **Pattern** | Regex matched against the client's user agent |
| **Result** | One of `clash-meta`, `clash-mi`, `clash`, `karing`, `hiddify`, `sing-box`, `v2raytun`, `shadowrocket`, `nekobox`, `passwall`, `throne`, `outline`, `v2ray-json`, `v2ray-json-flat`, `v2ray-json-legacy`, `xray-json`, `happ`, `incy`, `v2ray`, `base64-links`, or `blocked` |
| **Add Rule** | Appends a rule with an empty pattern and result `v2ray`; empty-pattern rules are dropped on save |
| Arrow buttons | Move a rule up or down in priority |
| Trash button | Deletes the rule |
| **Reset to Default** | Restores the 17 built-in rules (takes effect on **Save Settings**) |

### Admin overrides {#admin-overrides}

Below the global settings, **Admin-specific overrides** assign a dedicated domain and templates to each admin. Choose the admin under **Choose admin** (search by name or domain), set only the fields that differ, and save with the global **Save Settings** button; there is no separate save button for overrides.

| Override field | Overrides | Empty means |
| --- | --- | --- |
| **Custom domain** | The domain in this admin's generated links | The global **Subscription URL prefix** |
| **Custom templates directory** | Where this admin's custom templates are read from | The global directory |
| **Profile update interval (hours)** | `profile-update-interval` for this admin's users | The global interval |
| **Subscription profile title** | `profile-title` for this admin's users | The global title |
| **Support URL** | `support-url` for this admin's users | The global support URL |
| The 11 template fields, each with **Use built-in default** | Template choice for this admin's users | The global template choice |

**Reset** at the top of the admin's card and **Use panel defaults** at the bottom both clear that admin's overrides back to the global values, again taking effect on **Save Settings**. Keep overrides the exception: common values belong in the global settings.

## Nodes tab {#nodes-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#nodes">Open Nodes tab</a></p>

The Nodes tab holds the reverse-connection listener and the usage recording switches. The tab is shown only to full_access admins and sudo admins with the **Settings** sudo permission; the listener card is full_access only.

{{< panel-shot "settings-nodes" "Nodes tab {#nodes-tab}" >}}

### Node-to-Master listener

This is where reverse nodes connect back to the panel. Rebecca uses the panel hostname, its TLS certificate, and TCP port 62443 by default. The step-by-step setup is in [Nodes](../admin/nodes/).

| Field / display | What it does | Values / built-in default |
| --- | --- | --- |
| Status (read-only) | **Listening locally**, **Disabled**, **Not configured**, or **Configuration error**, with the reason when there is one | **Listening locally** only proves the local socket is bound; check firewall, NAT, or Docker port mapping from the node's network if nodes cannot connect |
| **Advertised endpoint** (read-only) | Host and port nodes dial | Panel hostname and TCP 62443 by default |
| **Local TCP port** (read-only) | Port the panel actually listens on | 62443 by default |
| **TLS certificate** (read-only) | Certificate in use, its expiry, and renewal mode (**Automatic in Certificate Manager** or the source's own renewal settings) | The panel gateway certificate in Automatic mode |
| **Refresh** | Reloads the listener status | — |
| **Manage certificates** | Opens certificate management | See [SSL certificates](../admin/ssl-certificates/) |
| **Enable Node-to-Master** (in **Listener options**) | Allows nodes to initiate their management connection to this panel | On/off |
| **Configuration mode** | **Automatic (recommended)** derives the endpoint from the panel domain and certificate; **Custom** lets you set everything by hand | Automatic by default |
| **Primary panel domain** (Automatic) | Domain advertised to nodes | Optional; leave blank to use the detected panel hostname |
| **Master hostname or IP address** (Custom) | Host nodes dial | Must be covered by the selected certificate |
| **Select a certificate** (Custom) | TLS certificate for the listener | Choose from saved certificates |
| **Public TCP port** (Custom) | Port nodes dial from outside | 1–65535; 62443 by default |
| **Local TCP port** (Custom) | Port bound on this host, when it differs from the public port (NAT or port mapping) | 1–65535 |
| **Local bind address** (Custom) | Interface to listen on | **All interfaces** by default |
| **Apply listener settings** | Applies the listener options immediately, outside **Save Settings** | Blocked while nodes depend on the route: disabling or changing it is refused until those nodes move to a verified **Master to node** connection. If the listener is managed by environment variables, the options are not editable here |

### Node usage recording

| Field | What it does | Values / built-in default | Effect |
| --- | --- | --- | --- |
| **Record node usage** | Saves node traffic history for the Usage page | On/off; built-in default on | Off stops new node history points; existing history stays |
| **Record user usage samples** | Saves per-user, admin, and service usage samples | On/off; built-in default on | Off reduces database writes but leaves gaps in historical charts |

Leave both enabled when you need historical charts; disable only the samples you do not use if database write volume matters more than history. These switches are saved with **Save Settings**, unlike the listener's own **Apply listener settings**.

## Defaults tab {#defaults-tab}

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/settings#defaults">Open Defaults tab</a></p>

The Defaults tab sets the values pre-filled when someone creates a new user, admin, node, host, or service. Only full_access admins and sudo admins with the **Settings** sudo permission can open it. It has five cards — **New users**, **New admins**, **New nodes**, **New hosts**, and **New services** — and its own **Save Settings** button at the top; the header button is hidden on this tab.

### How defaults apply

- **New items only.** Existing users, admins, nodes, hosts, and services are never changed by editing defaults.
- **Explicit values always win.** In the dashboard the default is only a pre-filled form value you can overwrite before saving. Through the API, a default fills a field only when the request **omits** that field entirely; sending `null`, `0`, or an empty string counts as an explicit value and is not replaced.
- **Empty means unset.** Leaving a field blank, choosing **Not set**, or removing every item from a list means "no default": the built-in behaviour in the tables below applies. Numeric defaults of `0` are treated as unset for limits and durations, so a default cannot force "unlimited" or "never expires" — that is already the built-in when no default is set.
- **Hosts are form-only.** Hosts are saved as a whole list, so the API does not fill host defaults; they only pre-fill the add-host form. The other four sections apply both in the dashboard dialogs and through the API.
- **Permissions still apply.** A default an admin is not allowed to set is skipped for that admin instead of failing the creation (details per section below). Services, hosts, admins, or groups that no longer exist are dropped silently.
- **Saving and resetting.** Click the tab's **Save Settings**; it is disabled until something changes, and switching tabs first discards unsaved edits. There is no reset button: clear fields back to blank or **Not set** and save to remove defaults.

### New users

Pre-filled when an admin opens **Create user**, and applied by the API when a field is omitted.

{{< panel-shot "settings-defaults-users" "Defaults: New users" >}}

| Field | What it pre-fills | Values / built-in default when unset | Notes |
| --- | --- | --- | --- |
| **Default services by priority** | The service selected for the new user | Ordered list of services; empty means nothing is pre-selected | The first service in the list that the creating admin can access is selected; if none is accessible, no service is selected. Reorder with the arrow buttons, remove with the trash button, add with **Add a service to the priority list** |
| **Data limit** | User data limit | GB, decimals allowed; empty means unlimited | Skipped for an admin whose per-user minimum/maximum data limit would be violated |
| **Expires after** | Expiry, counted from creation | Days; empty means never expires | Ignored when the initial status is **On hold** (the on-hold duration applies instead) |
| **Initial status** | Status the user starts in | **Not set**, **Active**, or **On hold**; built-in is Active | **On hold** is skipped for admins without the create-on-hold permission. Choosing **Active** matches the built-in and changes nothing |
| **On-hold duration** | How long an on-hold user waits before the clock starts | Days; empty means no on-hold expiry | Only used with **Initial status: On hold** |
| **Usage reset** | Periodic usage-reset strategy | `no_reset`, `day`, `week`, `month`, or `year`; built-in is `no_reset` | A periodic strategy is skipped for admins without the periodic-reset permission; `no_reset` matches the built-in |
| **IP limit** | Maximum simultaneous IPs | Whole number; empty means no IP limit | Skipped for admins who cannot manage IP limits, or above their per-user IP cap |
| **Speed limit** | Per-user speed limit | Mbps, decimals allowed; empty means no speed limit | Skipped for admins who cannot manage speed limits, or above their per-user speed cap. Also has no effect while **User speed limits** is off on the Panel tab |
| **Flow** | VLESS flow | Text such as `xtls-rprx-vision`; empty by default | Skipped for admins without the set-flow permission |
| **Group** | User group | One user group; **Not set** means no group | Dropped if the group was deleted |
| **Note** | Note stored on the user | Text up to 500 characters; empty by default | — |
| **Tags** | Tags stored on the user | Comma-separated list; empty by default | At most 20 tags, each up to 64 characters; duplicates are removed |
| **Generate a username automatically** | Opens **Create user** with a random 6-character username already filled in | On/off; built-in default off | Dashboard only; the API never invents a username |

### New admins

Pre-filled in **Create admin** and applied by the API when a field is omitted.

{{< panel-shot "settings-defaults-admins" "Defaults: New admins" >}}

| Field | What it pre-fills | Values / built-in default when unset | Notes |
| --- | --- | --- | --- |
| **Role** | Role of the new admin | **Not set**, **Standard**, or **Sudo**; built-in is Standard | A **Sudo** default is skipped when the creating admin cannot grant sudo. `full_access` can never be a default |
| **Traffic limit mode** | How the admin's traffic limit is counted | **Used traffic** (built-in) or **Created traffic** | Used traffic counts what users actually consumed; created traffic counts the limits handed out |
| **Users limit** | Maximum users the admin can create | Whole number; empty means no user-count limit | — |
| **Data limit** | Admin traffic limit | GB, decimals allowed; empty means unlimited | Counted according to the traffic limit mode |
| **Expires after** | Admin expiry, counted from creation | Days; empty means never expires | — |
| **Per-service limits** | Whether limits are tracked per service | **Not set**, **On**, or **Off**; built-in is Off | Tri-state: **Not set** keeps the built-in, **Off** forces it off |
| **Show user traffic** | Whether the admin sees user traffic figures | **Not set**, **On**, or **Off**; built-in is On | — |
| **Require 2FA** | Whether the new admin must set up two-factor authentication | **Not set**, **On**, or **Off**; built-in is Off | — |
| **Services** | Services assigned to the new admin | Multi-select; empty means none assigned | Services that no longer exist are dropped. Through the API the default is also skipped when the request already sends `services` or `service_limits` |
| **Default permissions** | Permission template per role | **Standard** / **Sudo** switcher plus **Use custom permissions for this role**; off means the built-in template for the role | See below |

**Default permissions** are stored per role. Turn on **Use custom permissions for this role** to edit the full permission set for the selected role — the same editor as in **Create admin**, including the per-user caps (maximum/minimum data limit per user, maximum speed limit, maximum IP limit). The Standard editor hides the extended (sudo) sections. Turning the switch off again deletes the custom template and returns that role to the built-in permissions. A custom template that grants "can manage sudo" is skipped when the creating admin cannot grant sudo themselves. Changing the default role does not change which template is edited; set each role separately.

Two admin defaults exist in the API but have no field on this tab yet: a default **group** and default **tags** for new admins. They apply through the API and the **Create admin** dialog when set via the API, but cannot be edited here.

### New nodes

Applied by the API when a field is omitted on node creation.

{{< panel-shot "settings-defaults-nodes" "Defaults: New nodes" >}}

| Field | What it pre-fills | Values / built-in default when unset | Notes |
| --- | --- | --- | --- |
| **Port** | Node control port | 1–65535; built-in default 62050 | The port the master connects to (direct mode) |
| **API port** | Node API port | 1–65535; built-in default 62051 | — |
| **Usage coefficient** | Multiplier applied to counted node traffic | 0.01–100; built-in default 1 | `2` counts every byte twice, `0.5` counts half |
| **Data limit** | Node traffic limit | GB, decimals allowed; empty means unlimited | — |
| **Note** | Note stored on the node | Text up to 500 characters; empty by default | — |

Note: the dashboard **Add node** form currently sends its own values (62050 / 62051 / coefficient 1) instead of pre-filling these defaults, so node defaults take effect for API-created nodes that omit the fields. Check the form values before saving a dashboard-created node.

### New hosts

Pre-filled in the host form when you add a host. Hosts are saved as a whole list, so the API does not fill them, and editing or duplicating an existing host keeps that host's values.

{{< panel-shot "settings-defaults-hosts" "Defaults: New hosts" >}}

| Field | What it pre-fills | Values / built-in default when unset | Notes |
| --- | --- | --- | --- |
| **Port** | Host port | 1–65535; empty means the inbound's port | — |
| **Security** | TLS security mode | **Not set**, `inbound_default`, `none`, or `tls`; built-in is `inbound_default` | `inbound_default` follows the inbound's own security |
| **ALPN** | ALPN values offered to clients | Text such as `h2,http/1.1`; empty by default | — |
| **Fingerprint** | TLS client fingerprint | Text such as `chrome`; empty by default | — |
| **SNI** | Server name sent in the TLS handshake | Hostname; empty by default | — |
| **Host** | Host header / authority | Hostname; empty by default | — |
| **Path** | Transport path | Text such as `/`; empty by default | — |
| **Allow insecure** | Whether clients may skip certificate verification | **Not set**, **On**, or **Off**; built-in is Off | Prefer fixing the certificate over turning this on |
| **Mux** | Whether mux is enabled for the host | **Not set**, **On**, or **Off**; built-in is Off | — |

### New services

Used by **Create service** and by the API when a field is omitted.

{{< panel-shot "settings-defaults-services" "Defaults: New services" >}}

| Field | What it pre-fills | Values / built-in default when unset | Notes |
| --- | --- | --- | --- |
| **Usage coefficient** | Multiplier applied to counted service traffic | 0.01–100; built-in default 1 | `2` counts every byte twice, `0.5` counts half |
| **Hosts** | Hosts included in the new service | Multi-select; empty means none | In the dashboard, disabled hosts are filtered out; through the API the hosts are added in list order and the default is skipped when the request already sends `hosts` |
| **Admins** | Admins assigned to the new service | Multi-select; empty means none | Deleted admins are dropped |

## SSL certificates {#ssl-tab}

There is no SSL tab in Settings. Certificates are issued, imported, renewed, and served from the SSL page; see [SSL certificates](../admin/ssl-certificates/) for the full workflow.

## Suggested order for a new panel

1. Enter the license key and set the dashboard and default subscription behaviour in **Panel**.
2. Export a baseline backup from the Dashboard **Backup** menu.
3. Configure and test Telegram before enabling event notifications.
4. Set global subscription values, then add only necessary admin overrides.
5. Set **Defaults** for new users and admins so routine creation starts from your standard plan.
6. Check the Node-to-Master listener and usage recording in **Nodes**, then issue or import certificates on the SSL page and verify the generated links with the clients you support.
