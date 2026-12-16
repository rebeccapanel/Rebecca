---
title: "Quick start"
weight: 0
description: "From a fresh panel to a working user in six steps: an inbound, a host, a service, a user, and the link you hand over."
adminOnly: true
---

**Goal of this page:** by the end of it you will have one working account: a user who can paste a link into an app and connect. It takes about ten minutes and assumes the panel is installed and you can sign in; if not, start with [Installation](../installation/). Read the [Overview](../) first if the words *inbound*, *host* and *service* are new, because this page applies them one by one.

You will build the chain from the server outward:

{{< rb-flow >}}
Inbound | Where the server listens
Host | The address the client is told
Service | The plan that holds the host
User | The account with a limit
Link | What you hand over
{{< /rb-flow >}}

## Step 1: Create an inbound {#step-inbound}

An inbound is the server's side of a connection. Open **Inbounds** and click **Add inbound**.

{{< panel-shot "inbounds-add-basic" "Step 1: Add inbound with Basic settings for a new VLESS inbound" >}}

1. Give it a **Tag**, for example `main-vless`. The tag is unique and cannot be changed later.
2. Leave **Protocol** on **VLESS** for a first test, or pick the protocol your users' apps support. The **Port** is filled with a random one; the **Random** button picks another. Avoid ports that are blocked on your server's network.
3. Fill the **security** and **transport** sections that appear. A first test usually works with TCP and TLS or REALITY; [Inbounds](../admin/inbounds/) explains every option when you are ready to tune it.
4. On the **Targets** tab keep **Default**, which means the master server. At least one target is required.
5. Click **Create**. The panel validates the configuration, saves it and starts it. It also creates a **default host** for the inbound, which you will look at next.

## Step 2: Check the host {#step-host}

A host is what the client is told to connect to. Open the **Hosts** tab and find the one that was just created.

{{< panel-shot "hosts-add-dialog" "Step 2: The host's Basic information: inbound, remark, address and port" >}}

1. **Remark** is the name users see in their app, for example `Germany`.
2. **Address** must be a domain or IP that reaches this server. Use your domain, or a node's address later.
3. Leave **Port** empty to use the inbound's port, or set a public port when something such as a reverse proxy forwards to the inbound.
4. Click **Save**. The host is **Active**.

A host reaches users only when it is in a service, which is the next step.

## Step 3: Create a service {#step-service}

A service is a plan: an ordered set of hosts. Open **Services** and click **New Service**.

{{< panel-shot "services-create-dialog" "Step 3: Create Service with Details, Admins and Hosts tabs" >}}

1. On **Details**, enter a **Name** such as `Standard`.
2. On **Admins**, tick the admins who may use this service. Sudo and full-access admins already see every service.
3. On **Hosts**, click the host you checked under **Available Hosts** to move it to **Selected Hosts**. A service needs at least one host. With several, drag them into the order users should see them.
4. Click **Create**. Nothing is saved before this click.

## Step 4: Create a user {#step-user}

Open **Users** and click **Create User**.

{{< panel-shot "users-create-dialog" "Step 4: Create user with username, data limit, expiry and service" >}}

1. Type a **Username**, or use the generate button.
2. Set the **Data Limit** and an **Expiry Date**. Leave them empty for unlimited.
3. Choose the **Service** you just made. It is required, and a service with no hosts is shown as disabled with **No hosts**.
4. Click **Create**.

If the user should start counting only after the first connection, use the **On Hold** button next to the expiry date. See [On-hold user](../users/on-hold/).

## Step 5: Hand over the link {#step-link}

Right after creation the **QR Code** dialog opens with a **Subscription link** and the **Configs**. Copy the link or show the QR code. Later you can find both again in the users table row icons. The user pastes the link into a client app, which downloads the configs and connects.

## Step 6: Test it yourself {#step-test}

Before you give the link to anyone, use it once:

1. Open the subscription link in the client app on your own phone or computer.
2. Connect, then open a website that shows your IP address. It should show the server's address.
3. Back in the panel, open the user and check that the user’s **Traffic** moved.

## If it does not work {#if-it-fails}

| Symptom | What to check |
| --- | --- |
| The link opens but the list of configs is empty | The user's service must contain an enabled host. A service without one is marked **Broken**. |
| The configs appear, but connecting fails | The host address must reach the server and the port must be open in the server's firewall. Check **Diagnostics** and the inbound's **Targets**. |
| The app shows one strange config with a message | The user is expired, limited or disabled: see [Subscription placeholders](../admin/subscription-placeholders/). |
| Connecting works but no traffic is counted | Check the user's status and the node that carried the connection in **Nodes**. |

More cases are in [Troubleshooting](../troubleshooting/).

## What to do next {#next}

- Add a second location with a [node](../admin/nodes/) and put its host into the same service. Existing links offer both.
- Set up [Telegram backups](../admin/telegram-backup/) before you have real customers, and read [Backup, restore and moving servers](../backup-restore/).
- Turn on two-factor authentication for yourself: [Security](../security/).
- Learn the everyday jobs: [Renew a user](../users/renew-user/) and [Bulk actions](../users/bulk-actions/).
