---
title: "Renew user"
weight: 4
description: "Add time or traffic, rename the user, reset usage, or revoke the subscription from the edit dialog or the row Actions menu."
---

<span id="section-renew-user"></span>

Renewing does not require a new account, and the user's existing link keeps working. Renew either in the edit dialog or with the shortcuts in the row Actions menu.

## Step 1: Open the edit dialog

In the users table, click a row to expand it, or open **Edit user** from the row's edit icon. The dialog has **Details** and **Links** tabs, plus a **Usage** tab when you may view the user's traffic.

{{< panel-shot "users-edit-details" "Step 1: Open the edit dialog" >}}

1. If the user is tied to a service, a notice at the top of the form says so; update the service itself to change shared settings.

2. The **Status** field shows the current status as a badge with a switch beside it; there is no status dropdown. The switch is on only for an active user: turning it off disables the user, turning it on re-enables a disabled user. It does not fix a limited or expired user.

3. To add time, move the **Expiry Date** forward (the **+1 month**, **+3 months**, and **+1 year** options help); to add traffic, raise the **Data Limit**. The IP limit, speed limit, and **Service** can also be changed on this tab.

4. Save with the **Edit user** button. The footer also holds **Reset Usage** and **Revoke Subscription** (Step 4) and, with permission, a delete button; each asks or acts as described below.

## Step 2: Rename the user

1. In the edit dialog, change the **Username** field to the new name (3 to 32 characters: letters, digits, `.`, `_`, `@`, `-`) and save with **Edit user**. A name already used by another account is rejected; letter case does not make a name different.

2. Nothing else changes: the credential key, configs, usage, and expiry stay the same, and existing connections keep working. The **Key** and **Token** subscription links are unchanged, and an old **Username + Key** link still opens the same account. New links you copy show the new name.

3. The old name is remembered: if another account later takes it, old links still reach the original user, because they are matched by key and by when they were issued — never handed to the new owner. Searching the table by the old name no longer finds the user, though; search the new name or paste an old link.

## Step 3: Renew quickly from the row Actions menu

{{< panel-shot "users-actions-menu" "Step 3: Renew quickly from the row Actions menu" >}}

1. **Add 30 days**: adds thirty days to the user's expiry. It is hidden for users with unlimited expiry.

2. **Add traffic**: opens a small dialog with **100 GB**, **512 GB**, **1 TB**, **2 TB**, and **5 TB** presets, or **Custom** to type the **Traffic to add** and confirm with **Add**. It is hidden when the data limit is unlimited.

3. **Update data limit**: sets the data cap directly in a small dialog (**Use 0 for unlimited**), then **Save**.

4. **Update expiry**: sets a new end date directly; leave it blank for no expiry, then **Save**.

5. The rest of the menu, as your permissions allow: **QR Code**, **View IP addresses** (current IPs per node and protocol, with **Copy all IPs**), **Usage history** (opens the edit dialog on the **Usage** tab), **Disable user** or **Enable user**, **Reset usage**, **Revoke subscription**, and **Delete User**. Delete asks for confirmation.

## Step 4: Reset usage or revoke the subscription

1. **Reset Usage** zeroes the usage counters. From the edit dialog footer or the row menu it first asks you to confirm with **Reset**; a limited user can connect again afterwards.

2. **Revoke Subscription** is for when old links must stop working — for example a link was shared with the wrong person. It issues a new credential key, so every old subscription link (all forms, including **Token**) and every old config stops working at once, and the retired key can never be given to another account. Hand over a fresh link or QR code afterwards; see [Get a single config](../single-config/).

3. Where you click matters: **Revoke Subscription** in the edit dialog footer asks you to confirm with **Revoke**, but **Revoke subscription** in the row Actions menu — and in the table's selection bulk bar — runs immediately with no confirmation.

4. **Custom key**: with permission, the edit dialog shows a **Custom key** switch. Turn it on and enter a 32-character hexadecimal **Credential key**, then save. Changing the key has the same effect as revoking: old links and configs stop working, so share fresh ones.

{{< callout type="info" >}}
A **Limited** user reconnects when you add quota or reset usage, and an **Expired** user when you add time; flipping the status alone fixes neither. For automatic renewal at the end of each period, configure **Auto Renew** in the user form; see the [User dialog guide](../../reference/dialogs/).
{{< /callout >}}

## Every renewal method

| Method | Where | What it changes | Notes |
| --- | --- | --- | --- |
| Edit dialog | Row **Edit user** | Expiry, data limit, service, IP/speed limits, reset strategy, group/tags/note, Auto Renew rule | The full renewal: fix quota and time together here. Saving re-evaluates status, so a Limited user with headroom and an Expired user with a future date return to Active. |
| **Add 30 days** | Row menu | Expiry +30 days exactly | Only for a finite expiry. Adding to an already-expired date can still leave it in the past; check the result. |
| **Update expiry** | Row menu | Expiry set to an exact date/time | Empty clears expiry to unlimited time (needs the unlimited-expire permission). |
| **Add traffic** | Row menu | Data limit increased by **100 GB**, **512 GB**, **1 TB**, **2 TB**, **5 TB**, or a **Custom** amount | Only for a finite data limit; the amount is added to the limit, usage is untouched. |
| **Update data limit** | Row menu | Data limit set to an exact GB value | `0` or empty = unlimited (needs the unlimited-data permission). Setting it at or below current usage limits the user again. |
| **Reset usage** | Row menu, edit footer, selection bar | Used traffic to zero, reset amount recorded | Revives Limited, not Expired. Lifetime usage keeps the history. |
| Periodic reset | User's **Periodic Usage Reset** strategy | Used traffic to zero on a rolling 1/7/30/365-day interval | Automatic; also clears the Auto Renew rule, so use one or the other. |
| **Auto Renew** rule | Edit dialog | New limit/expiry applied instead of Limited/Expired | Only the first rule is saved; its days count from the save date. See [Create and edit a user](create-user/#periodic-usage-reset-and-auto-renew). |
| Bulk Edit | [Bulk actions](bulk-actions/) **Edit** tab | Expiry/traffic add, subtract, multiply, divide for a filtered set | For renewing many users at once; mind the status-scope rules there. |

## Which fix for which status

- **Limited**: add traffic, raise the limit, reset usage, or wait for the periodic reset. Extending expiry alone does nothing.
- **Expired**: add days or move the expiry. Resetting usage alone does nothing.
- **Limited and expired** (shown as Limited): fix both quota and time, ideally in one edit-dialog save.
- **Disabled**: enable first; if quota or time ran out while disabled, the account then lands in Limited/Expired and needs that fix too.
- **On Hold**: nothing to renew yet; validity starts on first connection. Editing can convert it to a fixed expiry instead.

Renewal never changes the credential key: existing subscription links and configs keep working, and the customer only refreshes the subscription in their app to pick up new hosts or limits. If you also revoke or change the custom key, send fresh links.
