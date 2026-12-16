---
title: "External apps"
weight: 6
description: "Deploy isolated PHP or static web applications, such as MirzaBot or Faoxima, through Rebecca with their own domain certificate, database, and settings."
adminOnly: true
---

**External Apps** lets you run a Telegram bot or web application directly on the panel server, without Apache and without a separate server. **MirzaBot**, **Faoxima**, and **AmoBot** install and run automatically, in any number. You can also host a custom **PHP**, **Node.js**, or **static HTML** project. Each application has its own domain and certificate and runs isolated from the others.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/external-apps">Open External Apps</a></p>

## Requirements

- A binary installation of Rebecca. External Apps do not work with SQLite.
- A MySQL or MariaDB server. Each application can have its own database on that server.
- A currently valid managed SSL certificate for the application's domain (status **active** or **expiring**). It does not need **Use for panel and subscriptions** to be listed or selected here; but for the application to be reached over HTTPS with that certificate, turn that switch on in [SSL certificates](../ssl-certificates/), unless the certificate configured in ENV already covers the domain. If you do not have a certificate, create it first there.

## Step 1: Open External Apps

Open **External Apps** from the **System** menu. The list shows each application's name, domain, runtime, and status. To create a new application, click the create button to open the **Deploy application** dialog.

{{< panel-shot "external-apps-list" "Step 1: Open External Apps" >}}

1. **Application name** shows the application's name and its internal identifier.
2. **Domain and SSL certificate** shows the domain the application is served on.
3. **Runtime** shows the execution type, such as PHP, Node, or a bot template such as MirzaBot.
4. **Status** shows whether the application is enabled or disabled.

## Step 2: Choose a template and domain

In the **Deploy application** dialog, first choose the template and domain. The example below installs MirzaBot; Faoxima follows the same steps.

{{< panel-shot "external-apps-deploy-mirzabot" "Step 2: Choose a template and domain" >}}

1. **Template**: choose one of the four options: **MirzaBot (latest version)**, **Faoxima (latest source)**, **AmoBot (latest release)**, or **Custom PHP / HTML project**.
2. **Domain and SSL certificate**: select the domain from the currently valid managed certificates (**active** or **expiring**); certificate alternative names (SANs) can also be selected, and a certificate is listed even when **Use for panel and subscriptions** is off. If you do not have a suitable certificate, use **Open SSL Manager** to create one, then return to this dialog. (The hint under this field still mentions SNI serving; the list itself no longer requires it.)
3. **Telegram bot token**: enter the bot token from BotFather. Treat the token like a password and do not share it.
4. **Telegram admin ID**: enter the numeric Telegram ID of the bot administrator.
5. If you already have an SQL backup of the bot, turn on **I have an existing MirzaBot SQL backup** (or the matching Faoxima option) and upload the backup file so the existing data is imported during installation.
6. Click **Deploy** to start the installation.

{{< callout type="warning" >}}
If a database password is shown while you create the application, save it before closing the dialog. Rebecca does not store it for later display.
{{< /callout >}}

## Step 3: Install AmoBot

For AmoBot you set a username and password for the AmoBot management panel instead of an admin ID:

{{< panel-shot "external-apps-deploy-amobot" "Step 3: Install AmoBot" >}}

1. Choose the **Template** and **Domain and SSL certificate** as in step 2.
2. **Telegram bot token**: enter the AmoBot bot token.
3. **Panel username**: set the username for signing in to the AmoBot panel.
4. **Panel password**: set the password for the AmoBot panel. It must be at least 8 characters.
5. Click **Deploy**. Installing AmoBot can update PHP on this server. After it finishes, open the application link and sign in to the AmoBot panel with the username and password you set.

## Step 4: Custom PHP, Node.js, or HTML project

Choose **Custom PHP / HTML project** to host your own project:

{{< panel-shot "external-apps-deploy-custom" "Step 4: Custom PHP, Node.js, or HTML project" >}}

1. Set **Template** to **Custom PHP / HTML project** and select the **Domain and SSL certificate**.
2. **Application name**: choose a clear name for the application; it is what the application list shows.
3. **Runtime**: choose **PHP**, **Node.js**, or **Static HTML**.
4. **Project ZIP (optional)**: upload a ZIP archive of the project. The ZIP is optional; without it the application is still created and you can add files later from the file manager.
5. **Create a dedicated MySQL / MariaDB database**: keep this on if the project needs a database, so a separate database and user are created for the application.
6. Click **Deploy**.

### Project ZIP rules

- `index.php` or `index.html` must be at the root of the archive.
- Without a ZIP, the application starts empty and you add files later with **Files**.

## Step 5: Manage an application

Each application's menu gives you the management actions:

{{< panel-shot "external-apps-actions-menu" "Step 5: Manage an application" >}}

1. **Settings**: routing and limits for the application (step 6).
2. **Domains**: manage the application's domains.
3. **Open**: open the application in the browser. For bots, **Open bot** also opens the bot itself in Telegram.
4. **Disable**: turn the application off without deleting its files. Use the enable action in the same menu to turn it back on.
5. **Delete**: remove the application and its files. You can keep the dedicated database and database user; the SSL certificate is always kept.

The icons next to each row give quick access to the database backup, file manager, and PHP settings:

- **Files** opens the file manager, which fills the available dialog space; on narrow screens its navigation pane is hidden so the file list and editor keep the width. Text files such as PHP, HTML, CSS, JavaScript, JSON, and SQL open in the editor. Folders cannot be downloaded.
- **PHP settings** adjust resource limits, timeouts, memory, and upload sizes within safe bounds. Security and isolation directives are locked, and an invalid change is rolled back automatically.
- **Download SQL backup** exports the application's database.
- **Update** is available for MirzaBot. It replaces the application files and keeps `config.php`, the database, and Rebecca's secrets.

{{< callout type="warning" >}}
Download the application's SQL backup and take a panel backup from the Dashboard before you update or delete an application. Deleting removes the application files.
{{< /callout >}}

## Step 6: Application settings

The **Application settings** dialog controls routing, error handling, and limits:

{{< panel-shot "external-apps-app-settings" "Step 6: Application settings" >}}

1. **Default document**: the file served at the application's root, such as `index.php` or `public/index.php`. The file must already exist.
2. **Route missing paths to the default document**: enable this for front-controller applications and SPAs that handle paths such as `/users/42` themselves.
3. **Custom 404 document**: an optional HTML file for 404 errors, such as `404.html` or `errors/404.html`.
4. **Request body limit (MiB)**: the largest accepted request or upload, in MiB.
5. **Static asset cache (seconds)**: how long browsers cache static files such as CSS, JavaScript, and images, in seconds. Use 0 to disable browser caching; HTML is always revalidated.
6. Click **Save**.

## How applications run

- Static applications do not run a background process.
- PHP applications start PHP-FPM workers when they receive requests and stop them after they are idle.
- Each application has its own Unix user and socket, so applications do not share their files or processes.
- Several Telegram bots can share one domain when each bot uses its own webhook path.
