---
title: "Usage"
weight: 24
description: "Read usage by service, admin, and node over time ranges, and learn how traffic is recorded, retained, and reset and how limits are enforced."
adminOnly: true
---

<span id="section-usage-page"></span>

**Usage Analytics** shows traffic trends in three tabs — **Services**, **Admins**, and **Nodes** — and the hashes `#services`, `#admins`, and `#nodes` link straight to each tab. Every chart has its own time range and filter, with its **Selected range total** above it; one chart's range does not affect the others.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/usage">Open Usage</a><a class="rb-panel-button" href="#" data-panel-route="/usage#admins">Admin usage</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/usage#nodes">Node usage</a></p>

## Step 1: Access and the recording switches

The page opens with the **Usage** section permission (`sections.usage`), which only **Sudo** and **Full access** have by default. The service and node chart data is likewise only served to those two roles in the backend; granting the section to a Standard admin or Reseller opens the page but leaves most charts empty. Each admin's own usage lives in [My Account](../my-account/).

History depends on two switches in **Settings**, on the **Nodes** tab, in the usage card (for Full access and Sudo with the settings permission):

| Switch | What it records | When off |
| --- | --- | --- |
| **Record node usage** | Each node's total traffic (uplink and downlink) for the node overview chart | The **Nodes** tab is hidden and no new node-total history is recorded |
| **Record user usage samples** | Per-user usage samples on each node; the basis of the service, admin, and per-day node charts | The **Services** and **Admins** tabs are hidden and no new user usage history is recorded |

With both off, the page only states that usage recording is disabled from Settings. Turning a switch off does not delete existing history; it only stops new samples, leaving a permanent gap for the off period. These switches do not affect current usage counting or limits — that counting always runs; only chart history stops being recorded.

## Step 2: Services tab

Pick the service at the top of the tab; all three charts show that service, each with its own range from the **24h**, **7d**, **30d**, and **90d** presets or a custom **Relative** / **Absolute** range (30 days by default). A 24-hour range makes the chart hourly; longer ranges are daily.

{{< panel-shot "usage-services" "Step 2: Service usage over time" >}}

1. **Usage over time** shows the total traffic of that service's users in the range; days without usage are filled with zero so the line stays continuous.

2. **Admin usage over time** separates the same trend for one admin of that service; pick the admin from the list. Users without an admin are grouped as **Unassigned**.

{{< panel-shot "usage-services-distribution" "Step 2: Admin usage distribution for a service" >}}

3. **Admin usage distribution** shows each admin's share of the range total as a donut plus exact amounts in the side list; admins linked to the service appear even with zero usage, so missing usage is visible.

## Step 3: Admins tab

{{< panel-shot "usage-admins" "Step 3: Admins tab — service distribution and daily admin usage" >}}

1. **Service usage distribution**: pick a service to see each admin's share of its usage in the range, as a donut and in the side list. Click an admin's name in the list to point the daily chart below at that admin.

2. **Daily usage**: pick an admin to see the trend of their users' consumption across all services and nodes, with the range total above the chart. If that admin's basis is **Created traffic**, the chart title and total switch to created-traffic wording.

3. This tab's range presets differ from the others: **7h**, **1d**, **3d**, **1w**, **1m**, and **3m**, plus a custom range; one month is the default. When the range starts and ends on the same day, the daily chart is shown hourly.

## Step 4: Nodes tab

This tab has four charts, all ranged by **Last 24 hours**, **Last 7 days**, **Last 30 days**, and **Last 90 days** or a custom range (30 days by default). The admin lists on this tab contain every admin for Sudo and Full access; another admin who reaches the tab sees only themselves.

{{< panel-shot "usage-nodes-overview" "Step 4: Node traffic overview" >}}

1. **Traffic overview** shows each node's total uplink plus downlink in the range as a donut; this is the only chart read from the nodes' own recorded totals rather than from user samples.

{{< panel-shot "usage-nodes-per-day" "Step 4: Per-day usage of one node" >}}

2. **Per day usage**: pick a node to see the daily or hourly trend of user traffic on that node and the range total.

3. **Admin usage chart**: pick an admin and a node to separate the trend of that admin's users on that node.

{{< panel-shot "usage-nodes-admin" "Step 4: One admin's usage by node" >}}

4. **Per admin usages**: pick an admin to see their range total split by node as a donut; traffic on the main server appears as **Master**.

## Step 5: How usage is recorded and retained

- Traffic is collected periodically from the nodes and the main server and added to each user's, admin's, and service's current usage; history samples are written from the same data, so charts can lag live usage by a few minutes.
- If an inbound, a service, or an admin-and-service pair has a **usage coefficient** other than 1, recorded amounts are multiplied by it and do not equal raw network bytes.
- Hourly detail in user samples is kept for **7 days** and then compacted into one daily row per user and node; daily totals and node-total history have no expiry and remain until deleted or reset. That is why hourly charts for ranges older than a week have no hourly detail.
- **Deleted users** are not erased from history: their past traffic still counts in the service, admin, and node charts even though the user no longer exists. Attribution follows the user's last service and admin; moving a user between services or admins moves their past history to the new destination too.
- Deleted-user usage also has a separate account in **Created traffic** mode: when the **Delete cap** is enabled for an admin, deleting a user adds that user's consumption to the "deleted users usage" account and subtracts it from created traffic, so deleting a heavy user cannot bypass the limit. With the cap off, or in used-traffic mode, no such account is kept.

## Step 6: Resets

| Reset | Where | What is zeroed | Chart history |
| --- | --- | --- | --- |
| Reset user usage | User actions on the Users page (needs `reset_usage`) | The user's current usage; a limited user becomes active again and the pre-reset amount is written to the reset log | History samples are kept |
| Periodic user reset | Automatic daily, weekly, monthly, or yearly schedule on the user (needs `periodic_usage_reset`) | Current usage when due; a limited user becomes active and their next plan is removed | That user's history samples are deleted |
| Next plan activation | Automatic when volume or expiry runs out, per the plan settings | Current usage is zeroed and the new plan's limit and expiry apply | That user's history samples are deleted |
| Reset admin usage | Admin row menu under [Admins](../admins/) | The admin's users usage, created traffic, and all of their service limits; the pre-reset amounts are written to the reset log | Their users' history samples are kept |
| Reset deleted-users usage | Admin row menu under [Admins](../admins/) | Only the deleted-users usage account, for the admin or one of their services | No effect on charts |
| Reset service usage | Service actions under [Services](../services/) | That service's recorded usage and its admins' per-service usage | User samples are kept |
| Reset node usage | Node actions under [Nodes](../nodes/) | The node's uplink and downlink totals | Both the node-total history and user samples on that node are deleted |
| Reset inbound usage | Inbound actions under [Inbounds](../inbounds/) | That inbound's traffic counters | User samples are kept |

After any reset, if the limit has room again, the limited or disabled state caused by the limit is lifted automatically at the next periodic check (within about half a minute).

## Step 7: Limits and the limiting lifecycle

**User:** when a user's current usage reaches their data limit, their status becomes **Limited** and connections stop; a usage reset, a higher limit, the periodic reset, or next-plan activation makes them active again. Passing the expiry date makes them **Expired**, reversed by extending the date.

**Admin on a used-traffic basis:** when the total consumption of an admin's users reaches the admin's data limit, or their expiry date passes, the admin account is disabled and all of their active and on-hold users are temporarily disabled. Resetting the admin's usage, raising the limit, or extending the date restores the account and exactly those users automatically; users already disabled for another reason are untouched.

**Admin with per-service limits:** exhausting one service's usage limit disables only that service's users while the other services keep working; when that service's limit has room again, its users return automatically.

**Admin on a created-traffic basis:** the limit covers the total volume the admin allocates to users; creating a user or raising a user's limit past it is rejected up front, and the admin account is not disabled for reaching this limit. The deleted-users cap likewise blocks deleting a user whose consumption exceeds the delete cap.

Each admin's status and limits are under [Admins](../admins/) and your own under [My Account](../my-account/); connections happening right now are in [Live connections](../live-connections/).
