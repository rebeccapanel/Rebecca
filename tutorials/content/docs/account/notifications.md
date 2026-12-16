---
title: "Notifications"
weight: 2
description: "Read admin messages and automatic alerts, send messages to admins, and configure the automatic alert rules."
---

The bell in the header shows your recent notifications, with **Mark all as read** and **View all notifications** shortcuts. The **Notifications** page has three tabs: **Inbox** for every admin, **Send message** for sudo and full-access admins, and **Automatic alerts** for full-access admins only.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/notifications">Open Notifications</a></p>

## Step 1: Read and manage the inbox

{{< panel-shot "notifications-inbox" "Step 1: Read and manage the inbox" >}}

1. The **Browser notifications** card delivers panel notifications to this device as web push, even when the dashboard is closed: click **Enable notifications** to turn it on for this device, or **Turn off on this device** to stop it. If notifications are blocked in the browser, allow them in the site settings first, then reload the page. On iPhone and iPad, add the dashboard to the Home Screen first, open it from there, and then enable notifications.

2. The bar above the list shows how many are unread of the total, with a select-all checkbox. Unread messages are marked **New**, and each message shows who sent it and when. **Mark as read** on a message marks that one; **Mark all as read** marks the whole inbox.

3. To act on several messages, select them with their checkboxes: the bottom bar offers **Mark as read** and **Delete**, and **Clear** cancels the selection. There is no per-message delete button — select the one message and use the bottom bar. **Delete** and **Delete all** both ask you to confirm in the **Delete notifications** dialog, and deletion cannot be undone. Deleting removes only your own copy; other recipients keep theirs.

## Step 2: Send a message to admins

This tab is available to sudo and full-access admins only.

{{< panel-shot "notifications-send" "Step 2: Send a message to admins" >}}

1. Enter a **Title** and a **Message**.

2. Choose the **Recipients**: **All other admins**, or **Selected admins** and tick the specific admins (only active admins are listed, and you never receive your own message). **Send** stays disabled until title, message, and — for selected admins — at least one recipient are filled in.

3. Click **Send**. **Sent messages** lists your earlier messages with **Read by {{read}} of {{total}}** for each; a recipient who deletes their copy no longer counts in that total.

## Step 3: Configure automatic alerts

This tab is available to full-access admins only. Each alert is sent once when its condition starts, and again only after the condition clears and then happens again.

{{< panel-shot "notifications-alerts" "Step 3: Configure automatic alerts" >}}

1. For each rule you can turn it on or off with the **Enabled** switch and change its **Threshold**: a percentage (1–100) for traffic usage and user count, and days (1–365) for the admin account expiry warning. The node rule has no threshold. Rules marked **Always on** cannot be switched off — only their threshold and text can change.

2. Each rule's **Title** and **Message** are editable templates. The placeholders available for that rule are listed under the message field — for example `{username}`, `{percent}`, `{usage}`, and `{limit}` for traffic, `{days}` and `{expire_date}` for account expiry, and `{node}` for the node rule.

3. Click **Save** after editing each rule. **Reset to default** restores and saves the rule's default text, threshold, and on/off state immediately — there is no separate confirmation.

| Rule | Who receives it |
| --- | --- |
| Traffic usage reaches the threshold (default 80%) | The admin the rule applies to; **Always on** |
| Admin account expires soon (default 3 days) | The admin the rule applies to; **Always on** |
| Users reach the admin limit (default 90%) | The admin the rule applies to |
| Node enters an error state | Sudo and full-access admins |

Keep thresholds low enough to act on in time. A threshold set too high can warn you only after the limit has already been reached.
