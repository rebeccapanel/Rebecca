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
