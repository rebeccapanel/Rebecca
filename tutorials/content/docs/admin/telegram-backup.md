---
title: "Telegram backup"
weight: 2
description: "Send scheduled panel backups to a private chat through the Telegram bot, and restore them when needed."
adminOnly: true
---

<span id="section-telegram-backup"></span>

**Periodic backup** sends a Rebecca backup file to a Telegram chat on a schedule, so a copy of the panel exists outside the server. It uses the same bot as [Telegram bot and notifications](../telegram-bot/), and it is available on **binary installations only** — on Docker installs the card is locked with “Periodic backup delivery is available only on binary installations.” The card is also locked while the Telegram bot itself is disabled.

{{< callout type="warning" >}}
Backup files are **not encrypted and have no password**. A database backup contains everything in the panel database — users, admins, password hashes, API keys and the bot token — and a full backup also contains the server configuration and environment file. Send backups only to a private chat that only trusted admins can read, and treat anyone who can download the file as owning the panel.
{{< /callout >}}

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/settings#telegram">Open Telegram tab</a></p>

## Step 1: Create the bot with BotFather {#section-telegram-backup-botfather}

If you do not have a bot yet, create one with BotFather, Telegram's official tool for creating bots:

1. In Telegram, search for `@BotFather` and open the chat.
2. Send `/newbot` and enter a display name for the bot, such as Rebecca Backup.
3. Enter a unique username that ends with `bot`, for example `rebecca_backup_bot`.
4. Keep the token BotFather gives you somewhere safe, and enter it on the **Telegram** card (see [Telegram bot and notifications](../telegram-bot/)).

The bot token is like a password: anyone who has it can control the bot, so never share it publicly. Use a dedicated bot for Rebecca; another program polling the same token will interfere with bot commands.

## Step 2: Prepare the backup chat {#section-telegram-backup-group}

1. Create a private group for the backups and add only trusted admins. Anyone who can read the chat can download every backup.
2. Add the bot to the group, and promote it to admin if that is needed for it to send files.
3. Enabling forum mode on the group is optional; it is needed only when backups should land in a specific topic. If you use one, create the backup topic and note its numeric topic ID for the **Forum Topics** card (`backup` row).
4. Get the group's numeric chat ID (negative, usually starting with `-100`).

## Step 3: Configure Periodic backup {#section-telegram-backup-panel}

First enable the bot on the **Telegram** card, save, and check it with **Send test message**. Then complete the **Periodic backup** card in **Settings → Telegram**:

{{< panel-shot "gaps-tg-backup-card" "Periodic backup card" >}}

| Field | Meaning and rules |
| --- | --- |
| Enable switch (card header) | Turns scheduled backups on or off. It takes effect only after **Save Settings**. While the bot is disabled or the install is not binary, the whole card is locked. |
| **Send backup now** (card header) | Sends one backup immediately, using the **Backup scope currently selected in the form** (even before saving) but the **saved** token and chat IDs. It works whether or not the schedule switch is on, and a successful manual send also resets the schedule clock. |
| **Backup Chat ID** | Numeric ID of the chat that receives backup files. Leave empty to fall back to the **Logs Chat ID**, and then to every **Admin Chat ID**. |
| **Backup chat is a forum** | Turn on when the backup chat is a forum, so files go into the topic configured in the `backup` row of **Forum Topics**. Without a topic ID there, files land in the general area. |
| **Backup scope** | **Database only** or **Database + Rebecca files** — see the table below. Default: Database only. |
| **Every** + **Interval unit** | The interval between scheduled backups: a whole number (minimum 1) of **Minutes**, **Hours** or **Days**. Default: every 24 hours. The fields are dimmed while the schedule switch is off. |
| **Last sent** | When the last backup was delivered successfully (`-` if never), in UTC as stored by the panel. |
| **Last error** | Shown in red when the last attempt failed, with Telegram's or the exporter's error message. Cleared by the next successful send. |
| **Save Settings** (top of the page) | Saves the card together with every other settings tab. Unsaved changes do not affect the schedule. |

### How the schedule runs

- The panel checks once a minute whether a backup is due. There is no fixed clock time: a backup is due when the interval has passed since the **last successful send**.
- If no backup has ever been sent, the first one is due immediately — expect it within about a minute of enabling and saving.
- After a failure, the next attempt waits a full interval from the failure, so a broken setup retries once per interval, not every minute. A failure also posts a `#BackupFailed` report (scope, error, time) to the backup destination when Telegram itself is reachable.
- Changing the interval recalculates from the last send: shortening it can make a backup due at once; lengthening it postpones the next one.
- Turning the bot off, or removing its token, stops scheduled backups too; the attempts fail and are recorded as the last error.

### Backup scope: what is inside the file

The file is a gzip-compressed tar archive named `rebecca-<scope>-<YYYYMMDD-HHMMSS>.rbbackup` (UTC), with a caption in Telegram showing filename, scope, size, date and time.

| | **Database only** | **Database + Rebecca files** (full) |
| --- | --- | --- |
| `manifest.json` | Yes — format, version, scope, creation time, database dialect, table/row counts | Yes |
| Database payload | Yes — a SQLite copy (`database.sqlite3`) or a MySQL/MariaDB dump (`database.sql`), depending on the panel's database | Yes, same |
| `/etc/rebecca` (configuration directory) | No | Yes, if it exists |
| `/var/lib/rebecca` (data directory) | No | Yes, if it exists (the live SQLite file itself is skipped; the database payload above covers it) |
| Rebecca environment file | No | Yes, if present — it can contain database credentials and other secrets |
| Typical use | Routine scheduled copy; small and fast | Disaster recovery / moving the panel to a new server |

Custom `REBECCA_CONFIG_DIR` / `REBECCA_DATA_DIR` locations are honoured for the two directories. Neither scope is encrypted, and there is no password option.

### Size limits and split files

- Telegram accepts documents up to about 50 MB, so a backup larger than 49 MiB is split into parts named `…​.part01-of-03.rbbackup`, `…​.part02-of-03.rbbackup`, and so on, each sent as its own message with a `Part: n/N` caption line. Keep **all** parts; the restore needs every one.
- A backup larger than 200 MB is not sent at all: the attempt fails with an error advising the database scope or downloading from the panel instead. Full backups of panels with large data directories are the usual cause.
- The panel keeps no copy after sending — the temporary file is deleted — and there is **no retention setting**: old backups stay in the Telegram chat until you delete the messages there. Prune the chat yourself if you do not want an ever-growing archive of panel copies.

## Step 4: Restore a backup

Restoring is done from the panel's backup import, not from Telegram:

1. Download the `.rbbackup` file from the backup chat — or **all** `.partNN-of-MM` parts of a split backup, without renaming them.
2. On a binary install, open the dashboard backup controls and choose **Import backup**.
3. Select the file, or all parts together; parts are joined automatically and the panel tells you if one is missing or the files do not belong to the same backup.
4. Confirm the restore. The backup type is detected from the file: import **always replaces the current database**, and a full backup also restores the Rebecca files (`/etc/rebecca`, `/var/lib/rebecca`, environment file). On MySQL/MariaDB, the local database connection settings in the environment file are preserved so the restored panel can still reach its database.
5. After the database is replaced, migrations run to bring it to the current schema. The result reports tables and rows restored, files restored, and any warnings.

Take a fresh backup of the current panel before restoring over it, and expect to sign in again afterwards — sessions, settings and the bot token all come from the restored database, so scheduled backups resume with the restored configuration.

## Troubleshooting

- **Card is blurred / locked**: either the Telegram bot is disabled (enable it on the **Telegram** card and save) or the install is not binary.
- **Send backup now fails immediately**: save the Telegram settings first (token and chat IDs come from the saved settings), check the bot is in the backup group and may send files, and check the chat ID including the minus sign.
- **Backup went to the wrong chat**: destination order is Backup Chat ID → Logs Chat ID → Admin Chat IDs. An empty Backup Chat ID does not mean “nowhere”.
- **Files land outside the topic**: **Backup chat is a forum** must be on **and** the `backup` row in **Forum Topics** must have a topic ID.
- **“larger than the … limit for Telegram delivery”**: the backup exceeds 200 MB. Switch the scope to **Database only**, or download backups from the panel instead.
- **Scheduled backups stopped**: check the enable switch is on and saved, the bot is enabled with a token, and read **Last error** — after a failure the next attempt is a full interval later.
- **Restore rejects the parts**: upload every part of one backup together, with their original names; a missing or renamed part cannot be joined.
