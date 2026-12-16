---
title: "Frequently asked questions"
weight: 4
---

<span id="faq"></span>

{{< details title="When should I use on hold?" closed="true" >}}

<span id="faq-when-onhold"></span>

When you hand over the account and link in advance but do not want its validity spent before use begins. The timer starts on the user's first connection, and **Expires in (days)** is the validity after that connection, not a deadline to connect by; connecting late costs nothing.

- Trial accounts that might never connect.
- Customers who receive the link early but start using it later.
- Bulk-created accounts that should each activate on their own first connection.

See [On-hold user](../../users/on-hold/) for details.

{{< /details >}}

{{< details title="What is the fastest way to renew?" closed="true" >}}

<span id="faq-fast-renew"></span>

Use **Add 30 days** or **Add traffic** in the user's row Actions menu; for a custom amount, open the edit dialog, change the **Expiry Date** or **Data Limit**, and save. The user's existing link keeps working. Renaming the user in the edit dialog also keeps the same account, and an old token-style link still resolves to it.

- A **Limited** user reconnects when you add quota or **Reset usage**, and an **Expired** user when you add time; flipping the status alone fixes neither.
- For automatic renewal at the end of each period, configure **Auto Renew** in the user form.

See [Renew user](../../users/renew-user/) for details.

{{< /details >}}

{{< details title="What do the user statuses mean?" closed="true" >}}

<span id="faq-status-differences"></span>

- **Active**: the user is in normal use.
- **On Hold**: the account exists and its timer starts on the first connection; the table shows **∞** for its expiry.
- **Limited**: the data cap is reached; fixed by adding quota or resetting usage.
- **Expired**: the end date has passed; fixed by adding time.
- **Disabled**: an admin disabled the user manually; re-enable with the switch next to the username in the edit dialog.

See the [Status guide](../statuses/) for details.

{{< /details >}}

{{< details title="A user says they cannot connect. Where do I start?" closed="true" >}}

<span id="faq-troubleshoot"></span>

First check the user's status in the table: active, with quota and time remaining, and not disabled. Then check the link.

- If the status is **Limited**, add quota or reset usage; if **Expired**, add time.
- Take a fresh subscription link or QR code from the row icons and make sure the user is using that one.
- If old links must stop working, revoke the subscription first, then share a fresh link.
- Find the user by pasting their own config or subscription link into the search box, so you know you are checking the right account.

{{< /details >}}

{{< details title="What is a subscription and where do I create it?" closed="true" >}}

<span id="faq-subscription-basics"></span>

A subscription is the user account plus its connection link. On the Users page, click **Create User**; in the dialog, **Service** is required and there is no status field or inbound picker.

- **Data Limit**: the user's quota cap in MB, GB, or TB.
- **Expiry Date**: when validity ends; or, with the **On Hold** toggle, the validity after the first connection.
- **Service**: the shared connection settings come from the service, and its summary appears under the service field.
- After saving, the link and QR code are available from the row icons or the **Links** tab of the edit dialog.

See [Create user](../../users/create-user/) for details.

{{< /details >}}

{{< details title="What do the common user-form terms mean?" closed="true" >}}

<span id="faq-subscription-advanced"></span>

- **Auto Renew**: a new period starts automatically when time or quota runs out; the new period's quota and length are set in the same section.
- **Carry over remaining traffic**: in Auto Renew, unused traffic from the previous period moves into the new one.
- **Reset usage** in the renewal rule: usage is zeroed at renewal.
- **Periodic Usage Reset**: the user's usage is zeroed automatically daily, weekly, monthly, or annually.
- **Revoke subscription**: old links are invalidated and a fresh link is issued.
- **Reset Usage**: the user's usage counters are zeroed.
- **Custom key**: you set the user's credential key yourself instead of using the generated one.
- **Other info**: group, tags, note, Telegram ID, and contact number; it does not affect the user's connection.

{{< /details >}}
