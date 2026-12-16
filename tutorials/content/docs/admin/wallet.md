---
title: "Wallet"
weight: 13
description: "Pay-as-you-go balances for admins: panel-wide activation, price per GB per service, recharges, and history."
---

The **Wallet** gives admins a pay-as-you-go balance: the panel owner sets a price per gigabyte for each service, the admin's balance is recharged, and the cost of their users' traffic is deducted from that balance. This page holds both the owner's panel-wide configuration and each admin's **My wallet** card.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/wallet">Open Wallet</a></p>

{{< callout type="info" >}}
The wallet is available only in Rebecca Premium and does not exist in the free (open-source) build — there the feature is disabled and marked 'Coming soon'. Even in Premium, the wallet works only while a valid license key is active; enter the key in Settings, on the Panel tab under License. Without an active license this section stays locked.
{{< /callout >}}

## Step 1: Turn the wallet on for the whole panel

The **Wallet settings** card switches the wallet on or off panel-wide and chooses who can have one:

{{< panel-shot "wallet-settings-card" "Step 1: Turn the wallet on for the whole panel" >}}

1. **Enable the wallet** turns the wallet on or off for the whole panel. While it is off, admins use the normal traffic limits, nothing is charged, and balances are kept.

2. **Who can have a wallet** is one of **All admins**, **Selected admins** (only the admins you tick), or **Admins with selected services** (admins who have at least one of the ticked services).

3. **Save** stores the settings. After the panel-wide switch, turn the wallet on per admin in the admin list below.

## Step 2: Prices

The **Prices** card sets the token name and the price per GB of each service. An empty price means that service is free and nothing is deducted.

{{< panel-shot "wallet-prices-card" "Step 2: Prices" >}}

1. **Token name** is the balance unit, for example `Toman`; it is shown next to every balance.

2. **Default price** is the per-GB price for services without their own price.

3. Each service has its own price row; the same value appears in the Edit Service dialog as **Wallet price per GB**.

4. **Save** stores the prices.

Resellers can set their own token name and prices for their admins; there, an empty price uses the owner's price.

## Step 3: Admin wallets

The **Admin wallets** card lists every admin's balance. Amounts are in the token you set in Step 2.

{{< panel-shot "wallet-accounts-card" "Step 3: Admin wallets" >}}

1. The **Deduction** column shows when each admin is charged: **On usage** (as users really consume traffic) or **On creation** (when volume is given to a user).

2. **Recharge** adds balance to that admin.

3. **History** opens the admin's full wallet ledger; recharges, deductions, usage, volume given, and price changes are recorded with the balance after each entry.

4. **Settings** changes that admin's wallet settings, including the deduction mode. **No wallet** means the admin uses the normal traffic limits.

The two deduction modes differ:

- **On usage**: the price is deducted as users really consume traffic. When the balance runs out, the admin's users are disabled and come back after a recharge.
- **On creation**: the price is deducted when volume is given to a user. Existing users keep working when the balance runs out, but creating users and raising volume is blocked.

## Step 4: My wallet

Every admin who has a wallet sees their own **My wallet** card on this page:

{{< panel-shot "wallet-my-wallet-card" "Step 4: My wallet" >}}

1. **Balance** is your current balance and **Deduction** is your deduction mode.

2. **Daily spend (7 days)** is your average daily spend over the last seven days, and **Days left** estimates how long the balance lasts at that rate.

3. **Your prices per GB** lists the default price and your price for each service.

If your wallet is not enabled, ask the panel owner to turn it on for you. When the balance runs out, contact support or the owner to recharge.
