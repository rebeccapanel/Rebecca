---
title: "Dashboard"
weight: 1
description: "Read the home dashboard: system overview, resource cards, bandwidth, uptime, panel usage, users and admins overviews, history charts, critical failures, and the update, backup, and restart controls."
---

The **Dashboard** is the panel home page and the first page after sign-in. It is read-only monitoring plus three header controls (**Update panel**, **Backup**, **Restart panel**) for the admins allowed to use them; nothing here edits users, hosts, or services. Every signed-in admin sees the system, bandwidth, uptime, panel-usage, and users cards. The **Critical failures** band, the **All Users / My Users** switch, the **Master / Nodes** bandwidth switch, and the **Admin overview** card appear only for `sudo` and `full_access` admins, and the header controls need their own permissions (see [Who sees what](#who-sees-what)).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/">Open dashboard</a></p>

{{< panel-shot "gaps-dash-overview" "Dashboard system overview, resource cards, bandwidth, and uptime" >}}

## Header: status, version, and controls

The header shows **System overview**, a status dot with **Running**, **Stopped**, or **Error**, the operating system, and the panel version. **Running** means at least one connected node reports an Xray version; **Error** means a critical diagnostic points at a node or its Xray service, even if another node is still running. The version shown is the installed build tag when the panel can read it, otherwise the version reported by the system endpoint (`dev` on a dev build).

| Control | Who sees it | What it does |
| --- | --- | --- |
| **Update panel** (or **Update available**) | `full_access`, or `sudo` with the maintenance permission | Opens **Maintenance status**: current **Panel image**/version and channel, an update notice or update-check error, **Update channel** (**Current installed channel**, **Latest release**, **Dev build**), **Build version** (a specific build, or **Use selected channel latest**), **Refresh** to re-check, **Soft Reload**, and **Update panel**. Both actions ask for confirmation first. |
| **Backup** | `full_access`, or `sudo` with the backups permission | Opens the backup dialog with **Export backup** and **Import backup** tabs (below). |
| **Restart panel** | `full_access`, or `sudo` with the maintenance permission | Asks for confirmation, then restarts the panel; the page is unavailable for a few seconds and reloads itself when the API answers again. |

Update, soft reload, and restart only work on a **binary** install. On a Docker install the maintenance dialog says the panel is running in Docker mode and these buttons stay disabled; update or restart the container instead. Choosing **Dev build** shows a warning that dev builds are not stable, and switching builds warns that it can affect the database and users, so take a backup first. While an update runs, a progress dialog shows the phase (queued, downloading, installing, migrating, restarting, completed or failed), **Live operation logs** with **Copy logs**, and a **Refresh** button; the page also refreshes itself after the restart.

**Backup** has two tabs:

| Tab | Fields and actions |
| --- | --- |
| **Export backup** | **Backup scope**: **Database only** (Rebecca data only) or **Database + Rebecca files** (also configuration and data directories). **Download backup** prepares the archive and downloads a `.rbbackup` file, showing prepare/download/done progress. |
| **Import backup** | Drop or select a `.rbbackup` file (split backups: select all parts together; the dialog reports missing or mismatched parts). The backup type is detected automatically; **Restore backup** always replaces the database and also restores Rebecca files when the backup contains them. Progress shows upload, restore, and done, and the result reports restored tables and rows, with warnings if any. |


## Critical failures

For `sudo` and `full_access` admins, a red **Critical failures** band appears above the overview when a service-stopping problem exists; it is absent when everything is healthy. Each entry shows its severity, source (node, node service, HAProxy, certificate, database, external app, and so on), resource name and target, the error message, and **Open section**, which jumps to the page that fixes it (nodes, Xray settings, HAProxy, SSL, external apps, phpMyAdmin, settings). Only critical failures appear here; warnings and lesser errors live on the [Diagnostics](../admin/diagnostics/) page. The band refreshes every 15 seconds.

## Resource cards

Four cards describe the **master server** (the machine running the panel), not the nodes:

| Card | Value shown | Footer |
| --- | --- | --- |
| **CPU usage** | Current CPU percent, core count, and **Load average** (1, 5, and 15 minutes) when available | **Avg** and **Peak** over the recorded history, plus **View history** |
| **Memory usage** | Used memory of total memory, with a usage bar | **Avg**, **Peak**, **View history** |
| **Swap usage** | Used swap of total swap | **Avg** and **Peak** (no history chart) |
| **Disk usage** | Used disk of total disk | **Free** space and **Avg** (no history chart) |

The bar and value turn warning or critical colors as usage climbs. Averages and peaks are computed over the history the panel has recorded since it started (one sample every 30 seconds, at most 600 samples, so about five hours); after a panel restart the history starts empty and the averages cover only the time since then.

## Bandwidth speed and uptime

**Bandwidth speed** shows live **Incoming speed** and **Outgoing speed**. `sudo` and `full_access` admins get a **Master / Nodes** switch: **Master** is the panel server's own network traffic, **Nodes** is the combined live speed reported by the connected nodes (the default for privileged admins). Standard admins always see the master figures. **View history** opens the network history chart for the selected scope.

**Uptime** shows **System uptime** (since the master server booted) and **Panel uptime** (since the panel process started), each as days, hours, minutes, and seconds. A short panel uptime after an update or restart is expected; a short system uptime means the server itself rebooted.

## Panel usage

**Panel Usage Stats** separates the panel process from the whole server: **Panel CPU Usage** (percent, thread count, **Avg**, **Peak**) and **Panel Memory Usage** (panel memory of total server memory, **Avg**, **Peak**). **View history** opens both series in one chart. High server CPU with low panel CPU means something else on the master is busy; high panel CPU or memory points at the panel itself.

## History charts

**View history** on the CPU, memory, bandwidth, and panel cards opens a chart dialog titled, for example, **CPU usage history**:

1. Range buttons **2 minutes**, **10 minutes**, **30 minutes**, **1 hour**, **3 hours**, and **5 hours** select how much recorded history to draw; ranges longer than the recorded history are disabled, and the chart opens on **2 minutes**.
2. The network chart has two series, **Incoming traffic** and **Outgoing traffic**, and repeats the **Master / Nodes** switch for privileged admins; the panel chart has **Panel CPU Usage** and **Panel Memory Usage** series.
3. Hovering (or tapping) a point shows the time and each series value; percent charts scale to the data instead of always 0–100.
4. With too few samples the dialog shows **No data**; wait for the panel to record more history.


## Users overview

The **Users overview** card counts users by status. `sudo` and `full_access` admins switch between **All Users** (every admin's users) and **My Users** (only their own); standard admins see only their own counts, with no switch.

| Row | Meaning |
| --- | --- |
| **Total** | All non-deleted users in scope |
| **Active** | Users who can connect, with their share of the total |
| **Online** | Users connected right now, with their share and the combined live upload/download speed when it is non-zero |
| **On Hold** | Created users whose validity starts on first connection |
| **Limited** | Users who reached their data limit |
| **Expired** | Users whose expiry date passed |

Disabled users are not listed on this card; see them on the [Users](../users/) page. The **My Users** view (and the only view for standard admins) adds **Current user usage**, the summed used traffic of the listed own users, and **Reset data** when usage resets have been recorded for the admin. Counts refresh every 15 seconds for the own-users view and with the live stream for the all-users view; a user who just connected can take a few seconds to appear as online.

{{< panel-shot "gaps-dash-users-admins" "Users overview and Admin overview cards" >}}

## Admin overview

For `sudo` and `full_access` admins only, **Admin overview** counts **Total admins**, **Full-access admins**, **Sudo admins**, and **Standard admins** (deleted admins excluded), plus **Top admin**: the admin with the highest effective usage and that usage. Use it as a sanity check after creating or deleting admins; manage admins themselves under [Admins](../admin/admins/).

## Who sees what

| Element | Standard admin | `sudo` | `full_access` |
| --- | --- | --- | --- |
| System overview, resource, bandwidth (master), uptime, panel-usage cards | Yes | Yes | Yes |
| **Nodes** bandwidth scope, **All Users** tab, **Admin overview**, **Critical failures** | No | Yes | Yes |
| **Update panel**, **Soft Reload**, **Restart panel** | No | Only with the maintenance permission | Yes |
| **Backup** export/import | No | Only with the backups permission | Yes |

Reseller admins follow the standard-admin column for this page. Hiding a control here does not grant or remove the underlying permission; the server enforces the same rules on the API.

## Data sources and refresh

- System, resource, bandwidth, uptime, panel, all-users, and admin figures come from the panel's system endpoint and then update over a live stream about every 3 seconds while the tab is visible; if the stream drops it reconnects automatically, and a hidden tab pauses updates until it is shown again.
- **My Users** counts come from the users list filtered to your account and refresh every 15 seconds.
- **Critical failures** refresh every 15 seconds.
- Maintenance/update information is cached for about 5 minutes; use **Refresh** in the maintenance dialog to re-check for an update immediately.
- History charts use the in-memory samples described above; they are not stored in the database and reset when the panel restarts.

{{< callout type="info" >}}
If the dashboard looks stale, check that the tab is visible and the connection is up before restarting anything: the live stream pauses in hidden tabs and resumes on return. For node-by-node health, host checks, and live connections, use [Monitoring](../admin/monitoring/) and [Live connections](../admin/live-connections/) instead of this page.
{{< /callout >}}
