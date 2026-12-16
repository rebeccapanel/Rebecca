---
title: "Create user"
weight: 3
description: "Create a user with a service, data limit, expiry, and the limits you need, then hand over the link or QR code."
---

<span id="section-create-user"></span>

On the Users page, click **Create User** to open the **Create new user** dialog. The dialog has no status field and no inbound picker; **Service** is required, and the shared connection settings come from that service.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/users">Open users</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/users" data-session-key="openCreateUser" data-session-value="true">Create user</a></p>

## Step 1: User details and limits

{{< panel-shot "users-create-dialog" "Step 1: User details and limits" >}}

1. **Username**: type a username (3 to 32 characters: letters, digits, `.`, `_`, `@`, `-`; uniqueness ignores letter case), or use the generate button for a random one.

2. **Data Limit**: enter the quota cap and pick its unit: **MB**, **GB**, or **TB**.

3. **IP limit** and **Speed limit**: set the maximum number of unique IPs and the maximum speed in Mbps; leaving either empty (or `-` for the IP limit) means unlimited. Each field appears only when your permissions allow managing it.

4. **Expiry Date**: pick the expiry date with **Select date**, or use the **+1 month**, **+3 months**, and **+1 year** quick options. Leaving it empty means no expiry. The **On Hold** button sits next to this field; pressing it replaces the date with **Expires in (days)** (Step 2).

5. **Service**: choose a service. This field is required and the user cannot be created without it; a service with no hosts is shown disabled as **No hosts** and cannot be picked. A summary of the selected service (description, host and user counts) appears under the field. If you are a non-privileged admin with exactly one service, the field is hidden and that service is used automatically.

## Step 2: Create an on-hold user

To start the validity timer only on the user's first connection, press the **On Hold** button next to the expiry field (press it again to go back to a fixed date):

{{< panel-shot "users-create-on-hold" "Step 2: Create an on-hold user" >}}

1. **Expires in (days)**: enter the validity in days after the first connection, or use one of the **7D** to **365D** preset chips. This number is not a deadline to connect by; nothing counts down until the user connects. See [On-hold user](../on-hold/) for details.

## Step 3: Optional settings and save

1. **Periodic Usage Reset**: shown only when a **Data Limit** is set. If needed, reset usage automatically **Daily**, **Weekly**, **Monthly**, or **Annually**; **No** means no periodic reset.

2. **Auto Renew**: open the Auto Renew collapsible to renew the subscription automatically when time or quota runs out. Its fields are explained in the [User dialog guide](../../reference/dialogs/).

3. **Other info**: the Other info collapsible holds **Group**, **Tags**, **Note**, **Telegram ID**, and **Contact number**. A short note makes the plan type and account owner clear later.

4. Click **Create User** to create the account. A custom credential key cannot be set while creating; if your permissions allow it, set one afterwards in the edit dialog with the **Custom key** switch (see [Renew user](../renew-user/)).

## Step 4: Hand over the link or QR code

Right after creation, the **QR Code** dialog opens by itself with **Subscription link** and **Configs** tabs, so you can hand the account over immediately. Later, the same link and configs are available from the row icons in the users table or from the **Links** tab of the edit dialog; see [Get a single config](../single-config/).

{{< callout type="info" >}}
Search for the username on the Users page before creating, so you do not create a duplicate account. If no service is available to select, a service must first be created and assigned to your account.
{{< /callout >}}
