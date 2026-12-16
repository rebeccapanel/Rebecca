---
title: "Telegram bot and notifications"
weight: 1
description: "Connect the admin bot, choose which chat or forum topic receives notifications, select the events you need, and use the bot commands."
adminOnly: true
---

Rebecca's Telegram bot does two jobs: it **sends notifications** about panel events to the chats you choose, and it **answers commands** from those chats so you can inspect and manage users without opening the panel. Scheduled backups use the same bot and are covered in [Telegram backup](../telegram-backup/).

All Telegram settings live on the **Telegram** tab of **Settings**. There is no separate “Integrations” page: the settings page is the integration page (its tabs are Panel, Telegram, Subscriptions, Nodes and Defaults), and the old `/integrations` address redirects to it. The Telegram tab contains, in order: the **Enable Telegram bot** toggle, the **Telegram** card, the **Periodic backup** card, the **Bot commands** card, the **Forum Topics** card, and the **Notifications** card. Only full-access admins, and sudo admins with the **settings** scope, can read or change these settings.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#telegram">Open Telegram tab</a></p>

## Before you start

- Create a bot with BotFather (see [Telegram backup](../telegram-backup/#section-telegram-backup-botfather) for the steps) and keep its token private; anyone with the token can control the bot.
- You need the **numeric ID** of every chat that should receive notifications or send commands. A private chat's ID is that person's Telegram user ID (positive). Group and supergroup IDs are negative, usually starting with `-100`. Rebecca has no built-in ID finder; get the ID from a chat-ID bot or from the group info in a Telegram client that shows it, and copy the minus sign too.
- Add the bot to every group it should post in, and make sure it is allowed to send messages (and, for forum topics, to post in the topic).
- The bot is an **admin** bot only. End users cannot use it: there is no user-facing bot, and even `/usage` answers only the chats you allow below.

## Step 1: Enable and connect the bot

Turn on **Enable Telegram bot** at the top of the tab. You can turn it off later without clearing the token or any other field; while it is off, the cards below are blurred and locked, notifications stop, scheduled backups stop, and the bot stops answering commands. Then complete the **Telegram** card:

{{< panel-shot "gaps-tg-bot-card" "Telegram card" >}}

| Field | Meaning and rules |
| --- | --- |
| **Bot API Token** | The token from BotFather, for example `123456789:AA…`. Required for anything to work. Clearing it and saving disconnects the bot. |
| **Proxy URL** | Optional. The proxy the panel uses to reach `api.telegram.org` when the server has no direct access. Schemes `http`, `https`, `socks5` and `socks5h` are accepted, for example `socks5://user:pass@host:port`; anything else is rejected on save. It applies to notifications, backups and bot commands alike. |
| **Admin Chat IDs** | Comma- or space-separated numeric IDs, for example `100000001, 100000002`. These chats receive notifications when no **Logs Chat ID** is set, receive backups when no backup/logs chat is set, and are the only chats whose commands the bot answers. Duplicates and `0` are dropped; non-numeric entries are ignored. |
| **Logs Chat ID** | Optional single numeric ID for notification (“log”) messages. When set, notifications go **only** here instead of to the admin chats. Leave empty to use the admin chats. |
| **Logs chat is a forum** | Turn on when the logs chat is a forum supergroup, so each event category is posted into its configured topic (step 3). With it off, messages go to the chat itself. |
| **Default VLESS Flow** | A legacy free-text field (placeholder `xtls-rprx-vision`). It is stored with the Telegram settings but currently has no effect on users, hosts or the bot; you can leave it empty. |
| **Send test message** (card header) | Sends “Rebecca Telegram test message” to the logs chat if set, otherwise to every admin chat, using the **saved** settings. Save first, then test. |
| **Save Settings** (top of the page) | One shared button saves every settings tab. Nothing on this tab takes effect — including the enable toggle — until you save. |
| **Refresh** (bottom of the tab) | Reloads the saved Telegram settings, discarding unsaved edits on this tab. |

{{< callout type="info" >}}
Save before you test. **Send test message** and **Send backup now** use the saved token and chat IDs, so an unsaved edit is not what gets tested.
{{< /callout >}}

### Where messages go

| Message | Destination, in order |
| --- | --- |
| Notifications and test message | **Logs Chat ID** if set; otherwise **every** Admin Chat ID |
| Backup file and backup-failure report | **Backup Chat ID** if set; else **Logs Chat ID**; else every Admin Chat ID |
| Bot command replies | The chat the command came from |

If the chosen destination list is empty (no logs chat and no admin chats), sending fails with “telegram recipient is not configured” and the error is recorded.

## Step 2: Bot commands

The **Bot commands** card on the tab is only a placeholder marked **Coming Soon** — there is nothing to configure in it.

{{< panel-shot "gaps-tg-bot-commands" "Bot commands card" >}}

The commands themselves already work. The bot uses long-polling (`getUpdates`, 30-second polls) against the Telegram Bot API; there is **no webhook to set up** and no public URL is needed. It re-reads the settings every poll cycle, so saving a new token or chat ID takes effect without restarting the panel, and while the bot is disabled or the token is empty it simply idles. If another program polls the same bot token, the two will fight over updates — use a dedicated bot for Rebecca.

| Command | What it does |
| --- | --- |
| `/start`, `/help` | Shows the command list and a **System** button. |
| `/system` | Panel version, CPU and memory use, and total / active / online user counts. |
| `/usage <username>` | That user's status, data limit, data used, expiry date and days left. |
| `/user <username>` | Full user card — status, limit, used, left, expiry, last online, subscription update, note, owner and subscription link — with action buttons (below). |
| anything else starting with `/` | “Unknown command. Send /help.” |

A `@botname` suffix on a command is accepted (`/user@my_bot alice`), which matters in groups. Usernames are exact; an unknown name answers “User … not found.”

The `/user` card's buttons:

| Button | Effect |
| --- | --- |
| **Disable** / **Activate** | Sets the user's status to disabled or active (the label follows the current status). |
| **Reset usage** | Resets the user's used traffic. |
| **Revoke sub** | Revokes the subscription link (a new link is issued). |
| **Links** | Sends the subscription URL and the individual config links as a new message. |
| **Edit note** | Asks “Send the new note for …:”; your next plain message in that chat becomes the note. Sending a command instead cancels the flow. |
| **Refresh** | Reloads the user card. |
| **Delete** | Asks for confirmation (**Yes, delete** / **Cancel**), then deletes the user. This cannot be undone. |

Bot actions run as the panel's first full-access admin, so they have that admin's reach regardless of who pressed the button. Bot replies are always in English.

{{< callout type="warning" >}}
**Who may command the bot:** a *message* is accepted when the **chat ID** is in **Admin Chat IDs** — so if you add a group ID, **every member of that group** can run commands, including deleting users. A *button press* is accepted only when the **pressing user's own ID** is in the list. For safe use, add your personal user ID and talk to the bot in a private chat; use groups for notifications (Logs/Backup chat), not for commands.
{{< /callout >}}

## Step 3: Forum Topics

When the logs or backup chat is a forum, each event category can be posted into its own topic. Turn on **Logs chat is a forum** and/or **Backup chat is a forum**, create the topics in the Telegram group, and enter each topic's numeric ID here.

{{< panel-shot "gaps-tg-forum-topics" "Forum Topics card" >}}

| Topic key | Receives |
| --- | --- |
| `users` | All user events, including auto-renew |
| `admins` | All admin events |
| `nodes` | All node events |
| `login` | Login notifications |
| `errors` | Node error logs and the test message |
| `auto_renew` | Reserved; auto-renew events currently arrive under `users` |
| `backup` | Backup files and backup-failure reports (in the backup chat) |

Each row has two fields:

| Field | Meaning |
| --- | --- |
| **Topic Title** | A label for your own reference in the panel. It is not sent to Telegram and does not rename the topic there. Empty titles fall back to the default name. |
| **Topic ID** | The numeric `message_thread_id` of the topic in that chat. The same IDs are used for the logs chat and the backup chat, so use one forum chat (or matching topic IDs) for both. |

Leave **Topic ID** empty and messages for that category go to the chat's general area — the bot does **not** create topics for you, despite the field hint. A wrong topic ID makes Telegram reject the message, which is recorded as the last error.

## Step 4: Choose events (Notifications)

The **Notifications** card has one switch per event, grouped as below. Every event is **on by default**; turn off the routine ones you do not need, or real alerts will be buried. Each message is a short report with a hashtag title (for example `#UserCreated`, `#Login`, `#NodeStatus`), the subject, the relevant figures, and who did it (`By: #username`, or `system` for automatic actions). Delivery is best-effort with a few quick retries on Telegram rate-limit/server errors; a failed notification never blocks the panel action that caused it.

{{< panel-shot "gaps-tg-notifications" "Notifications card" >}}

### User events

| Switch | Fires when |
| --- | --- |
| **User created** | A user is created (includes limit, expiry, proxies, reset strategy, next-plan flag). |
| **User updated** | A user is edited through the panel/API. |
| **User deleted** | A user is deleted. |
| **User status change** | An edit sets the status (activated / disabled / limited / expired). Sent in addition to **User updated**. |
| **User usage reset** | A user's usage is reset manually. |
| **User auto reset** | Reserved: automatic resets currently send no Telegram report. |
| **Auto renew set** | Reserved: configuring auto-renew currently sends no Telegram report. |
| **Auto renew applied** | A next plan is activated for a user. |
| **Subscription revoked** | A user's subscription link is revoked. |

### Admin events

| Switch | Fires when |
| --- | --- |
| **Admin created** | An admin is created (includes role and limits). |
| **Admin updated** | An admin's settings change; the message lists the changed fields. Enabling/disabling an admin also reports here. |
| **Admin deleted** | An admin is deleted. |
| **Admin usage reset** | An admin's usage is reset. |
| **Admin data limit reached** | An admin hits their data limit. |
| **Admin users limit reached** | An admin hits their users limit. |

### Node events

| Switch | Fires when |
| --- | --- |
| **Node created** | A node is added. |
| **Node deleted** | A node is removed. |
| **Node usage reset** | A node's usage counters are reset. |
| **Node connected** / **Node connecting** / **Node error** / **Node disabled** / **Node limited** | A node's stored status changes to that state through a node edit. A node silently dropping offline does not by itself send one of these. |

### Login and error events

| Switch | Fires when |
| --- | --- |
| **Login notifications** | An administrator login attempt succeeds or fails (includes username, client IP and result). |
| **Node error logs** | Reserved: node errors currently send no separate Telegram report. |

## Webhook notifications (environment only)

Besides Telegram, Rebecca can POST the same kind of events to your own HTTP endpoints — the legacy Marzban-style webhook. There is **no panel UI** for it; it is configured in the panel's environment and read at startup, so restart the panel after changing it.

| Variable | Meaning |
| --- | --- |
| `WEBHOOK_ADDRESS` | One or more endpoint URLs, separated by commas or whitespace. Empty/unset disables webhooks. Each batch is POSTed to the endpoints in order and counts as delivered as soon as **one** endpoint accepts it (2xx), so list fallbacks, not independent consumers that each need every event. |
| `WEBHOOK_SECRET` | Optional. Sent as the `x-webhook-secret` header so your endpoint can verify the sender. |
| `REBECCA_WEBHOOK_SEND_INTERVAL` | How often the outbox is flushed (default `30s`). Legacy `JOB_SEND_NOTIFICATIONS_INTERVAL` (seconds) is also honoured. |
| `NUMBER_OF_RECURRENT_NOTIFICATIONS` | Maximum delivery attempts per batch (default `3`). |
| `REBECCA_WEBHOOK_RETRY_INTERVAL` | Delay before a failed batch is retried (default `30s`). Legacy `RECURRENT_NOTIFICATIONS_TIMEOUT` (seconds) is also honoured. |

Delivery details:

- Events are queued in an outbox and sent in batches of up to 100 as a JSON **array** (`Content-Type: application/json`, 15-second HTTP timeout). A failed batch is retried with the same `event_id`s, so consumers should deduplicate on `event_id`.
- Each event object carries `event_id`, `action`, `username`, `by` (the acting admin), `enqueued_at`, `send_at`, `tries`, and a `user` or `admin` object with the fields known at the time (for users also `user_id`, and `previous_username` after a rename).
- Actions sent today: `user_created`, `user_updated`, `user_deleted`, `user_enabled`, `user_disabled`, `user_limited`, `user_expired`, `data_usage_reset`, `subscription_revoked`, `auto_renew_applied`, `admin_created`, `admin_updated`, `admin_deleted`, `admin_usage_reset`. The names `data_reset_by_next`, `auto_renew_set`, `reached_usage_percent` and `reached_days_left` exist for compatibility but are not currently emitted.
- Webhooks are independent of the Telegram toggles above: turning an event off in **Notifications** does not stop its webhook, and disabling Telegram does not disable webhooks.

## Troubleshooting

- **Test message fails**: save first, then check the token, the proxy URL, that the bot is a member of the group and may post, and that the chat ID is complete including the minus sign.
- **Notifications land in the wrong chat**: a set **Logs Chat ID** overrides the admin chats; clear it if you want the admin chats to receive them.
- **Messages ignore the forum topic**: both conditions are needed — the chat's **is a forum** toggle on **and** a **Topic ID** filled in for that category.
- **Bot does not answer commands**: the chat ID must be in **Admin Chat IDs**, the bot must be enabled and saved, and no other program may poll the same token. In a group, Telegram privacy mode may also hide plain messages from the bot; commands still arrive.
- **Buttons say “Not authorized”**: button presses check your personal user ID, not the group ID — add your own ID to **Admin Chat IDs**.
- **Nothing arrives at all**: check **Enable Telegram bot** is on and saved, the token is present, and at least one destination chat is configured.
