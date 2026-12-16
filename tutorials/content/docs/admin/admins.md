---
title: "Admins"
weight: 4
description: "Create admins, set their role and limits, fine-tune their permissions, and manage their API keys."
adminOnly: true
---

<span id="section-admins-page"></span>

On the **Admins** page you create the panel's administrator accounts and set each one's role, data and user limits, expiry date, allowed services, and detailed permissions.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/admins">Go to Admins</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/admins" data-session-key="openCreateAdmin" data-session-value="true">Create admin</a></p>

## Step 1: Overview and the admin list {#section-admins-page-intro}

{{< panel-shot "admins-list" "Step 1: Overview and the admin list {#section-admins-page-intro}" >}}

1. The band at the top summarizes the state: the **Total** number of admins, the leaders for **Top usage**, **Most users**, and **Most online**, and the counts by status (**Active**, **Expired**, **Limited**, **Disabled**) and by role.
2. Use search and the filters to find an admin quickly.
3. **Add admin** opens the create dialog (step 3).
4. The table shows each admin's status, **Group**, **Role**, active and online users, number of services, **Traffic**, **Remaining traffic**, and **Expire**. Expand a row to see more detail for that admin.

## Step 2: Admin roles {#section-admins-page-guide}

The role sets an admin's baseline access level, and the **Permissions** tab refines it (step 4). See [Admin roles](../roles/) for a full comparison.

### Full access {#section-admins-page-role-full-access}

Complete control of the panel, including managing other sudo admins and the sensitive settings. Reserve it for the owner or primary administrator, keep the count low, and protect it with a strong password and two-factor authentication (2FA).

### Sudo {#section-admins-page-role-sudo}

Extended operational access, including advanced settings and admin management, without full ownership. Suited to senior technical or support staff.

### Reseller {#section-admins-page-role-reseller}

A seller with defined data and user limits. Besides their own users, a reseller can create and manage their own admins.

### Standard {#section-admins-page-role-standard}

The most limited level; manages only their own users and sees only the sections you enable for them. Suited to constrained support staff or trainees.

## Step 3: Create an admin — Details tab

Click **Add admin**. The dialog has two tabs, **Details** and **Permissions**; when you edit an admin, a **History** tab also shows their change history.

{{< panel-shot "admins-add-details" "Step 3: Create an admin — Details tab" >}}

1. Enter the admin's **Username** and **Password**.
2. Optionally set a **Group** and **Tags** to organize the admin, and enter their **Telegram ID**.
3. Choose the **Admin role**: **Standard**, **Reseller**, **Sudo**, or **Full access**.
4. Set the **Data limit** and **Users limit**; leave either empty for no limit. Turn on **Use per-service traffic limits** to set a separate limit per service.
5. Set **Admin expire** if the account should expire.
6. Under **Services**, select the services this admin may manage; **Select all services** selects them all. Assigning a service that no longer exists is rejected, so refresh the list if a service was just deleted.
7. Click **Add admin** to finish.

## Step 4: Set permissions

The **Permissions** tab controls the admin's behavior beyond their role:

{{< panel-shot "admins-add-permissions" "Step 4: Set permissions" >}}

1. **User capabilities**: what the admin may do with their users — create and delete users, reset usage, **Revoke access**, create on-hold users, allow unlimited data or expiry, and more. The **Max data per user**, **Min data per user**, **Maximum speed per user**, and **Maximum IP limit per user** caps also live here. **Reset to defaults** restores the default values.
2. **Self permissions**: what the admin may do in their own account, such as changing their password and managing API keys, login sessions, 2FA, subscription placeholders, and MyHosts (**Customize own hosts (MyHosts)**, `self_myhosts`). For standard and reseller admins, MyHosts is on by default while **Manage own placeholders** is off and must be granted explicitly; MyHosts applies only to non-global admins, since sudo and full-access admins edit the main hosts directly. **Require two-factor authentication** makes 2FA mandatory for them.

The edit-permissions dialog for an existing admin shows more groups:

{{< panel-shot "admins-permissions" "Step 4: Set permissions" >}}

3. **Sudo access**: node operations, Xray and inbounds, panel and subscription settings, backup and maintenance operations, and phpMyAdmin.
4. **Admin management**: viewing admins, creating or editing them, managing sudo admins, and managing admin sessions and 2FA.
5. **Section access**: which panel sections the admin sees, such as Usage, Admins, Services, Hosts, Nodes, Integrations, and Xray.

## Step 5: Row actions

From each row's actions menu in the admin table you can:

- Enable or disable the admin; disabling requires a reason.
- Delete the admin.
- Reset their usage, or add to their data limit with **add traffic**.
- Generate a new password for them.
- Manage their login sessions and 2FA under **Sessions and 2FA**.
- Manage their API keys (step 6).

{{< callout type="info" >}}
After raising limits or resetting usage, re-enable the admin if they are still disabled.
{{< /callout >}}

## Step 6: Admin API keys

An API key authenticates as that admin; use one for integrations and scripts instead of the password.

{{< panel-shot "admins-api-keys" "Step 6: Admin API keys" >}}

1. Choose the **Lifetime** of the new key and click **Create API key**.
2. The list shows each key's creation date, expiry, and last use; revoke any key that is no longer needed.

Treat an API key like a password: do not share it, and create a separate key per integration so revoking one does not break the others.
