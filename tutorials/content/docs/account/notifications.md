---
title: "Notifications"
weight: 1
description: "Read admin messages and automatic alerts, send messages to admins, and configure the automatic alert rules."
---

The **Notifications** page is the panel's internal inbox: messages other admins send you and automatic alerts about your account or the state of nodes collect there. Each notification can also arrive as a browser notification (web push) on devices where you enabled it. These messages are not sent to Telegram; operational Telegram alerts (user, admin, node, and login events) are configured separately in the **Notifications** card on the **Telegram** settings tab and are covered in [Telegram bot and notifications](../../admin/telegram-bot/).

Which tabs you see depends on your role:

| Tab | Who sees it |
| --- | --- |
| **Inbox** | Every admin |
| **Send message** | Sudo and full-access admins |
| **Automatic alerts** | Full-access admins only |

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/notifications">Open Notifications</a></p>

## Step 1: See notifications from the header bell

{{< panel-shot "notifications-bell" "the header bell popover with the recent notifications list" >}}

1. The bell in the header shows a dot when you have unread messages. Click it to see the six most recent notifications with title, the start of the message, time, and sender; the unread count appears at the top of the popover and shows as **99+** above 99. With no notifications, it reads **No notifications yet.**

2. Click a notification to mark that one as read and open the **Notifications** page. **Mark all as read** at the top of the popover marks the whole inbox, and **View all notifications** at the bottom takes you to the full page. The **Notifications** entry in the profile menu and in the sidebar's system tools opens the same page and shows the unread count.

3. While the dashboard is open and a new notification arrives, a small card appears at the top of the screen and disappears on its own after a few seconds; dismiss it immediately with its close button, or use **View all notifications** on the card to mark the message read and go to the notifications page.

## Step 2: Read and manage the inbox

{{< panel-shot "notifications-inbox" "Step 2: Read and manage the inbox" >}}

1. The **Browser notifications** card at the top of the tab delivers panel notifications to this device and browser, even when the dashboard is closed. Click **Enable notifications** and grant the browser permission to turn it on; the card text changes to say notifications are on for this device and the button becomes **Turn off on this device**. Turning it off stops only this device — your other devices keep receiving. Each admin can have browser notifications on at most 10 devices, and enabling an eleventh removes the oldest one. Clicking a browser notification opens the **Notifications** page or brings its open window to the front. The inbox copy is always recorded, even if browser notifications are off or the device is unreachable when the message is sent; an undelivered browser notification is kept for delivery for at most 24 hours.

2. If notifications are blocked in the browser, the card says so and there is no enable button; allow them in the browser's site settings first, then reload the page. If the browser cannot receive notifications at all, the card says **This browser cannot receive notifications.** On iPhone and iPad, add the dashboard to the Home Screen first (**Share**, then **Add to Home Screen**), open it from there, and then enable notifications. When the browser offers to install the app, an **Install app** button also appears on the card.

3. The bar above the list shows the summary "{{unread}} unread of {{total}}" with a select-all checkbox. Messages are sorted newest first and at most the 100 most recent are shown; there is no search, filter, or pagination, but the bar's count and the "all" buttons cover the whole inbox, including messages older than those 100. An empty inbox reads **No notifications yet.**

4. Each message card shows the title, the full message, the date and time it was created, and the sender as "From {{sender}}"; automatic alerts come from **system**. An unread message has a colored dot and a **New** badge, and **Mark as read** on its card marks only that message. Marking as read cannot be undone — there is no button to return a message to unread. **Mark all as read** in the top bar marks the whole inbox and is disabled when nothing is unread.

5. To act on several messages, tick each message's checkbox or select everything in the list with the checkbox in the top bar; a bottom bar appears with the "{{count}} selected" count. **Mark as read** in that bar marks the selected messages (disabled when none of them is unread), **Delete** removes them, and **Clear** cancels the selection. There is no per-message delete button; to delete one message, select it and use the bottom bar.

{{< panel-shot "notifications-delete-dialog" "the delete notifications confirmation dialog" >}}

6. **Delete** (for a selection) and **Delete all** in the top bar both open the **Delete notifications** dialog; the confirmation text gives the selected count, or covers the whole inbox for delete-all. Confirm with **Delete** or go back with **Cancel**. Deletion cannot be undone, but it removes only your own copy: other recipients keep theirs, and the message stays in the sender's history — you simply no longer count in their recipient total. Notifications are also removed automatically from everyone's inbox after 90 days, read or not.

## Step 3: Send a message to admins

This tab is available to sudo and full-access admins only.

{{< panel-shot "notifications-send" "Step 3: Send a message to admins" >}}

1. Enter a **Title** (up to 255 characters) and a **Message** (up to 1000 characters); leading and trailing whitespace is trimmed on send, and a multi-line message is displayed as written.

2. Choose the **Recipients**: **All other admins** sends to every active admin of any role, or pick **Selected admins** and tick specific admins in the list. Each admin's role (standard, reseller, sudo, or full_access) is shown next to their name. Only active admins are listed, inactive admins receive nothing, and you never receive your own message. The list has no search or select-all.

3. **Send** stays disabled until title and message are filled in and — for selected admins — at least one recipient is ticked. If **All other admins** is chosen but no other active admin exists, sending fails with an error. After a successful send, "Message sent to {{count}} admin(s)." appears, the form clears, and the message lands in the recipients' inboxes immediately and on devices with browser notifications enabled. A sent message cannot be edited, recalled, or deleted.

4. **Sent messages** below the form lists at most the 100 most recent manual messages, newest first, with title, message, time, and "Read by {{read}} of {{total}}"; with none sent it reads **No messages sent yet.** A sudo admin sees only their own messages in this history, while a full-access admin sees manual messages from every sender. A recipient who deletes their copy, or whose copy is pruned after 90 days, no longer counts in the total, so the total can shrink over time.

## Step 4: Configure automatic alerts

This tab is available to full-access admins only. The text at the top of the tab says: "These messages are sent automatically to admins. Each alert is sent once, and again only after its condition clears." Conditions are checked every five minutes.

{{< panel-shot "notifications-alerts" "Step 4: Configure automatic alerts" >}}

1. Each rule has its own card: the rule name, an **Enabled** switch, a **Threshold** (except the node rule), editable **Title** and **Message** fields, the list of that rule's **Placeholders**, and a line saying who receives it. Rules marked **Always on** have a locked switch and cannot be turned off; only their threshold and text can change.

2. The **Title** and **Message** are the template of the sent alert and reach the recipient exactly as written; the default text is in English, so rewrite it if your recipients read another language. Placeholders are replaced with real values when the alert is sent — for example `{username}` is the admin's name, `{percent}` the current percentage, and `{node}` the node name. An unknown or misspelled placeholder stays in the message literally, so copy placeholder names exactly from the list under the message field. The title is capped at 255 characters and the message at 1000.

3. Click **Save** on a rule's card after editing it and wait for the "Automatic alert saved." message; each rule saves separately, and unsaved edits are lost when you switch tabs. **Reset to default** restores and saves the rule's default text, threshold, and on/off state immediately, with no separate confirmation — your edited text is lost when you click it.

4. Each alert is sent once when its condition starts: it does not repeat while the condition holds, and the next send happens only after the condition clears and then occurs again. In practice, if you enable a rule while its condition is already true (for example usage already past the threshold), no alert arrives for the current state — the condition must first clear and then happen again. Lowering a threshold below the current value sends an alert at the next check; raising it above the current value resets the state.

| Rule | Condition and default | Who receives it |
| --- | --- | --- |
| **Traffic usage reaches the threshold** | The admin's usage reaches or passes the **Threshold (%)**; default 80%, range 1–100. Only active admins with an overall data limit are checked, and the basis follows the account's limit mode: used traffic or created traffic. Placeholders: `{username}`, `{percent}`, `{usage}`, `{limit}` | That admin; **Always on** |
| **Admin account expires soon** | At most **Threshold (days)** remain until the admin account expires; default 3 days, range 1–365. Only active accounts with a future expiry date are checked, and no new alert arrives after the expiry has passed. Placeholders: `{username}`, `{days}`, `{expire_date}` | That admin; **Always on** |
| **Users reach the admin limit** | The admin's non-deleted user count reaches or passes the **Threshold (%)** of their user limit; default 90%, range 1–100. Only active admins with a user limit are checked. Placeholders: `{username}`, `{percent}`, `{users_count}`, `{users_limit}` | That admin |
| **Node enters an error state** | A node's status becomes "error"; no threshold, checked separately per node. A disabled, limited, or connecting node does not send this alert. Placeholder: `{node}` | Active sudo and full-access admins |

Alerts land in the recipient's inbox like manual messages, with **system** as the sender, and also reach devices with browser notifications enabled. If no active sudo or full-access admin exists when a node errors, no alert is recorded, and adding such an admin during the error does not deliver a backdated message; the error must clear and happen again.

{{< callout type="warning" >}}
Keep thresholds low enough to act on in time; a threshold set too high can warn you only after the limit has already been reached. **Always on** rules cannot be switched off, so if their text or threshold does not suit you, edit those instead.
{{< /callout >}}
