---
title: "Diagnostics"
weight: 9
description: "Read the panel's and nodes' current problems by severity, and open the section that controls each one."
adminOnly: true
---

The **Diagnostics** page lists the current problems of the panel and its nodes with their severity levels. Check it first when something stops working; it is more complete than the dashboard, which shows only critical, service-stopping failures on its critical-failures card.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/errors">Open Diagnostics</a></p>

## Step 1: Read the problems

{{< panel-shot "errors-diagnostics" "Step 1: Read the problems" >}}

1. The band at the top counts the **Problems requiring attention**, the failed requests (**Request failed**), and the problems at each severity level.
2. Use **Filter by severity** to show all levels or just one.
3. The problems table has five columns: **Level**, **Source**, **Resource**, **Detail**, and **Section**.
4. **Open section** next to a problem goes directly to the page that controls it.

The page refetches automatically; click **Refresh** to load the current state immediately. In practice the system diagnostics section only loads for **Full access** admins; a Sudo admin sees the page but the data does not load. The full check catalogue is in [Diagnostics: checks and results](../diagnostics/).

## Severity levels

| Level | Meaning |
| --- | --- |
| **Critical** | A failure that stops a service; it also appears on the dashboard. |
| **Error** | A failed operation or broken component that needs action. |
| **Warning** | A condition that can cause a problem later. |

## Sources

The **Source** column names the component a problem comes from:

- **Inbound** and **Host**: for example, a host pointing to an inbound that is missing from the saved Xray configuration.
- **Xray configuration** and **Outbound / proxy service**: configuration and proxy-service failures.
- **Node**, **Node synchronization**, and **Native node service**: node connectivity, pending operations, and services running on a node.
- **Server resources**: problems with the server's resources.
- **TLS certificate**: certificates that are expired or misconfigured; see [SSL certificates](../ssl-certificates/).
- **HAProxy**, **Hosted application / bot**, **Outbound subscription**, **Telegram**, **Backup**, **Webhook**, and **Database**: each component's own failures.
- **Recent runtime warning** and **Recent runtime error**: system messages from the last 15 minutes.

Failed requests from your current browser session are also listed here; they come from the panel's own requests, not from the system.

## Step 2: Work through the problems

1. Filter to **Critical** first and fix those before anything else.
2. Use **Open section** to go to the page that controls the problem.
3. Change one thing at a time, then **Refresh** to confirm the problem is gone.

{{< callout type="info" >}}
A problem that returns after a fix often has a second cause; check related resources, such as the node that serves the inbound, and refresh again.
{{< /callout >}}
