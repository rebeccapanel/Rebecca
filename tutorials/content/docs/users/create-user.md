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

## Dialog structure

**Create new user** is a single form submitted with **Create User**; on success the QR dialog opens for the new account so you can hand over the subscription immediately. **Edit user** has three tabs — **Details**, **Usage** (only when your role can view traffic), and **Links** — plus footer actions **Delete**, **Reset Usage**, and **Revoke Subscription** (each with its own confirmation here, unlike the row menu) and the **Edit user** submit. Privileged admins also see who created the account in the edit header. Notices at the top of **Details** explain a Limited/Expired/On Hold/Disabled status, a service-managed account, locked user management, a missing service, or a reached users limit.

## Every field

| Field | Create | Edit | Rules and visibility |
| --- | --- | --- | --- |
| **Username** | Required | Editable (rename) | 3–32 characters: letters, digits, `.` `_` `@` `-`; unique case-insensitively, with a `/32` counter. The dice button (create only) generates a 6-character name. An unchanged existing name that would fail today's rules is kept as-is. |
| Status switch | Not shown; new users start Active unless On Hold or defaults say otherwise | Switch beside the status badge | On = Active, off = Disabled. There is no status dropdown: Limited, Expired, and On Hold are reached through quota, expiry, and the **On Hold** button, and the lifecycle check re-applies them. |
| **Data Limit** | Optional | Editable | Amount with MB/GB/TB unit; empty or `0` = unlimited, decimals allowed. In edit, **Remaining data** shows what the entered limit leaves after current usage. Admin caps apply: maximum/minimum limit per user, unlimited needs the unlimited-data permission, and created-traffic-scope admins cannot set unlimited or a limit below already-used traffic. |
| **IP limit** | Optional | Editable | Only for `full_access` or admins with the Manage IP Limit permission. Empty (shown as unlimited) = no IP limit; whole numbers only. |
| **Speed limit** | Optional | Editable | Only when the speed-limit feature is enabled and you are `full_access` or have the Manage Speed Limit permission. Mbps with two decimals; empty or `0` = unlimited. |
| **Expiry Date** | Optional | Editable | Date/time picker; empty = no expiry. Quick buttons add **+1 month**, **+3 months**, or **+1 year** to the selected date (or today), landing at end of day; helper text restates the remaining time. |
| **On Hold** button | Beside expiry | Beside expiry | Toggles On Hold and clears the expiry date; toggling back returns to Active and clears the duration. See [On Hold users](on-hold/). |
| **Expires in (days)** | On Hold only | On Hold only | Validity after first connection, whole days, presets 7/30/60/90/180/365 days; must be greater than zero. |
| **Service** | Required | Editable, with limits | Chooses the hosts/inbounds that generate configs. Hidden (and auto-used) when a non-privileged admin has exactly one service. Services with **No hosts** or broken services cannot be selected; the selected service summary shows its description, host count, and user count. Changing service can be locked for per-service traffic-limit admins. With no service available the dialog tells you to create one first. |
| **Periodic Usage Reset** | Only with a data limit | Only with a data limit | **No**, **Daily**, **Weekly**, **Monthly**, or **Annually**; disabled without the periodic-reset permission. Clearing the data limit saves it back to **No**. |
| **Custom key** + **Credential key** | Not shown | Edit only, with permission | Privileged admins or the Custom key permission see the switch; turning it on reveals a 32-character hexadecimal key field. Saving a different key invalidates old links/configs exactly like revoking. |
| **Auto Renew** | Collapsible | Collapsible | Next-plan rules; see below. |
| **Group** (Other info) | Optional | Editable | One user group, or none. Organizes and targets the user; never changes connections. |
| **Tags** (Other info) | Optional | Editable | Several tags; pick existing user tags or type new ones. |
| **Note** (Other info) | Optional | Editable | Free text for plan/support context; searchable. The customer never sees it. |
| **Telegram ID** (Other info) | Optional | Editable | Searchable contact id; no format check in the dialog. |
| **Contact number** (Other info) | Optional | Editable | Searchable phone/contact; no format check in the dialog. |

There is no inbound, protocol, or flow picker in this dialog: connection details come from the service's hosts/inbounds. New-user defaults (Settings → **Defaults** → **New users**) pre-fill untouched create fields — service by priority, data limit, expiry days or On Hold, reset strategy, IP/speed limits, group, note, tags, generated username — and anything you type overrides them; see [Users overview](..#new-user-defaults-and-dependent-options).

{{< panel-shot "gaps-users-create-other" "Create user dialog with Auto Renew and Other info sections" >}}

## Validation and caps

Saving checks, in the dialog and again on the server: username format and uniqueness; a selected service (create always, edit unless the change is rename-only); data-limit minimum/maximum and unlimited permission, including the Auto Renew rule's limit; a positive On Hold duration; and your account limits — active-users cap on create, created-traffic lock, and per-service traffic scope. Field errors are shown beside the field where possible, other API errors in an alert at the top of the form; nothing is saved until the whole form passes.

## Renaming a user

Edit the **Username** and save. It is the same account: credential key, configs, usage, expiry, service, and group/tags all stay, and existing Key/Token links keep working; newly copied Username + Key links show the new name, while an old link still resolves through its key. The old name is remembered so a later account cannot take it and inherit the old links. Searching the old name no longer finds the account — search the new name or paste an old link. For username/password protocols (SSH, OpenVPN, L2TP, PPTP, SSTP, AnyConnect, IKEv2) the rename is pushed to nodes, so the customer reconnects with the new username.

## Usage and Links tabs

**Usage** (edit only, traffic-view permission) charts used traffic per node as a donut; nodes with zero usage are omitted, and hovering a slice shows its percent and bytes. Range presets cover the last 7 hours, 1/3 days, 1 week, 1 month (default), or 3 months.

**Links** lists every subscription form — **Username + Key**, **Key** (marked **Recommended**), **Key + Username**, and **Token**, repeated per extra subscription domain when configured — each with copy and QR buttons, then every generated config with its name, copy, and QR, plus **Copy all configs**. Unlike row actions, this tab lists configs for non-active users too. See [Single config and subscription links](single-config/) for which form to hand over.

{{< panel-shot "gaps-users-edit-usage" "Edit user Usage tab with per-node usage chart" >}}

## Periodic Usage Reset and Auto Renew

**Periodic Usage Reset** zeroes used traffic automatically: **Daily** every 1 day, **Weekly** every 7, **Monthly** every 30, and **Annually** every 365 days since the last reset — rolling intervals, not calendar boundaries, checked about hourly. A Limited user becomes Active again after the reset. Note that a periodic reset also clears any Auto Renew rule on the account, so do not combine the two on one user.

**Auto Renew** stores the next plan that applies when the user becomes Limited or Expired, instead of stopping:

| Rule field | Meaning |
| --- | --- |
| **Data limit (GB)** | New data limit when the rule fires; empty = unlimited. Checked against the same min/max/unlimited rules as the main limit. |
| **Time limit (days)** | Stored as a date counted from the day you save the rule, and that date becomes the new expiry when the rule fires. Set it as a horizon from today (for example 60 for a renewal expected within the month), not as a fresh period starting at the trigger. Empty keeps the current expiry. |
| **Reset usage** / **Carry over remaining traffic** toggle | Usage always resets to zero when the rule fires. **Carry over remaining traffic** additionally adds the unused part of the old limit on top of the new limit. |
| **On hold** toggle | Part of the rule draft as shown in the dialog. |
| Rule list | **Add**/**Save**, edit, and delete draft rules. Only the **first** rule is saved with the user; extra rules are marked queued in the dialog and are lost on save/reopen, so keep one rule per user. |

When the rule fires, the account returns to Active with the new limit/expiry and zeroed usage, and the rule is consumed. Auto Renew needs the Next plan permission; without it the server rejects the save even though the section is visible. On Hold creation likewise needs its permission, and unlimited expiry its own — the dialog shows the fields, the server enforces the permissions.
