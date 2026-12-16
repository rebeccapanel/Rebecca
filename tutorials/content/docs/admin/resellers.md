---
title: "Resellers"
weight: 14
description: "A reseller creates admins under their own volume; the owner sees own and admins' usage apart and sets limits."
---

A **reseller** is an admin who creates admins and users under their own volume. The panel owner sees every reseller on the **Resellers** page, with the volume they use themselves and what their admins use kept apart. The reseller manages their admins on their own **Reseller** page (the **My admins** menu).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/resellers">Open Resellers</a></p>

{{< callout type="info" >}}
Resellers are available only in Rebecca Premium and do not exist in the free (open-source) build — there the role is disabled and marked 'Coming soon'. Even in Premium, resellers work only while a valid license key is active; enter the key in Settings, on the Panel tab under License. To create a reseller, give an admin the **Reseller** role and a volume, then they can create their own admins; see [Admins](../admins/) for creating admins and roles.
{{< /callout >}}

## Step 1: The reseller list (panel owner)

Each row is one reseller, with their own usage and their admins' usage shown separately:

{{< panel-shot "resellers-list" "Step 1: The reseller list (panel owner)" >}}

1. **Mode** and **Limit** are the accounting mode and volume cap: **Used traffic** counts consumed volume, **Created traffic** counts volume created for users. In created-traffic mode the limit is required.

2. **Own usage** is what the reseller's own users consumed; **Admins' usage** is what their sub-admins consumed. The two are kept apart.

3. **Remaining** is the volume left under the limit, and **Admins** is how many admins the reseller has.

## Step 2: Reseller detail and limits

Opening a reseller shows their usage summary, limits, admins, and the volume ledger in one dialog:

{{< panel-shot "resellers-detail-dialog" "Step 2: Reseller detail and limits" >}}

1. The **Own usage**, **Admins' usage**, **Total / limit**, and **Remaining** figures summarise the volume at a glance, with the accounting mode under them.

2. **Limits for this reseller**: **Most admins** caps how many admins the reseller may have, and **Most volume for one admin** caps the volume they can give a single admin; empty means unlimited. Store them with **Save**.

3. **Put an existing admin under this reseller**: choose an existing admin and click **Attach**. Detaching an admin is also recorded in the volume ledger.

4. The admins table shows each admin's mode, usage against their limit, and user count. **Volume movements** is the volume ledger: reservations, changes, returns, attachments, and detachments are recorded with time, admin, and amount.

## Step 3: The reseller's own page (My admins)

A reseller who signs in sees their own **Reseller** page:

{{< panel-shot "reseller-summary" "Step 3: The reseller's own page (My admins)" >}}

1. The **Own usage**, **Admins' usage**, **Total / limit**, and **Remaining** cards summarise the volume; the table below breaks the same numbers down per service.

2. **New admin** creates an admin under the reseller. An admin never gets more than the reseller has; their users limit, expiry, services, and permissions are set at creation.

3. The **Admins** table shows each admin's status, mode, usage against their limit, and user count. Deleting an admin also deletes their users, and the volume they did not use returns to the reseller.

4. **Volume movements** lists every reservation, change, return, attachment, and detachment with its time, admin, and amount.

If reseller access is not active on the panel, this page says so instead.
