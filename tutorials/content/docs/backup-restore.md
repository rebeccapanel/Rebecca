---
title: "Backup, restore and moving servers"
weight: 8
description: "Take backups from the dashboard, the command line or Telegram, restore them, move the panel to a new server, and switch between SQLite, MySQL and MariaDB."
adminOnly: true
---

Rebecca backups are one portable file with the `.rbbackup` extension. The same file restores onto a SQLite, MySQL or MariaDB installation, which is also how you move to another server or change database engine.

## What a backup contains

| Scope | Included | Use it for |
| --- | --- | --- |
| **Database only** | Every panel record: users, admins, services, hosts, nodes, settings. Server files are left alone. | Routine and scheduled copies; small and fast. |
| **Database + Rebecca files** | The database plus `/etc/rebecca`, `/var/lib/rebecca` and the environment file. | Disaster recovery and moving to a new server. |

A backup is a gzip-compressed archive with a `manifest.json`. It is **not encrypted** and has no password option, and a full backup includes the environment file with database credentials and other secrets. Store backups privately and delete old copies you no longer need.

## Take a backup

**From the dashboard.** On the Dashboard, open **Backup** beside **Restart panel** and choose **Export backup**, then the scope. This needs a binary install and the matching admin permission.

**From the command line.**

```bash
rebecca backup
```

**Automatically to Telegram.** Configure the bot on **Settings → Telegram**, turn on periodic backup there, or set it up from the server:

```bash
rebecca backup-service
```

Large backups are split into `.partNN-of-MM.rbbackup` files for Telegram; keep every part. A backup over 200 MB is not sent. Details: [Telegram backup](../admin/telegram-backup/).

Take a fresh backup before every update, restore, template change or maintenance action.

## Restore a backup

1. Make sure the panel you restore onto is installed and running; see [Installation](../installation/).
2. On the Dashboard open **Backup → Import backup**. Import is available on binary installs.
3. Choose the file, or all `.partNN-of-MM` parts together without renaming them.
4. Confirm. Rebecca reads the archive, **always replaces the current database**, and restores Rebecca files only if the archive contains them.
5. Migrations then run to bring the database to the current version. The result reports restored tables and rows, restored files and any warnings.

Take a backup of the current panel first, because import overwrites it. Expect to sign in again afterwards: sessions, settings and the Telegram bot token all come from the restored database.

On MySQL and MariaDB the local database connection settings in the environment file are kept, so the restored panel can still reach its own database.

## Move the panel to a new server

1. On the old panel export a **Database + Rebecca files** backup.
2. On the new server install the same release, or the latest, with the [installer](../installation/). Choose the database you want there.
3. Point your domain at the new server and issue the SSL certificate (`rebecca ssl issue`), because the dashboard needs a domain.
4. Sign in with the temporary admin created at install, then import the backup.
5. Sign in again with your old credentials.
6. Check **Nodes**. A node in the **Master to node** direction must still be reachable from the new server, and a reverse node connects to the panel's advertised endpoint: if the panel address changed, review the **Node-to-Master listener** card under **Settings → Nodes**. See [Nodes](../admin/nodes/).
7. Check **Settings** (subscription domain, Telegram) and open the **Diagnostics** page for anything the move broke.
8. Keep the old server running until users and nodes work on the new one.

## Switch database engine

Because the backup is portable, changing from SQLite to MySQL or MariaDB (or back) is a move on the same host or to a new one:

1. Export a backup from the current panel.
2. Reinstall or install a new panel and choose the target database.
3. Import the backup.

## Migrations

Database migrations run on update and after an import, and they are one way. Run them by hand with:

```bash
rebecca migrate
```

If an update leaves the database half-migrated, do not edit tables by hand: restore the backup you took before the update. The Diagnostics page reports a missing required table as **Critical**, which points at an incomplete restore or migration.

## Checklist

- A recent backup exists and is stored away from the server.
- You know where the full backups are, because a database-only backup does not carry your files and environment.
- You have tested a restore on a spare server at least once.
