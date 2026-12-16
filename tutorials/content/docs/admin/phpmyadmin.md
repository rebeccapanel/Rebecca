---
title: "phpMyAdmin"
weight: 18
description: "Install and enable phpMyAdmin on the panel server and manage the MySQL or MariaDB database from inside the panel, with no second login."
adminOnly: true
---

**phpMyAdmin** lets you view and manage the panel database directly from inside Rebecca: browse tables and records, run SQL queries, and import and export data. phpMyAdmin is installed on the panel server itself and served through the panel; it has no separate port and no standalone public address, and opening it needs no second login, because Rebecca signs in automatically with the database account you configure.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/phpmyadmin">Open phpMyAdmin</a></p>

## Requirements

- The panel database must be **MySQL** or **MariaDB**. With SQLite, phpMyAdmin is unavailable, and both the settings card and its page say so.
- The panel must be a **binary** installation. On Docker installations, enabling and disabling phpMyAdmin from the panel is not supported.
- Installation happens on the server itself with root access; the panel runs the install command on the host, so enabling it from the panel needs no manual server login.

## Permissions

- **Full-access admin (full_access)**: can do everything, including opening phpMyAdmin and using the automatic login. Only this role can open phpMyAdmin.
- **Sudo admin with the phpMyAdmin permission**: can see the status and enable or disable phpMyAdmin, but cannot open it; the embedded auto-login is for full access only. Saving the card settings with **Save Settings** additionally requires the settings permission for a sudo admin.
- The **phpMyAdmin** item in the sidebar **System** group is visible to sudo and full-access admins, even before phpMyAdmin is enabled. In that state the page shows the status and opens nothing.

## Step 1: Enable it from Settings

Open **Settings** from the sidebar and find the **phpMyAdmin** card on the **Panel** tab:

{{< panel-shot "phpmyadmin-settings-card" "Step 1: Enable it from Settings" >}}

The card controls:

1. **Open phpMyAdmin page**: opens the dedicated phpMyAdmin page in the panel. The button stays disabled until phpMyAdmin is enabled and supported.

2. **Open external link**: opens the same embedded phpMyAdmin in a separate browser tab. This link also goes through the panel itself and is not a separate public address; its automatic login also works for full access only.

3. **Install and enable**: installs the `php-fpm`, `php-mysql`, and `phpmyadmin` packages on the server and enables phpMyAdmin. Once enabled, the same button becomes **Disable**.

4. **Path**: the preferred phpMyAdmin path, `/phpmyadmin/` by default. It is sent with the enable request and stored. Note that changing it does not move the real address: the panel page is always `/phpmyadmin` and phpMyAdmin is always served from inside the panel. This field does not create a new public path.

5. **Login credentials**: chooses which database account the automatic login uses; the two modes are explained below.

6. **Username** and **Password**: active only in the custom login mode and disabled in the default mode.

To enable it:

1. If you want a different path, edit **Path**; this is optional, and the default is enough for most installations.

2. Choose the **Login credentials** mode. The default, **Login with Rebecca database account**, is the right choice for most work. If you pick **Login with custom username password**, enter the database account's **Username** and **Password**.

3. Before enabling, click **Save Settings** so the login mode and any custom credentials are stored.

4. Click **Install and enable** and wait. Installing the packages on the server can take a few minutes; do not close the page or click the button again meanwhile.

5. After the success message, open it with **Open phpMyAdmin page**, or in a separate tab with **Open external link**.

{{< callout type="warning" >}}
Custom login credentials take effect only if they were stored with **Save Settings** before enabling. **Install and enable** sends only the path with its request and reads the login mode, username, and password from the saved settings; if you changed them without saving, the previous values are used for the login.
{{< /callout >}}

### The two login modes

- **Login with Rebecca database account** (the default): the automatic login uses the same account the panel itself uses to connect to its database, and only the panel database is visible in phpMyAdmin. For work on the panel's own data this mode is sufficient and more limited.
- **Login with custom username password**: the login uses the account you enter, and the "panel database only" limit is removed; every database that account can access becomes visible. A `root` username means full control over all databases on the server. These credentials are used only for the embedded phpMyAdmin login and do not change the panel's own database connection.

If you later change the login mode or the custom credentials, just click **Save Settings** and reopen phpMyAdmin; there is no need to disable and re-enable it.

## Step 2: The phpMyAdmin page

The dedicated page opens from the **phpMyAdmin** item in the sidebar **System** group, or with the **Open phpMyAdmin page** button on the settings card:

{{< panel-shot "phpmyadmin-page" "Step 2: The phpMyAdmin page" >}}

- When it is enabled and supported and you are signed in with full access, phpMyAdmin loads inside the page with no second login; Rebecca has already signed in with the configured account.
- When the panel is in dark mode, phpMyAdmin opens with the dark **Blueberry** theme; in light mode it keeps its default theme.
- If it is not enabled yet, the page shows "phpMyAdmin is disabled" and asks you to install and enable it from Settings.
- If the database is SQLite, the page states that phpMyAdmin is available only for MySQL or MariaDB installations.
- If you are signed in as a sudo admin, the page shows "Full access required", even when phpMyAdmin is enabled and you hold the phpMyAdmin permission.
- The embedded login session lasts six hours; if an external tab stops working after a while, reopen it from the settings card or the panel page to create a fresh session.

## Disabling

Click **Disable** on the same settings card. This:

- Stops phpMyAdmin from opening inside the panel and invalidates existing embedded login sessions immediately; already-open tabs stop working too.
- Leaves the installed packages (`php-fpm`, `php-mysql`, and `phpmyadmin`) on the server; they are not removed, and the database is untouched. Re-enabling is therefore faster.

## Limits

- Imports and file uploads of up to about **1 GB** are supported.
- The PHP time limit is lifted for long queries and imports so operations are not cut off midway; speed and success still depend on server resources and database size, and a very large import still takes time.

## Enabling from the command line

On the server itself, with root access, you can also run the installation from the command line:

```bash
rebecca enable-phpmyadmin --path /phpmyadmin/
```

Without `--path`, you are prompted for the path. This command installs the same packages but does not change the enabled state in the panel; afterwards, click **Install and enable** once on the settings card so the panel also treats phpMyAdmin as enabled and its page opens. Likewise, use the panel's **Disable** button to turn it off, so embedded sessions are invalidated too.

## Security

{{< callout type="warning" >}}
Automatic login means anyone who reaches a full-access admin session gets the full power of the configured database account with no second password. Keep full-access accounts few and secure, serve the panel over HTTPS, and disable phpMyAdmin when you do not need it.
{{< /callout >}}

- Even in the default mode you have full power over the panel database: editing or deleting records directly bypasses the panel's logic and can corrupt data. Back up the panel before any direct change.
- A custom `root` account means full control over every database on the server, including dropping them. Use it only when you genuinely need the other databases.
- The login credentials are kept on the server itself for the automatic login; restrict access to the server's files and shell, and treat panel database backups as sensitive too.

## Troubleshooting

- **"phpMyAdmin is available only for MySQL or MariaDB installations"**: the panel database is SQLite, which phpMyAdmin does not support, and the enable button stays disabled. If you are sure the database is MySQL or MariaDB and still see this message, check the sudo admin's phpMyAdmin permission.
- **"Full access required"**: you are signed in as a sudo admin. Enabling is possible with the phpMyAdmin permission, but opening phpMyAdmin and the automatic login require full access.
- **Install error while enabling**: if installing the packages on the server fails, the panel shows a 502 error together with the install command's output. Check root access, the server's connection to the package repositories, and the `php-fpm` service, then try again; a failed enable does not mark the panel state as enabled.
- **Custom credentials not applied**: most likely you did not click **Save Settings** before enabling, or you left the username empty, in which case the Rebecca database account is used. Enter the values, save, and reopen phpMyAdmin.
- **Dark theme not applied**: the Blueberry theme is downloaded during enabling, and if that download fails, enabling still succeeds but the dark theme is unavailable. Check the server's connection and run **Install and enable** once more.
