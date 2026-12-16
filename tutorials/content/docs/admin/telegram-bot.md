---
title: "Telegram bot and notifications"
weight: 1
description: "Connect the admin bot, choose which chat or forum topic receives notifications, and select the events you need."
adminOnly: true
---

Rebecca's Telegram bot sends the panel's operational notifications to the chats you choose. All of its settings live on the **Telegram** tab in Settings, in this order: the bot enable toggle first, then the **Telegram** card, the **Periodic backup** card, the **Bot commands** card, the **Forum Topics** card, and the **Notifications** card. Scheduled backups are covered in [Telegram backup activation](../telegram-backup/).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#telegram">Open Telegram tab</a></p>

## Before you start

- Create a bot with BotFather and keep its token private; anyone with the token can control the bot.
- Get the numeric ID of every chat that should receive notifications; group and channel IDs are usually negative numbers.
- The bot answers only the chats listed in **Admin Chat IDs**; messages and button presses from other chats are ignored.

## Step 1: Enable and connect the bot

First turn on **Enable Telegram bot** at the top of the tab; you can turn it off later without clearing the token. Then complete the **Telegram** card:

{{< panel-shot "telegram-bot-card" "Step 1: Enable and connect the bot" >}}

1. Enter the **Bot API Token** you received from BotFather.
2. Set a **Proxy URL** only when the panel host cannot reach Telegram directly.
3. Enter one or more numeric **Admin Chat IDs**, separated by commas.
4. **Logs Chat ID** receives error and report messages; leave it empty to use the admin chats.
5. If the logs chat is a forum, turn on **Logs chat is a forum** so reports go into a forum topic (step 2).
6. Change the **Default VLESS Flow** if needed.
7. Click the shared **Save Settings** button, then verify the connection with **Send test message**.

{{< callout type="info" >}}
Every settings tab uses the same **Save Settings** button. Save your changes before sending a test message, so the test uses the current token and chat IDs.
{{< /callout >}}

The **Bot commands** card is currently marked **Coming Soon** and is not usable yet.

## Step 2: Forum Topics

When the destination chat is a forum, each event category can have its own topic:

{{< panel-shot "telegram-forum-topics-card" "Step 2: Forum Topics" >}}

1. Each topic is identified by its key, such as `user_created`, `user_updated`, `backup`, and `errors`.
2. **Topic Title** is the topic's title and **Topic ID** its numeric ID.
3. Leave the topic ID empty and the bot recreates the topic with that title.

## Step 3: Choose events (Notifications)

On the **Notifications** card, enable only the events that need attention:

{{< panel-shot "telegram-notifications-card" "Step 3: Choose events (Notifications)" >}}

| Group | Events |
| --- | --- |
| User events | User created, updated, or deleted; status change; manual and automatic usage reset (**User auto reset**); auto renew set or applied; subscription revoked |
| Admin events | Admin created, updated, or deleted; admin usage reset; admin data limit or users limit reached |
| Node events | Node created or deleted; node usage reset; node connected, connecting, in error, disabled, or limited |
| Login events | Administrator login attempts (**Login notifications**) |
| Error events | **Node error logs** only |

With every event enabled, real alerts are easy to miss among routine notifications; keep routine user activity limited and leave node and error alerts on.

## Troubleshooting

- **Test message fails**: check the token, the proxy URL, and whether the bot is a member of the group and allowed to post.
- **Notifications land in the wrong chat**: check the logs chat ID and that destination's forum option and topic ID.
- **No reply from the bot**: check that the chat ID is in **Admin Chat IDs**; group IDs are negative, so copy the full value including the minus sign.
