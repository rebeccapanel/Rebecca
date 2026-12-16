---
title: "Admin roles"
weight: 4
adminOnly: true
---

<span id="admin-roles"></span>

Every admin has a role that sets their baseline access level and scope of view. The role is chosen when the admin is created and can be changed later; each admin's details are refined on the **Permissions** tab. The guide to creating and editing admins and the full table of all permissions are on the [Admins](../admins/) page.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/admins">Go to Admins</a></p>

## Role comparison

| Role | Scope of view | Limits and keys | Suited to |
| --- | --- | --- | --- |
| **Standard** — `standard` | Only their own users in the assigned services | Subject to their data, user, and expiry limits and their own permission keys | Constrained support staff and trainees |
| **Reseller** — `reseller` | Their own users and sub-admins in the assigned services | Subject to their own limits; sub-admins' volume is deducted from their limit | Representatives and sellers (Premium only) |
| **Sudo** — `sudo` | Global: all users and services | Subject to their data, user, and expiry limits and their own permission keys | Technical team and senior support |
| **Full access** — `full_access` | Global: everything | Unlimited; bypasses the limits and every key | The owner or primary administrator; keep the count low |

The **Sudo** and **Full access** roles are "global" and see all users. **Standard** and **Reseller** admins see only their own users and work only in the services assigned to them.

{{< callout type="warning" >}}
Resellers are available only in Rebecca Premium and do not exist in the free (open-source) build — there the role is disabled and marked 'Coming soon'. Even in Premium, resellers work only while a valid license key is active; enter the key in Settings, on the Panel tab under License.
{{< /callout >}}

## Standard

The lowest access level. A standard admin manages only their own users in the assigned services and needs no separate permission to view and edit those users. By default they have most user capabilities, but **Set user flow** (`set_flow`) and **Custom key** (`allow_custom_key`) are off for them, they have no admin-management permission and no sudo area, and they see no panel section. Among the self permissions, **Customize own hosts (MyHosts)** (`self_myhosts`) is on for them so they can rename, reorder, and hide hosts for their own users, but **Manage own placeholders** (`self_placeholders`) is off and must be granted explicitly.

## Reseller — Premium only

A reseller is a seller with defined data and user limits who, besides their own users, also creates and manages their own sub-admins. Sub-admins have the **Standard** role and are linked to that reseller.

- **Traffic accounting mode:** the reseller's limit is counted either by the **Used traffic** of their own users and sub-admins or by **Created traffic**, that is, the total volume created for users.
- **Owner limits:** the panel owner can limit the maximum number of sub-admins and the maximum volume the reseller gives to one admin.
- **Attach and detach:** an existing admin can be put under a reseller (Attach) or detached from them (Detach); all volume movements are recorded in the ledger.
- **Deleting a sub-admin:** when an admin is deleted, the unused part of the created volume given to them returns to the reseller.
- **License:** if the Premium license is not active, reseller operations are rejected with a 402 error; sub-admins keep working independently of the reseller and nothing is deleted.

Details of the reseller pages are in [Resellers](../resellers/).

## Sudo

Broad operational access with global scope: a sudo sees all users and services and by default has all panel sections and all **Sudo access** areas (nodes, Xray, settings, subscriptions, backups, maintenance, phpMyAdmin, and notes). In admin management, **View admins** (`can_view`) and **Create or edit admins** (`can_edit`) are on for them, but **Manage sudo admins** (`can_manage_sudo`), **Manage admin sessions** (`manage_sessions`), and **Manage admin 2FA** (`manage_2fa`) are off by default and must be granted deliberately.

Despite the global scope, a sudo is not the panel owner and is still subject to their data limit, users limit, expiry date, and own permission keys. Every sudo can create, edit, and delete services, manage hosts and tags, and create API keys for admins other than full-access admins. Creating a **Full access** admin and handling a full-access admin are outside a sudo's authority.

## Full access

Unlimited control of the panel. This role's permissions are forcibly complete and appear read-only in the panel UI; a full-access admin bypasses every permission key, the data limit, and the expiry date. Only a full-access admin themselves can create another full-access admin.

A few capabilities are only in this role's hands and have no sudo area: the **HAProxy** interface, the **Diagnostics** page, opening **phpMyAdmin**, and **notification rules**. Keep this role only for the owner or primary administrator, keep its count low, and enable a strong password and two-factor authentication (2FA) for it.

## Role and detailed permissions

The role is only a starting point: the data and user limits, expiry date, allowed services, and every permission key are set separately for each admin, and their full table is on the [Admins](../admins/) page. A few important rules:

- **Changing the role does not reset the keys.** The admin's previous permissions remain after a role change; to apply the new role's template, click **Reset to defaults** on the **Permissions** tab.
- **Sudo areas only affect the sudo role.** Turning them on for a standard or reseller admin does nothing, and full access bypasses all of them.
- **Most section keys are only UI display.** Turning a section off hides it from the admin's view, but does not by itself block the API; the exceptions are the **Hosts** section (`sections.hosts`), which is enforced in the backend with global scope, and Xray insights, which show a non-global admin only their own users' IPs.
- If an admin needs only part of the panel, give them a lower role and enable that section and its corresponding operational permission.

{{< callout type="warning" >}}
**The defaults when creating from the panel UI are not the same as the backend defaults (creating via the API).** A standard, reseller, or sudo admin created from the panel UI gets **Delete user** (`delete`) and **Reset usage** (`reset_usage`) on, and a standard/reseller admin gets the **Hosts** section (`sections.hosts`) off. In contrast, an admin created via the API without specifying permissions gets delete and reset usage off (even for sudo), and a standard/reseller admin gets the Hosts section on. After creating any admin, be sure to check these three keys in particular — **Hosts, Delete user, and Reset usage**.
{{< /callout >}}

## Choosing the right role

1. For someone who manages only their own users, give **Standard** and constrain the services and limits.

2. For a seller who must create sub-admins, give **Reseller** in the Premium build and set the data limit and owner limits.

3. For a technical team that needs all users and settings, give **Sudo** and turn off the unnecessary areas; turn on **Manage sudo admins**, **Manage admin sessions**, and **Manage admin 2FA** only deliberately.

4. Limit **Full access** to the smallest possible number, and enable a strong password and 2FA for sudo and full-access admins.
