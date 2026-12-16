---
title: "Usage, live connections, and recent actions"
weight: 11
description: "Read usage by service, admin, and node, see users' live connections, and roll back recent administrator changes."
adminOnly: true
---

Three pages show how the panel is used and what changed recently: **Usage**, **Live Connections**, and **Recent Actions**.

## Step 1: Usage

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/usage">Open Usage</a></p>

{{< panel-shot "monitoring-usage-services" "Step 1: Usage" >}}

1. The page opens on the **Services** tab by default; switch to **Admins** or **Nodes** to see each group's traffic separately.
2. Choose the chart range: **24h**, **7d**, **30d**, or **90d**.
3. **Selected range total** adds up the traffic in the chosen period, and the **Usage over time** chart shows the trend across it.
4. The distribution charts show each service's or admin's share of the total, so the heaviest consumers stand out.

Usage depends on recording: node usage recording is switched on the **Nodes** tab in [Settings](../../settings/) (full-access admins, and sudo admins with the Settings permission). If recording is turned off there, the page says so and no new history is recorded.

## Step 2: Live connections

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/access-insights">Open Live Connections</a></p>

This page lists active users across all protocols (Xray, OpenVPN, WireGuard, L2TP, IKEv2, and Cisco AnyConnect). Check it before you change a user or a host that seems to be in use.

{{< panel-shot "monitoring-live-connections" "Step 2: Live connections" >}}

1. The band at the top summarizes the state: **Online users**, connection and online-session counts, **Unique IPs**, **Active nodes**, and the protocols in use (**Protocols**).
2. Narrow the list with search by user, IP, node, or protocol, and the **All protocols** and **All nodes** filters.
3. The table shows each user's IP and node, their protocols, and when they were **Last seen**.
4. Click **Details** to see that user's connection details.

## Step 3: Recent actions

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/recent-actions">Open Recent Actions</a></p>

This page records administrator changes, so you can see who changed what and when, and undo a change when needed.

{{< panel-shot "monitoring-recent-actions" "Step 3: Recent actions" >}}

1. The band at the top counts the actions, the filtered results, and the rollback statuses (such as **Rollback available** and **Conflict**).
2. Find an action with search and the action, resource, and status filters; **Refresh** reloads the list.
3. Each row shows the action type, the affected resource, the rollback status, and the **Actor**.
4. **Details** opens the change preview with **Before** and **After** values and the changed paths.
5. **Rollback** restores the state from before the action; it is available only when the action can be rolled back.

Each action has one of these statuses:

| Status | Meaning |
| --- | --- |
| **Rollback available** | The earlier state can be restored now. |
| **Rolled back** | The action was already undone. |
| **Expired** | The rollback snapshot is too old; only its metadata remains. |
| **Conflict** | A newer change touched the same resources, so the rollback is stopped. |
| **History only** | The action is kept for history and cannot be rolled back. |

{{< callout type="warning" >}}
Review the change preview and the changed paths in **Details** before you roll back. A conflict stops the rollback instead of overwriting the newer change.
{{< /callout >}}

Recording of recent actions is always on and has no off switch. Full guides to all four **Monitoring & Logs** pages: [Logs](../logs/), [Diagnostics](../diagnostics/), [Live connections](../live-connections/), and [Recent actions](../recent-actions/).
