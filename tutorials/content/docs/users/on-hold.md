---
title: "On-hold user"
weight: 5
description: "Create the account and hand over the link now; the validity timer starts on the user's first connection."
---

<span id="section-onhold-setup"></span>

An **on-hold** user is for handing over the account and link in advance without spending its validity before use begins. The timer starts on the **first connection**, and the status flips to active at that moment.

## Step 1: Turn on On Hold while creating

In the create-user dialog, press the **On Hold** button next to the expiry field (press it again to go back to a fixed date). The same button exists in the edit dialog:

{{< panel-shot "users-create-on-hold" "Step 1: Turn on On Hold while creating" >}}

1. With on hold on, **Expiry Date** becomes **Expires in (days)**.

2. **Expires in (days)** is the validity **after the first connection**; for example, 30 means the user gets 30 days from the day they first connect. It is not a deadline to connect by, and connecting late costs nothing. Type the number or use the **7D**, **30D**, **60D**, **90D**, **180D**, and **365D** preset chips.

3. Set **Service** and the other limits as for a normal user, then click **Create User** and hand over the link or QR code.

## Step 2: Read the state in the users table

{{< panel-shot "users-table" "Step 2: Read the state in the users table" >}}

1. Until the first connection, the status is **On Hold** and the **Expiry** column shows **∞**, because there is no end date yet.

2. After the first connection, the status becomes **Active** and the end date is calculated from that day plus the configured duration.

{{< callout type="info" >}}
[Bulk actions](../bulk-actions/) can also create users in bulk with an on-hold initial status, so each user's validity starts on their own first connection.
{{< /callout >}}

{{< callout type="warning" >}}
Do not mistake **Expires in (days)** for a deadline to make the first connection: a user who connects months later still gets the full duration from that day. If you sent the link to the wrong person, disable or delete the user, or revoke the subscription link.
{{< /callout >}}

## Mechanics in detail

| Aspect | Behavior |
| --- | --- |
| Creating | **On Hold** beside **Expiry Date** in the create/edit dialog, initial status **On hold** in Bulk Create, or an On hold new-user default. **Expires in (days)** (presets 7/30/60/90/180/365) is validity **after first connection**, not a deadline to connect, and must be greater than zero. Creating On Hold users needs the Create on hold permission. |
| While waiting | Status **On Hold**, no expiry date yet (the table shows the infinity state), data limit and service already apply. Subscription links, configs, and QR can be handed over immediately; the customer imports them and connects when ready. |
| Activation | The lifecycle check (about every 30 seconds) activates the account once a connection is seen after creation (or after the last edit), sets expiry to activation time + the On Hold days, and clears the On Hold duration. An API-set On Hold timeout can also activate the account when it passes, even without a connection; the panel dialog has no field for that timeout. |
| Editing while On Hold | Changing days, limit, service, group/tags, or note keeps the account On Hold. Toggling **On Hold** off returns it to Active with no expiry until you set one. Disabling it (status switch or row action) ends the On Hold state; enabling later does not restore the pending validity. |
| Bulk Edit | Expiry add/subtract and multiply/divide adjust the On Hold **duration** for selected On Hold users instead of a date, floored at zero. Bulk **Enable users** activates On Hold users immediately without starting from a connection, so exclude them when that is not intended. |
| After activation | The account is a normal Active user: Limited at the data limit, Expired at the computed date, renewable by every method in [Renew a user](renew-user/). |
| Auto-delete | A bulk-created On Hold user with **Auto-delete after** set is deleted that many days after it later becomes Expired or Limited; waiting On Hold does not start that clock. |

Hand over the subscription link, not a single config, for On Hold accounts: the link keeps working through activation and later host changes, while a copied config is a snapshot of today's hosts.
