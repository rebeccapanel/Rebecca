---
title: "Admins"
weight: 4
description: "Create admins, set their role and limits, fine-tune their permissions, and manage their API keys."
adminOnly: true
---

<span id="section-admins-page"></span>

On the **Admins** page you create the panel's administrator accounts and set each one's role, data and user limits, expiry date, allowed services, and detailed permissions. This page opens only for an admin who has the **Admins** section access (`sections.admins`); the **Sudo** and **Full access** roles have it by default.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/admins">Go to Admins</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/admins" data-session-key="openCreateAdmin" data-session-value="true">Create admin</a></p>

## Step 1: Overview and the admin list {#section-admins-page-intro}

{{< panel-shot "admins-list" "Step 1: Overview and the admin list {#section-admins-page-intro}" >}}

1. The summary band at the top of the page shows the overall state: the total number of admins (**Total**), the admin with the highest usage (**Top usage**), the admin with the most users (**Most users**), the most online users (**Most online**), and the counts of admins by status (**Active**, **Expired**, **Limited**, **Disabled**) and by role.

2. Use search, the role and status filters, and sorting (including by usage and limit) to find the admin you want quickly.

3. The **Add admin** button opens the create-admin dialog (step 3).

4. The table shows each admin's status, **Group**, **Role**, active and online users, number of services, usage (**Traffic**), **Remaining traffic**, and expiry time (**Expire**). Expanding a row shows more detail for that admin.

## Step 2: Admin roles {#section-admins-page-guide}

The role sets an admin's baseline level and scope of view, and it can be refined on the **Permissions** tab (step 4). A comparison and full description of each role is on the [Admin roles](../roles/) page.

| Role | Scope of view | Summary |
| --- | --- | --- |
| **Standard** — `standard` | Only their own users and assigned services | The lowest access level; for constrained support staff or trainees |
| **Reseller** — `reseller` | Their own users, assigned services, and sub-admins | A seller with data and user limits who creates sub-admins (Premium only, see below) |
| **Sudo** — `sudo` | Global: all users and services | Broad operational access and admin management, but subject to their own limits and permission keys |
| **Full access** — `full_access` | Global: everything | Unlimited control of the panel; only for the owner or primary administrator, and keep the count low |

The **Sudo** and **Full access** roles are "global" and see all users; **Standard** and **Reseller** admins manage only their own users in the services assigned to them.

{{< callout type="warning" >}}
Resellers are available only in Rebecca Premium and do not exist in the free (open-source) build — there the role is disabled and marked 'Coming soon'. Even in Premium, resellers work only while a valid license key is active; enter the key in Settings, on the Panel tab under License.
{{< /callout >}}

## Step 3: Create and edit an admin — Details tab

Click **Add admin**. The create-admin dialog has two tabs: **Details** and **Permissions**; when you edit an admin, a **History** tab also shows their change history.

{{< panel-shot "admins-add-details" "Step 3: Create an admin — Details tab" >}}

1. **Username**: at least 3 characters. It cannot be changed when editing.

2. **Password**: at least 6 characters. When editing, leaving it empty keeps the current password.

3. Set the **Group** and **Tags** to organize the admin, and their **Telegram ID**, if needed.

4. Choose the **Admin role** from **Standard**, **Reseller**, **Sudo**, and **Full access**. The **Full access** option is visible only if you yourself have full access; no other role can create a full-access admin. In the free build, the **Reseller** option is disabled and marked **Coming soon**.

5. Set the **Data limit** and **Users limit**; leaving either empty means no limit. The users limit counts active and on-hold users together. With **Use per-service traffic limits** you set a separate data and user limit for each service; exhausting one service's limit closes only that service, and the admin's other services keep working.

6. Set **Admin expire** if needed; the **+1m**, **+3m**, and **+1y** quick buttons add one month, three months, or one year to the date.

7. Choose the traffic accounting mode: by **Used traffic** or by **Created traffic**. In created-traffic mode, the total volume the admin has given to their users is counted. **Show user traffic** determines whether the admin sees their users' usage, and **Delete cap** prevents bypassing the limit by deleting a high-usage user (step 8).

8. Under **Services**, select the services this admin is allowed to manage; **Select all services** selects all services. Assigning a service that no longer exists is rejected, so refresh the list if a service was just deleted.

9. **Private note** is visible only when editing and only to sudo and full-access admins; the admin themselves does not see it.

10. Finally, click **Add admin**. To edit, choose **Edit** from the row's actions menu (step 5).

{{< callout type="warning" >}}
**Changing the role does not reset the permission keys.** If you change an admin's role, their previous permissions stay exactly as they were; to apply the new role's default template, click **Reset to defaults** on the **Permissions** tab and then review the keys.
{{< /callout >}}

## Step 4: Set permissions

On the **Permissions** tab you configure the admin's behavior beyond their role. In the create and edit dialog, a **Standard** admin shows only the **User capabilities** and **Self permissions** groups; the broader groups (**Admin management**, **Section access**, and **Sudo access**) are available in the **Edit permissions** dialog from each row's actions menu. A **Full access** admin's permissions are always complete and read-only and cannot be edited.

{{< panel-shot "admins-add-permissions" "Step 4: Set permissions" >}}

{{< panel-shot "admins-permissions" "Step 4: Set permissions" >}}

### Panel UI defaults vs API defaults

{{< callout type="warning" >}}
**The defaults when creating from the panel UI are not the same as the backend defaults (creating via the API).** A standard, reseller, or sudo admin created from the panel UI gets **Delete user** (`delete`) and **Reset usage** (`reset_usage`) on, and a standard/reseller admin gets the **Hosts** section (`sections.hosts`) off. In contrast, an admin created via the API without specifying permissions gets delete and reset usage off (even for sudo), and a standard/reseller admin gets the Hosts section on. After creating any admin, be sure to check these three keys in particular — **Hosts, Delete user, and Reset usage**.
{{< /callout >}}

In the tables below, the "Default" column shows the role template value: first for **Standard/Reseller**, then for **Sudo**. Wherever the panel UI and API values differ, both are written out. A **Full access** admin forcibly has all permissions and bypasses every key. The ⚠️ mark means the permission is sensitive and you should be sure before granting it.

Basic note: to **view and edit their own users**, an admin needs no separate permission; the keys below control actions beyond that.

### User capabilities

The scope of this group for standard and reseller admins is their own users; sudo and full-access admins apply it to all users.

| Permission | What it allows | Default (Standard/Reseller; Sudo) |
| --- | --- | --- |
| Create user — `create` | Creating a new user in the assigned services | On; on |
| ⚠️ Delete user — `delete` | Completely deleting a user and their data | Panel UI on, API off; Panel UI on, API off |
| ⚠️ Reset usage — `reset_usage` | Zeroing a user's usage, separately from the periodic schedule | Panel UI on, API off; Panel UI on, API off |
| Periodic Usage Reset — `periodic_usage_reset` | Setting an automatic periodic usage-reset schedule for a user | On; on |
| Revoke access — `revoke` | Revoking a user's subscription link and current keys and issuing replacements | On; on |
| Create on-hold — `create_on_hold` | Creating a user whose expiry countdown starts at the first connection | On; on |
| ⚠️ Allow unlimited data — `allow_unlimited_data` | Giving a user unlimited data; the admin's own data limit still applies separately | On; on |
| ⚠️ Allow unlimited expire — `allow_unlimited_expire` | Creating a user with no expiry date | On; on |
| Access next plan — `allow_next_plan` | Setting a user's next plan after their data or time runs out | On; on |
| ⚠️ Use advanced actions — `advanced_actions` | Bulk operations on users, including cleanup and bulk deletion | On; on |
| Set user flow — `set_flow` | Changing a user's connection flow; sudo and full-access admins can always do this, so turning it off has no effect for them | Off; on |
| Custom key — `allow_custom_key` | Setting a custom key/identifier for a user instead of the generated value; sudo and full-access admins can always do this, so turning it off has no effect for them | Off; on |
| Manage user speed limits — `manage_speed_limit` | Setting each user's speed limit, within the numeric cap below | On; on |
| Manage user IP limits — `manage_ip_limit` | Setting each user's simultaneous IP limit, within the numeric cap below | On; on |

The four numeric caps in this group apply when creating and editing users; leaving any of them empty means no cap, and all of them are empty by default:

| Cap | Effect |
| --- | --- |
| Max data per user — `max_data_limit_per_user` | The most data the admin can give one user; cannot be set while "Allow unlimited data" is on |
| Min data per user — `min_data_limit_per_user` | The least data a created or edited user must have; must not exceed the maximum |
| Maximum speed per user — `max_speed_limit_per_user` | The highest speed limit that can be set for each user (Mbps) |
| Maximum IP limit per user — `max_ip_limit_per_user` | The highest simultaneous IP limit that can be set for each user |

### Admin management

This group determines what an admin can do with other administrator accounts. Standard and reseller admins have none of them by default; a reseller manages their own sub-admins from the reseller page, not from this group.

| Permission | What it allows | Default (Standard/Reseller; Sudo) |
| --- | --- | --- |
| View admins — `can_view` | Seeing the admin list and admin details | Off; on |
| ⚠️ Create or edit admins — `can_edit` | Creating a new admin and editing existing admins; with this permission a **Sudo** admin can also be created, but creating **Full access** is only for full access itself | Off; on |
| Manage sudo admins — `can_manage_sudo` | Editing, disabling, and deleting sudo admins; without it, a sudo admin is untouchable for others | Off; off |
| Manage admin sessions — `manage_sessions` | Seeing and closing other admins' login sessions | Off; off |
| ⚠️ Manage admin 2FA — `manage_2fa` | Setting up or removing other admins' 2FA and making it mandatory; removing someone else's 2FA opens the way into their account | Off; off |

### Section access

This group determines which panel sections the admin sees. Most of these keys only control the panel UI display and do not by themselves block API calls; the exceptions (Hosts and Xray) are noted in the table. So to truly close off a capability, also turn off its corresponding operational permission.

| Permission | What it allows | Default (Standard/Reseller; Sudo) |
| --- | --- | --- |
| Usage — `sections.usage` | Seeing the usage analytics section | Off; on |
| Admins — `sections.admins` | The Admins page opening for this admin | Off; on |
| Services — `sections.services` | Seeing the Services section; creating, editing, and deleting services additionally requires the Sudo or Full access role, so a standard admin with this key can view their assigned services but cannot save changes | Off; on |
| ⚠️ Hosts — `sections.hosts` | Seeing and editing the panel's global hosts; this key is also enforced in the backend and its scope is global, not only the admin's own services | Panel UI off, API on; on |
| Nodes — `sections.nodes` | Seeing the Nodes section | Off; on |
| Integrations — `sections.integrations` | Seeing the Integrations section | Off; on |
| Xray — `sections.xray` | Seeing the Xray section; this key is also enforced in the backend for Xray insights, where a non-global admin sees only their own users' IPs | Off; on |

### Self permissions

This group controls what an admin does on their own account.

| Permission | What it allows | Default (Standard/Reseller; Sudo) |
| --- | --- | --- |
| Access MyAccount — `self_myaccount` | Their own account page opening | On; on |
| Change own password — `self_change_password` | Changing their own password | On; on |
| ⚠️ Manage own API keys — `self_api_keys` | Creating and revoking API keys for themselves; an API key and a JWT token bypass 2FA, so this key creates a way in without the second step | On; on |
| Manage own login sessions — `self_sessions` | Seeing and closing their own login sessions | On; on |
| Manage own 2FA — `self_2fa` | Enabling or disabling 2FA on their own account | On; on |
| Manage own placeholders — `self_placeholders` | Managing their own subscription placeholders | Off; on |
| Customize own hosts (MyHosts) — `self_myhosts` | Renaming, reordering, and hiding hosts for their own users in MyHosts; it only affects non-global admins, since sudo and full-access admins edit the main hosts directly | On; on (ineffective for sudo) |

The **Require two-factor authentication** option is separate from these keys and makes two-step login mandatory for that admin.

### Sudo access

This group only affects the **Sudo** role: a full-access admin bypasses all of them, and turning these keys on for a standard or reseller admin has no effect. Every sudo gets all of these areas on by default; to constrain a sudo, turn off the unnecessary areas.

| Permission | What it allows | Default (Standard/Reseller; Sudo) |
| --- | --- | --- |
| ⚠️ Node operations — `sudo.nodes` | Creating, editing, deleting, and operating on nodes | Off and ineffective; on |
| ⚠️ Xray and inbounds — `sudo.xray` | Changing the Xray configuration and inbounds | Off and ineffective; on |
| ⚠️ Panel settings — `sudo.settings` | Changing panel settings; this area also writes subscription and Telegram settings and bypasses the "Subscription settings" area | Off and ineffective; on |
| Subscription settings — `sudo.subscriptions` | Changing subscription settings | Off and ineffective; on |
| ⚠️ Backup operations — `sudo.backups` | Creating, downloading, and restoring backups | Off and ineffective; on |
| ⚠️ Maintenance operations — `sudo.maintenance` | Panel and system maintenance operations | Off and ineffective; on |
| phpMyAdmin — `sudo.phpmyadmin` | The phpMyAdmin area in the permission settings; however, opening phpMyAdmin is only for full-access admins, and this key alone does not open it | Off and ineffective; on |
| Notes on admins, hosts and inbounds — `sudo.notes` | Seeing and writing notes on admins, hosts, and inbounds | Off and ineffective; on |

Two capabilities have no sudo area and are only for **Full access**: the **HAProxy** interface and the **Diagnostics** page. **Notification rules** are likewise only in full access's hands.

## Step 5: Actions on each admin

From each row's actions menu in the admin table you can:

| Action | Description |
| --- | --- |
| **Edit** | Open the edit dialog with the Details, Permissions, and History tabs |
| **History** | See that admin's change history |
| **Edit permissions** | Edit all permission groups, including the broader groups not shown in the create dialog for a standard admin. Careful with **Reset to defaults** in this dialog: it loads the standard-admin template for every role, so for a sudo admin it also switches off the admin-management, section, and sudo-access groups — review every group before saving |
| **Reset usage** | Zero the admin's recorded usage |
| **Sessions and 2FA** | Manage their login sessions and two-factor authentication (step 7) |
| **API keys** | Create and revoke their API keys (step 6) |
| **Reset deleted-user usage** | Zero the deleted-user usage counter, to free up the delete cap |
| **Enable / Disable** | Entering a reason is mandatory when disabling, and that admin's users are also disabled |
| **Add traffic** | Add a preset amount to the admin's data limit |
| **Generate new password** | Create a new password that is shown only once |
| **Delete** | Delete the admin after confirmation |

These actions are available for each row only if you are allowed to manage that admin: managing your own account is always possible, a **Full access** admin is protected from others, and handling a **Sudo** admin requires the **Manage sudo admins** permission (`can_manage_sudo`).

{{< callout type="info" >}}
After raising the limits or resetting usage, if the admin is still disabled, enable them again. If their data limit or time is still exhausted, enabling will not go through and you must first raise the limit.
{{< /callout >}}

## Step 6: Admin API keys

An API key authenticates as that admin; use one for integrations and scripts instead of the password. The **API keys** dialog opens from each row's actions menu, and only a sudo or full-access admin can manage another admin's keys; no key is created for a full-access admin. Every admin with the **Manage own API keys** permission (`self_api_keys`) also manages their own keys.

{{< panel-shot "admins-api-keys" "Step 6: Admin API keys" >}}

1. Choose the **Lifetime** of the new key: 1, 3, 6, or 12 months, or forever; then click **Create API key**.

2. The created key is shown only once; store it in a safe place right then.

3. The list of existing keys shows each key's creation date, expiry, and last use. Revoking a key is immediate, and any integration using it stops working that instant.

An API key is like a password and bypasses two-factor authentication; do not give it to others, and create a separate key for each integration so revoking it does not disrupt the rest.

## Step 7: Sessions and two-factor authentication

The **Sessions and 2FA** dialog opens from each row's actions menu. Managing other admins' sessions and 2FA requires the **Manage admin sessions** (`manage_sessions`) and **Manage admin 2FA** (`manage_2fa`) permissions, and for a sudo admin the **Manage sudo admins** permission (`can_manage_sudo`) is also required; these two permissions are off in the sudo default template.

In this dialog you can see and close the admin's login sessions, set up or remove their 2FA, and determine whether it is mandatory. The 2FA setup key is shown only once; hand it to the admin themselves through a secure channel. Closing sessions throws the admin out of other devices and is suitable for when their password has leaked or a device is lost.

## Step 8: Admin status, limits, and lifecycle

Every admin has one of three statuses: **active**, **disabled**, or **deleted**. The limits behave as follows:

- **Expiry and exhausting used data:** when the expiry date arrives or the used-data limit runs out, the admin is automatically disabled and their users also stop working. When the date is extended or the limit raised and the cause is resolved, the admin is automatically enabled again. A full-access admin bypasses expiry and the data limit.
- **Created data:** in created-traffic limit mode, reaching the limit does not block the admin's login; only actions that create new data (creating a user and increasing data) are blocked.
- **Users limit:** active and on-hold users are counted together; when the limit is full, creating a new user is not possible.
- **Per-service limit:** in per-service limit mode, exhausting one service's limit closes only that service.
- **Deleted-user usage cap:** if enabled, the total usage of users the admin has deleted is counted, and when the cap is reached, further deletion is not possible; this counter is zeroed with the **Reset deleted-user usage** action.

## Checklist after creating an admin

1. The role and assigned services are correct, and the admin has access only to the services they need.

2. Check the three keys **Hosts** (`sections.hosts`), **Delete user** (`delete`), and **Reset usage** (`reset_usage`) with the panel UI vs API default difference in mind.

3. For a standard admin, keep the sensitive keys **Use advanced actions** (`advanced_actions`) and **Allow unlimited data/expire** on only if needed, and set a numeric per-user cap if necessary.

4. For a sudo, turn off the unnecessary **Sudo access** areas, and grant **Manage sudo admins**, **Manage admin sessions**, and **Manage admin 2FA** only deliberately.

5. For sudo and full-access admins, set a strong password and enable 2FA, and keep their numbers low.
