---
title: "Diagnostics: checks and results"
weight: 20
description: "What each Diagnostics check examines, how severity is assigned, where Open section leads, and which problems are only recorded history."
adminOnly: true
---

The **Diagnostics** page, under **Monitoring & Logs** in the sidebar, lists the panel's and nodes' current problems by severity. The short workflow — filter, open the controlling section, fix, refresh — is in [Errors and diagnostics](../errors-and-diagnostics/); this page explains what is actually checked, what each result means, and where each row leads, so a row is not mistaken for more (or less) than it proves. Live core output for following a failure as it happens is on the [Logs](../logs/) page.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/errors">Open Diagnostics</a></p>

## There is no Run button: when checks run

Diagnostics has no test or run action. The checks run when the page loads, again automatically every 15 seconds, and immediately when you click **Refresh**. Reading them changes nothing: viewing or refreshing the page does not install services, sync or restart nodes, apply configuration, run traffic tests, execute hosted applications, call webhooks, or send Telegram messages. The only active probes are local ones — checking that enabled hosted applications' directories and entry points exist and that their local runtime listener answers, within a one-second budget for the whole application check.

Two kinds of rows are not measured at refresh time at all:

- **Node runtime rows** come from the regular node health sweep that already runs in the background (every 45 seconds). A snapshot older than two minutes is discarded instead of shown, so these rows are recent, but **Refresh** does not force a new node check.
- **Recorded failures** are read from stored error fields — a node's last message, a failed synchronization operation, a subscription's last error, and so on. A row proves that failure was recorded; after fixing the cause, the row remains until the stored error itself is cleared, which can lag behind the fix itself.

## Step 1: Read the overview band and filter

{{< panel-shot "diagnostics-overview" "Step 1: Read the overview band and filter" >}}

1. **Problems requiring attention** is the total across all levels. Failed requests from your own browser session are counted in this total and in the **Error** count, and are also shown separately as **Request failed**.
2. The band breaks the total down by **Level** — **Critical**, **Error**, and **Warning** — with each level's share of the total.
3. **Filter by severity** shows **All levels** or one level. Rows are always ordered **Critical** first, then **Error**, then **Warning**.
4. The heading above the table repeats **Problems requiring attention** with a count of the system rows currently visible; that count excludes the **Request failed** cards below the table, so it can be smaller than the band's total.
5. When nothing is visible at the chosen level, the page shows **No problems at this level.** Note that request failures are only listed under **All levels** and **Error**; filtering to **Critical** or **Warning** hides them, and the empty message can appear even while a request failure exists.

## Step 2: Read a row and open its section

{{< panel-shot "diagnostics-problems" "Step 2: Read a row and open its section" >}}

The table has five columns — on narrow screens the same fields appear as cards:

| Column | What it tells you |
| --- | --- |
| **Level** | **Critical**, **Error**, or **Warning**; see the severity rules below. |
| **Source** | The component that produced the row, such as **Node**, **Inbound**, or **Backup**. |
| **Resource** | The specific thing affected: a node, inbound tag, domain, operation, or component name. |
| **Detail** | The recorded message, shown as-is. Runtime rows prefix it with the time it was logged, in UTC. |
| **Section** | **Open section**, a link to the page that controls this resource. |

**Open section** leads to a fixed page per source:

| Source | Opens |
| --- | --- |
| **Inbound** | The inbounds tab of Hosts. |
| **Host** | The hosts tab of Hosts. |
| **Xray configuration** | Core Settings, **Advanced** tab, for the row's configuration target (master or that node). |
| **Outbound / proxy service**, **Outbound subscription** | Core Settings, **Outbounds** tab, for the row's target. |
| **Node**, **Node synchronization**, **Native node service** | Node settings. A native-service row for `xray` opens Core Settings **Advanced** instead, and one for a `haproxy…` service opens HAProxy. |
| **Server resources** | The dashboard for the master, node settings for a node. |
| **TLS certificate** | SSL certificates for the master, node settings for a node. |
| **HAProxy** | HAProxy. |
| **Hosted application / bot** | External apps. |
| **Telegram** | Settings, Telegram tab. |
| **Backup** | Settings, Telegram tab, focused on the periodic backup card. |
| **Database** | phpMyAdmin. |
| **Webhook** | Settings, Panel tab. |
| **Recent runtime warning / error** | Depends on the component in **Resource**: Telegram settings, phpMyAdmin for **Database**, node settings for **Node**, Users, Admins, and the [Logs](../logs/) page for anything else. |

## Severity: what Critical, Error, and Warning mean here

Severity is assigned by the check that produced the row, not by the wording of the message. Most rows are **Error** unless a rule below says otherwise.

- **Critical** is reserved for failures that stop service: a required database table (`users`, `nodes`, `settings`, or `xray_config`) is missing, a node's Xray runtime reports an error, or a configured runtime with inbounds is stopped. Only **Critical** rows also appear on the dashboard, on its **Critical failures** card.
- **Warning** marks pressure or a deadline rather than a failure: memory or disk at least 95% used with less than 128 MiB of memory or 256 MiB of disk free (if nothing is free, the same row becomes **Error**); a managed certificate that is **expiring**; a node service reporting a warning state; a recent runtime warning; or a hosted-application check that ran out of its time budget, where the status is unknown rather than failed.
- **Error** covers everything else: invalid saved configuration, recorded operation and delivery failures, expired or invalid certificates, unavailable application runtimes, and recent runtime errors.

A busy CPU or missing swap alone never produces a row, and a resource row states the measured pressure without claiming it caused a disconnection.

## What each source checks

| Source | Checked | Notes |
| --- | --- | --- |
| **Database** | The required tables exist; the saved Xray configuration and the diagnostic records can be read. | A missing required table is **Critical** and points at an incomplete restore or migration. Read failures are **Error**. |
| **Server resources** | Master memory and disk, and each node's memory from its health snapshot. | Only at the 95% / free-space thresholds above. |
| **Inbound** | Every inbound in every saved configuration target: duplicate tags, executable validity (port, protocol, stream network and security, protocol-specific rules), its TLS certificate/key pair and validity dates, and routing rules that send this inbound to a missing outbound. | Saved data is inspected as stored, including configurations restored directly into the database. |
| **Host** | Each host's inbound tag exists in some saved Xray configuration. | One row per missing tag. |
| **Xray configuration** | The whole saved configuration parses, and routing rules without an inbound tag reference an existing outbound (including subscription outbounds). | One row per broken target or rule. |
| **Outbound / proxy service** | Outbound TLS certificate pairs; managed Tor, Windscribe, and Psiphon outbounds use a loopback SOCKS server on a valid, unshared port, Windscribe has its proxy credentials, only one Windscribe account runs per node, and managed locations are not duplicated; the runtime state of those managed services on nodes. | Diagnostics never renames an outbound or installs a service to fix this. |
| **Node** | Nodes whose stored status is error, or whose agent status is error or degraded, with a recorded message. | Deleted, disabled, and limited nodes are excluded. |
| **Node synchronization** | Synchronization operations in failed or retrying state with a recorded error. | The 20 most recent; operations for deleted, disabled, or limited nodes are excluded. |
| **Native node service** | Each node's reported protocol/service states: error, warning, or stopped while it has inbounds. | From the health snapshot described above; disabled, limited, and deleted nodes are excluded. |
| **HAProxy** | Every enabled HAProxy configuration passes the same validation used when saving it. | Validation only; nothing is written or applied. |
| **TLS certificate** | Managed certificates that are not active: missing, invalid, not yet valid, or expired (**Error**), and expiring (**Warning** — within 30 days, or 48 hours for node IP certificates). Revoked certificates are ignored. A node's runtime certificate state also appears here. | Certificate problems inside an inbound's or outbound's stream settings appear under **Inbound** or **Outbound / proxy service**, not here. |
| **Hosted application / bot** | Enabled applications only: the application directory exists, the entry point exists (except Node.js runtimes), and the local runtime listener answers. | Static applications have no listener to probe. A timeout is **Warning** with unknown status. |
| **Outbound subscription** | Enabled subscriptions with a recorded last error. | One row per subscription, even if messages repeat. |
| **Telegram** | A recorded Telegram error, and Telegram or backup delivery enabled without a bot API token. |  |
| **Backup** | A recorded backup error, and scheduled Telegram backup enabled with no backup chat, logs chat, or admin recipient configured. | An admin recipient alone is enough; no row is raised then. |
| **Webhook** | Webhook events that are not done and carry a recorded error. | The 20 most recent. |
| **Recent runtime warning / error** | Warnings and errors the panel itself logged in the last 15 minutes, newest first, at most 50, with identical component, level, and message collapsed into one. **Resource** is the component: **Admin**, **Database**, **Node**, **Runtime**, **Telegram**, **User**, or **Webhook**. | These age out after 15 minutes and may already be resolved; they are a recent-history view, not proof of a current fault. |

Things that are switched off are mostly not checked: disabled or limited nodes, disabled HAProxy configurations, disabled outbound subscriptions, and disabled hosted applications produce no rows. An empty page therefore means "no problems found in what is enabled and recorded", not that every part of the system was actively tested.

## Request failed cards

Below the table, each failed panel request from your current browser session appears as a card with an **Error** badge, **Request failed**, the request itself (method and path), and the server's error message. The whole card is a link to the section that request belongs to — for example a failed outbound request opens Core Settings on the **Outbounds** tab, keeping the configuration target you were editing.

These cards are yours alone: they are kept in the browser, at most 20, newest first, one per method and path, and authentication failures (401) are not recorded. A card disappears when the same request later succeeds; there is no dismiss button, and reloading the page starts with none. Other admins never see your cards, and they say nothing about the server's current state beyond that one request having failed.

## Permissions

The **Diagnostics** entry is visible to admins with the **Xray** section permission and to **Sudo** and **Full access** admins, but the system-wide list itself is stricter. In the current code only **Full access** admins can load it: the page asks for the list for **Sudo** admins too, but the backend rejects that request, so a sudo admin sees an error alert and a **Request failed** card instead of the table. Admins without a global role — **Standard** and **Reseller** — never load the system list and have no **Refresh** button; they see only their own **Request failed** cards, and cached system rows from another session are not shown to them. Roles and permissions are assigned in [Admins](../admins/).

## Step 3: Work through the rows

1. Filter to **Critical** and fix those first; they are the rows that stop service and appear on the dashboard.
2. Use **Open section** and change one thing at a time, then **Refresh**.
3. Allow for lag before declaring a fix failed: the page re-checks every 15 seconds, node runtime rows follow the 45-second health sweep, recorded failures remain until their stored error is cleared, and recent runtime rows stay for their full 15 minutes even after the cause is fixed.
4. If a row returns after a fix, check the related resource as well — for example the node serving an inbound, or the outbound a routing rule points at — and cross-check the node's live output on the [Logs](../logs/) page.

{{< callout type="info" >}}
A **Recent runtime warning** or **error** row with an old timestamp inside its 15-minute window, and a recorded-failure row whose section now works, are history, not a new fault. Judge them by the timestamp and by re-running the action in their section, not by their presence alone.
{{< /callout >}}
