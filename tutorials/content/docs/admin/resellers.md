---
title: "Resellers"
weight: 14
description: "A reseller creates sub-admins under their own volume; the owner sees own and admins' usage apart and sets limits."
---

{{< edition "premium" >}}

A **reseller** is an admin who creates sub-admins and users under their own volume: everything the reseller's own users and their sub-admins' users consume or are given counts against the reseller's limit. The panel owner sees every reseller on the **Resellers** page, with the volume they use themselves and what their admins use kept apart. The reseller manages their admins on their own **Reseller** page (the **My admins** menu).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/resellers">Open Resellers</a></p>

{{< callout type="info" >}}
Resellers are available **only in Rebecca Premium** and do not exist in the free (open-source) build — there the **Reseller** role is disabled in the admin dialog and marked "Coming soon", and there are no reseller pages. Even in Premium, resellers work only while a valid license key is active; enter the key in **Settings**, on the **Panel** tab under **License**, and use **Save and check**. Without an active license the reseller pages show the premium lock screen and the reseller API answers `402` ("Reseller access needs an active license"); sub-admins keep working under their own limits, but the reseller cannot create or manage admins and the shared pool is not enforced until the license is active again.
{{< /callout >}}

## How the tree works

- To create a reseller, give an admin the **Reseller** role and a volume in [Admins](../admins/); then they can create their own admins. The reseller's traffic mode, services, expiry, users limit, and permissions are the ceiling for everything below them.
- Sub-admins are always **standard** admins, and there is only one level: a sub-admin cannot have sub-admins of their own, and a reseller cannot be placed under another reseller.
- The reseller's limit is a shared pool. Their own users and all sub-admins together count against it, in the reseller's traffic mode (below). Giving a sub-admin a limit does **not** reserve that volume: sub-admin limits may add up to more than the pool (overselling), and the pool is only consumed by real usage or really created volume, depending on the mode. The first admins to use the pool can therefore leave nothing for the others.
- A sub-admin never gets more than the reseller has: only services the reseller has, an expiry no later than the reseller's, a users limit no higher than the reseller's, and permissions clamped to the reseller's own (see Step 3). The users limit is also enforced for the whole tree together: the reseller's and all sub-admins' active and on-hold users together may not pass the reseller's users limit.
- If the reseller is disabled or expires, their sub-admins are disabled with them (`reseller_unavailable`) and come back when the reseller is active again.

## The two traffic modes

The reseller's mode is set on the reseller admin itself (overall, or per service when the reseller uses per-service traffic limits), and every sub-admin follows the same mode:

- **Used traffic**: the pool counts consumed volume. A sub-admin's own limit may be empty (unlimited) or any value; what matters is the pool. When own usage plus admins' usage reaches the reseller's limit, the whole tree is disabled — reseller, sub-admins, and their users — and raising the reseller's limit (or usage dropping) brings everyone back. With per-service limits, only the exhausted service's users are disabled. In this mode the reseller's own limit may be empty, which means an unlimited pool.
- **Created traffic**: the pool counts volume created for users (the sum of user data limits given out). The reseller's limit is required and must be finite, and every sub-admin must also get a finite limit. Nobody is disabled when the pool fills: existing users keep working, but creating users and raising volume is blocked for the reseller and all sub-admins until volume is freed (lowering or deleting users) or the limit is raised. A sub-admin only sees a "contact support" message (با پشتیبانی در تماس باشید), not the pool details. A sub-admin's limit cannot be lowered below the volume they already created, and a service with created volume cannot be taken away from them.

## Step 1: The reseller list (panel owner)

Each row is one reseller, with their own usage and their admins' usage shown separately. Full-access admins and admins with the view-admins permission can open this page:

{{< panel-shot "resellers-list" "Step 1: The reseller list (panel owner)" >}}

1. **Mode** and **Limit** are the accounting mode and volume cap: **Used traffic** counts consumed volume, **Created traffic** counts volume created for users. In created-traffic mode the limit is required.

2. **Own usage** is what the reseller's own users consumed (or were given, in created mode); **Admins' usage** is the same figure for all their sub-admins together. The two are kept apart, and together they are the total against the limit. Usage of a deleted sub-admin still counts — deleting an admin does not give back volume that was already used or created.

3. **Remaining** is the volume left under the limit (never below zero; **Unlimited** when there is no limit), and **Admins** is how many live sub-admins the reseller has.

## Step 2: Reseller detail and limits

Opening a reseller shows their usage summary, limits, admins, and the volume ledger in one dialog. Changing limits and attaching or detaching admins needs the edit-admins permission:

{{< panel-shot "resellers-detail-dialog" "Step 2: Reseller detail and limits" >}}

1. The **Own usage**, **Admins' usage**, **Total / limit**, and **Remaining** figures summarise the volume at a glance, with the accounting mode under them.

2. **Limits for this reseller**: **Most admins** caps how many sub-admins the reseller may create, and **Most volume for one admin** caps the limit they can give a single admin (per service, when per-service limits are used). Empty — or `0` — means unlimited. Store them with **Save**. Lowering a cap does not remove existing admins or shrink their limits; it only blocks new creations and raises above the cap.

3. **Put an existing admin under this reseller**: choose an existing admin and click **Attach**. Only a standard admin who is not already under a reseller can be attached, and their traffic mode (overall or per-service) must match the reseller's; their services, expiry, and users limit must also fit under the reseller's, as in Step 3. Attaching records the admin's current limit in the volume ledger. **Detach** (in the admins table) unlinks the admin again: they keep their users, limits, and services, their usage stops counting against the pool, and the detachment is recorded in the ledger with amount zero — no volume is handed back beyond that.

4. The admins table shows each admin's status, mode, usage against their limit, and user count. **Volume movements** is the volume ledger: **Reserved** (a limit given or raised), **Changed** (a limit adjusted), **Returned** (a limit lowered or an admin removed, freeing the unused part), **Attached**, and **Detached** are recorded with time, admin, and amount. In used-traffic mode no volume is reserved, so movements are mostly attachments and detachments.

## Step 3: The reseller's own page (My admins)

A reseller who signs in sees their own **Reseller** page:

{{< panel-shot "reseller-summary" "Step 3: The reseller's own page (My admins)" >}}

1. The **Own usage**, **Admins' usage**, **Total / limit**, and **Remaining** cards summarise the pool; when the reseller has per-service traffic limits, the table below breaks the same numbers down per service, each service with its own mode, limit, and remaining volume.

2. **New admin** creates a sub-admin under the reseller (below). The pencil edits an existing sub-admin with the same form; the menu deletes or disables them. Deleting an admin also deletes their users, and the part of their limit they did not use is recorded as **Returned** in the ledger — volume already used or created stays counted against the pool.

3. The **Admins** table shows each admin's status, mode, usage against their limit, and users against their users limit.

4. **Volume movements** lists every reservation, change, return, attachment, and detachment with its time, admin, and amount, newest first.

### Creating and editing a sub-admin

{{< panel-shot "reseller-new-admin-dialog" "Creating a sub-admin" >}}

1. **Username** and **Password** (at least 6 characters) for the new admin. When editing, **New password** can be left empty to keep the current one; setting a new password signs the sub-admin out everywhere.

2. **Services and their limits**: tick the services this admin may use — only services you have yourself. When you use per-service traffic limits, each ticked service gets its own limit field and follows your mode for that service; otherwise there is one overall **Limit** field and a service tick list. In created-traffic mode every limit is required and must be finite; in used-traffic mode a limit may be left empty for unlimited. Remember the limits do not reserve pool volume (see "How the tree works").

3. **Users limit** and **Expiry** for the sub-admin. Neither may exceed your own; empty means no limit of their own, but your tree-wide users limit and your own expiry still apply to them.

4. **What this admin may do**: the user permissions for this admin (create/delete users, reset usage, revoke, advanced actions, and the finer keys). Anything you do not have yourself is removed automatically — an admin never gets more than you have, and sub-admins never get admin-management or sudo permissions.

5. **Save** creates or updates the admin. Creation is refused when you already have **Most admins** sub-admins, when a limit is above **Most volume for one admin**, or when a service, expiry, or users limit exceeds your own.

A reseller can also manage their sub-admins' [wallets](../wallet/): recharge them, set their deduction mode, and set the prices they pay. Sub-admin traffic then charges both wallets — the sub-admin at the reseller's prices and the reseller at the owner's prices.

If reseller access is not active on the panel — no license, or the license expired — this page shows the premium lock screen instead, and creating, editing, or deleting sub-admins is refused with `402` until a valid license is active again. The sub-admins themselves keep working under their own limits in the meantime.
