---
title: "Telegram backup activation"
weight: 2
description: "Send scheduled panel backups to a private chat through the Telegram bot."
adminOnly: true
---

<span id="section-telegram-backup"></span>

**Periodic backup** sends panel backups on a schedule through the Telegram bot. It is available on binary installations only, and its card is disabled while the Telegram bot is disabled, so enable the bot first as described in [Telegram bot and notifications](../telegram-bot/).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#telegram">Open Telegram tab</a></p>

## Step 1: Create the bot with BotFather {#section-telegram-backup-botfather}

If you do not have a bot yet, create one with BotFather, Telegram's official tool for creating bots:

1. In Telegram, search for `@BotFather` and open the chat.
2. Send `/newbot` and enter a display name for the bot, such as Rebecca Backup.
3. Enter a unique username that ends with `bot`, for example `rebecca_backup_bot`.
4. Keep the token BotFather gives you somewhere safe, and enter it on the **Telegram** card.

The bot token is like a password: anyone who has it can control the bot, so never share it publicly.

## Step 2: Prepare the backup chat {#section-telegram-backup-group}

1. Create a private group for the backups and add only trusted admins.
2. Add the bot to the group, and promote it to admin if that is needed to send files.
3. Enabling forum mode on the group is optional; it is needed only when backups should land in a specific topic.

## Step 3: Configure Periodic backup in the panel {#section-telegram-backup-panel}

In **Settings → Telegram**, complete the **Periodic backup** card:

{{< panel-shot "telegram-backup-card" "Step 3: Configure Periodic backup in the panel {#section-telegram-backup-panel}" >}}

1. Enter the **Backup Chat ID**; leave it empty and backups go to the admin chats.
2. If the destination chat is a forum, turn on **Backup chat is a forum** so backup files go into the configured topic.
3. Choose the **Backup scope**: **Database only** or **Database + Rebecca files**.
4. Set the interval with the **Every** value and its unit (**Minutes**, **Hours**, or **Days**).
5. **Last sent** shows when the last backup was sent, and the last error if one occurred.
6. Click the shared **Save Settings** button, then verify delivery with **Send backup now**.

{{< callout type="info" >}}
Order matters: enable the Telegram bot and check it with a test message first, then leave scheduled backups on. If nothing arrives, check the bot's permissions in the group, the chat ID, and whether the token was copied correctly.
{{< /callout >}}
