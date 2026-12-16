---
title: "Wallet"
weight: 13
description: "Pay-as-you-go balances for admins: panel-wide activation, price per GB per service, recharges, deductions, and history."
---

{{< edition "premium" >}}

The **Wallet** gives admins a pay-as-you-go balance instead of a fixed traffic limit: the panel owner sets a price per gigabyte for each service, the admin's balance is recharged, and the cost of their users' traffic is deducted from that balance. This page holds the owner's panel-wide configuration, the list of admin wallets, and each admin's own **My wallet** card.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/wallet">Open Wallet</a></p>

{{< callout type="info" >}}
The wallet is available **only in Rebecca Premium** and does not exist in the free (open-source) build — there is no wallet page or wallet charging there at all. Even in Premium, the wallet works only while a valid license key is active; enter the key in **Settings**, on the **Panel** tab under **License**, and use **Save and check**. Without an active license this page shows the premium lock screen and the wallet API answers `402` ("Wallet access needs an active license"); balances, prices, and history are kept, but nothing is charged and the normal traffic limits apply again until the license is active.
{{< /callout >}}

## Who sees what

- **Panel owner** (full-access and sudo admins): the **Wallet settings**, **Prices**, and **Admin wallets** cards for every standard and reseller admin. Owners themselves never have a wallet.
- **Reseller**: their own **My wallet**, plus **Prices** and **Admin wallets** for their own sub-admins only — a reseller sets the token name and prices their sub-admins pay (see [Resellers](../resellers/)).
- **Standard admin**: only their own **My wallet** card and history. A plain admin cannot list other wallets or change prices.

A wallet replaces the admin's traffic limit while it is active: the overall data limit and the per-service traffic limits no longer cap that admin, and the deduction mode decides when money leaves the balance instead. Expiry and the users limit still apply as usual.

## Step 1: Turn the wallet on for the whole panel

Only the owner sees the **Wallet settings** card. It switches the wallet on or off panel-wide and chooses who can have one:

{{< panel-shot "wallet-settings-card" "Step 1: Turn the wallet on for the whole panel" >}}

1. **Enable the wallet** turns the wallet on or off for the whole panel. It is off by default. While it is off, admins use the normal traffic limits, nothing is charged, and existing balances and prices are kept — turning it back on resumes charging from the same balances. Admins disabled only because their wallet ran out come back when the wallet is turned off.

2. **Who can have a wallet** is one of **All admins**, **Selected admins** (only the admins you tick), or **Admins with selected services** (admins who have at least one of the ticked services). A sub-admin also counts as eligible when their reseller is eligible, even if the sub-admin is not ticked themselves.

3. **Save** stores the settings. The panel-wide switch alone charges nobody: after saving, turn the wallet on per admin in the **Admin wallets** list below (Step 3). An admin who is outside the chosen scope is not charged and keeps the normal traffic limits, even if a wallet was created for them earlier.

## Step 2: Prices

The **Prices** card sets the token name and the price per GB of each service:

{{< panel-shot "wallet-prices-card" "Step 2: Prices" >}}

1. **Token name** is the balance unit, for example `Toman`; it is shown next to every balance. It is only a label — the panel does not convert currencies. Keep it short; names longer than 32 characters are cut.

2. **Default price** is the per-GB price for services without their own price.

3. Each service has its own price row. The same value can also be edited in the **Edit Service** dialog as **Wallet price per GB**; both places write the same price. Prices are per gibibyte (1024 MB), can be fractional (for example `2.5`), and must not be negative.

4. **Save** stores the token name and prices. A price change applies from then on; traffic already charged is not recalculated, and price changes are not written to the history.

How the price of one service is resolved for an admin:

- The service's own price wins; if that field is **empty**, the **Default price** is used; only if both are empty is the service free and nothing is deducted. An explicit `0` is a real price: it makes that service free even when a default price is set.
- For a reseller's sub-admin, the reseller's prices are checked first (their service price, then their default price), and only then the owner's prices. So a reseller who sets only a default price overrides the owner's per-service prices for their sub-admins.
- A reseller's own wallet is always charged at the **owner's** prices, shown next to their price fields as **your cost**. If a reseller saves a per-service price below that cost, the panel warns "Saved, but some prices are lower than your cost" — the price is still saved, and the reseller then loses the difference on every gigabyte their sub-admins use.
- A reseller can leave the token name empty; their sub-admins then see the owner's token name.

## Step 3: Admin wallets

The **Admin wallets** card lists the admins you manage with their deduction mode and balance. Amounts are in the token set in Step 2:

{{< panel-shot "wallet-accounts-card" "Step 3: Admin wallets" >}}

1. **Deduction** shows when each admin is charged: **On usage** (as users really consume traffic) or **On creation** (when volume is given to a user). Admins without a wallet show **No wallet** and use the normal traffic limits.

2. **Settings** opens the wallet dialog for that admin, where you pick **No wallet**, **On creation**, or **On usage** and save. A new wallet starts at balance `0`, so recharge it before the admin relies on it. Switching between **On creation** and **On usage** keeps the balance. Choosing **No wallet** deletes the wallet account: the balance is gone, and turning the wallet on again later starts from `0` (the old history entries remain in the ledger).

3. **Recharge** adds or removes balance (below).

4. **History** opens the admin's wallet ledger (below).

### Recharge and deduction

{{< panel-shot "wallet-recharge-dialog" "Recharge and deduction" >}}

1. Pick **Recharge** to add balance or **Deduction** to take balance away manually, for example to correct a mistake or settle an offline payment.

2. **Amount** is in the token unit and can be fractional; it must not be zero. A deduction can take the balance below zero.

3. **Note** is optional free text stored with the entry, for example "Monthly top-up".

4. **Save** applies the change immediately. If the admin was disabled because an on-usage wallet ran out, a recharge that brings the balance above zero brings the admin and their users back automatically.

When a reseller recharges a sub-admin, the reseller's own balance does **not** go down: the top-up is a credit limit you grant, and your own wallet is charged later, at the owner's prices, when the sub-admin's users actually consume traffic (on usage) or are given volume (on creation) — matching your own deduction mode. The same applies to the owner recharging a reseller: no other balance is debited.

### History

{{< panel-shot "wallet-history-dialog" "History" >}}

The history lists every movement with its time, type, service, volume, and signed amount:

- **Recharge** and **Deduction** are the manual top-ups and manual deductions from the dialog above.
- **Usage** entries are the on-usage charges. They are grouped per service into one entry per hour, so a busy admin does not get one row per traffic report.
- **Volume given** entries are the on-creation charges, recorded when volume is given to a user.

## Step 4: The two deduction modes

- **On usage**: the price is deducted as users really consume traffic, at the price of the service each user belongs to. The balance can go below zero between traffic reports. When the balance reaches zero or below, the admin is disabled with the reason `wallet_exhausted` and their users are disabled with them; a recharge above zero re-enables both. Existing users keep working while the balance is positive, and creating users is not blocked by a low balance — only the empty balance stops everything.
- **On creation**: the price is deducted when volume is given to a user — creating a user or raising a user's data limit charges for the added volume at that service's price. Lowering a limit or deleting a user does not refund the charge. Existing users keep working when the balance runs out, but creating users and raising volume is blocked until the balance covers the added volume; at a zero or negative balance, user management is blocked even for changes that add no volume, so recharge first. The error shown is "Your wallet balance is not enough" (موجودی کیف پول شما کافی نیست).

If the admin belongs to a reseller, both wallets can be charged for the same traffic: the sub-admin at the reseller's prices and the reseller at the owner's prices, each in its own deduction mode. If the reseller's on-usage wallet runs out, the sub-admins are disabled too, even if their own balances are positive; if the reseller's on-creation wallet cannot cover the volume, the sub-admin's create/raise is blocked with a "contact support" message instead of the wallet error.

## Step 5: My wallet

Every admin who has a wallet sees their own **My wallet** card on this page:

{{< panel-shot "wallet-my-wallet-card" "Step 5: My wallet" >}}

1. **Balance** is your current balance and **Deduction** is your deduction mode. A negative balance means the last usage charges took you below zero; recharge to cover it.

2. **Daily spend (7 days)** is your average daily spend over the last seven days (usage and volume-given charges divided by seven), and **Days left** estimates how long the balance lasts at that rate. With no spend in the last seven days there is no forecast.

3. **Your prices per GB** lists the default price and the price you pay for each service you can use, after the resolution rules in Step 2. A price of `0` (free) means that service costs you nothing.

If your wallet is not enabled, ask the panel owner to turn it on for you. When the balance runs out, contact support or the owner to recharge — there is no self-service top-up or payment gateway in the panel.

## When the license or the wallet is off

- **License inactive or expired**: the wallet page is locked, wallet API calls answer `402`, and charging stops. Wallets stop replacing traffic limits, so the normal limits apply; an admin disabled only for an empty wallet is re-enabled. Balances and history are kept and resume when a valid license is active again. The license is re-checked periodically (every two hours) and right after you save a key; if the license server cannot be reached, the last valid result keeps working until its validity window ends.
- **Wallet turned off by the owner**: the same, except the owner can still open the page and turn it back on; other wallet actions answer that the wallet is turned off.
- **Admin outside the scope**: that admin is simply not charged and keeps the normal limits, whatever their stored balance says.
