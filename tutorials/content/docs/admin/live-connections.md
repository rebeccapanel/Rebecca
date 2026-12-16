---
title: "Live connections"
weight: 21
description: "See which users are connected right now, from which IPs, nodes, and protocols, and open one user's connection details."
adminOnly: true
---

The **Live connections** page, under **Monitoring & Logs** in the sidebar, lists the users who were active in the last five minutes across all protocols: Xray, OpenVPN, WireGuard, L2TP/IPsec, IKEv2, and Cisco AnyConnect. Check it before you change a user, a host, or a node that seems to be in use, or when you need to know which IP address or operator a user is connecting from.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/access-insights">Open Live Connections</a></p>

The page is read-only: there is no disconnect or kill button here. It only reports connections; ending a user's access is done from the user's own settings, not from this page.

## Step 1: Read the overview band

{{< panel-shot "monitoring-live-connections" "Step 1: Live connections overview and table" >}}

1. **Online users** is the total number of users seen in the last five minutes in your scope. The **Connections** count under it adds up the connection records of the users currently listed after searching and filtering.
2. **Unique IPs** counts the distinct source IP addresses of the listed users, and **Active nodes** counts the distinct nodes they connected through.
3. **Protocols** shows how the listed connection records split by protocol, largest first; protocols past the first four are grouped as **Other**.
4. **data usage** adds up the recorded usage of the listed users — their total used traffic, not only the traffic of the current connections — and **Online sessions** under it counts the listed users.

Only **Online users** is a scope-wide total. Every other number in the band follows the current search and filters, so it changes as you narrow the list.

## Step 2: Search, filter, sort, and refresh

1. Type in **Search user, IP, node, or protocol** to search by username, source IP, node name, or protocol. The search runs as you type.
2. The **Aa** button (**Match case**) makes the search case-sensitive, and the underlined **ab** button (**Match whole word**) matches whole words only. Both are off by default.
3. **All protocols** limits the list to users with a connection on one protocol, and **All nodes** limits it to users seen on one node. Both lists are built from the users currently loaded, so a protocol or node with nobody online does not appear.
4. The sort button next to the search box opens **Sort by**: pick **User**, **IPs**, **Protocols**, or **Last seen**, then a direction such as **A → Z** or **Newest**. Choosing the same direction again, or **Clear sort**, removes the sorting.
5. The refresh button reloads the list immediately. The arrow beside it opens **Auto refresh**: choose **Auto refresh off** (the default) or **Every 3 seconds**, **Every 5 seconds**, **Every 10 seconds**, or **Every 30 seconds**. Auto refresh only runs while the tab is visible and the browser is online.
6. The table shows 30 users per page. When there are more, **Previous** and **Next** move between pages, with the current page shown as, for example, `1 / 3`.

Changing the search or a filter returns you to the first page.

## Step 3: Read the table

Each row is one user, grouped across all their nodes and protocols:

| Column | What it shows |
| --- | --- |
| **User** | The username, with **Connections**: the number of connection records counted for this user in the five-minute window. |
| **IPs** | Up to three source IP addresses, each with the node it was seen on underneath and the operator (ISP) badge for that address when it is known. `+2` means two more addresses are hidden; open **Details** to see them all. |
| **Protocols** | One badge per protocol with its record count, such as `Xray · 6` or `WireGuard · 1`. |
| **Last seen** | The most recent time this user was seen, as `YYYY-MM-DD HH:mm:ss`. |
| **Details** | Opens the user's connection details (Step 4). |

A "connection" here is a counted record, not necessarily one TCP connection: for Xray, each distinct user/IP/node combination seen in the window counts once; for the VPN protocols, each active session counts once. A user behind several IPs, or connected to several nodes, therefore shows a higher count than a user on one device.

## Step 4: Open a user's details

{{< panel-shot "live-connections-details" "Step 4: user connection details" >}}

Click **Details** on a row. The dialog is titled **Details** with the username, and the user's service name underneath:

1. **Status** shows the user's account status, such as **Active**, **Disabled**, **Expired**, or **Limited**.
2. **Service** shows the service the user belongs to.
3. **Connections** repeats the record count from the table.
4. **Expire** shows the account expiry date, or **No expiry set**.
5. **data usage** shows used traffic against the data limit (or **Unlimited**) with a progress bar, and **Remaining** under it. The bar turns red at 90% of the limit or more.
6. **IPs** lists every source address for this user with its node and operator badge; the number badge next to the heading is the address count.

Close the dialog to return to the list; nothing in it can be edited.

## Where the data comes from

Nodes report the online IPs they see together with their usage collection, and the VPN protocols report session start, activity, and end events; the panel groups those reports per user. A user stays on the page while their last report is inside the five-minute window, so someone who just disconnected can remain listed for a few minutes, and a user on a node that stopped reporting disappears once the window passes. At most 500 users are loaded at a time; search to find a specific user beyond that.

If nobody was seen in the window, the table shows **No recent connections found.** If the data cannot be loaded, the page shows **Failed to load access insights** or the server's error message; use the refresh button to try again.

## Who can see this page

The page requires the **Xray** section permission. Full-access admins always have it, and sudo admins have it unless it was removed from their permissions; a standard or reseller admin sees the page only if the Xray section was granted to them, and then only their own users are listed. Full-access and sudo admins see every user. Without the permission the sidebar entry is hidden, and opening the page directly shows **You do not have access to Xray insights.**
