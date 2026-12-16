---
title: "My account"
weight: 1
description: "Review your admin usage and limits, manage your password and two-factor authentication, and create personal API keys."
---

<span id="section-myaccount"></span>

**My Account** shows the usage, limits, and controls for the administrator account that is currently signed in. The page has three tabs: **Info**, **Security**, and **API Keys**. **Info** is always listed, but the whole page is blocked when the My Account self-permission is off; **Security** appears when you may change your password, manage sessions, or manage 2FA, and **API Keys** when that self-permission is on. If a tab is missing, ask a senior admin to enable the matching permission. Full-access admins always see all three.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/myaccount">Open My Account</a></p>

## Step 1: Review usage and limits on the Info tab

{{< panel-shot "my-account-info" "Step 1: Review usage and limits on the Info tab" >}}

1. The cards at the top summarize the account: **Data usage** and the remaining traffic, the **User limit** (users created out of the allowed maximum), and **Days remaining** on the admin account.

2. If your account is limited by **created traffic**, the cards show the created volume and what remains of it; if it is limited by consumption, they show used traffic instead. With per-service limits, **Service balances** shows the remaining traffic of each assigned service separately.

3. Use the **24H**, **7D**, **30D**, and **90D** presets — or a custom **Relative** / **Absolute** date range — on the daily usage chart to review consumption over the selected period. On used-traffic accounts without per-service limits, a **Per-node usage** chart beside it breaks the same period down by node.

## Step 2: Manage sign-in security on the Security tab

{{< panel-shot "my-account-security" "Step 2: Manage sign-in security on the Security tab" >}}

1. **Change Password**: click **Change password**, enter your **Current password** and **New password** (the generate button fills a strong one), and click **Save**. After the change you are signed out and must sign in again with the new password.

2. **Two-factor authentication**: click **Enable 2FA**, scan the QR code with your authenticator app (or enter the secret shown under it), type the 6-digit code, and click **Confirm**. Sign-in then requires an authenticator code. **Disable 2FA** asks for your current password and a 6-digit code before removing that step.

3. **Login sessions**: each active session shows browser, operating system, device type, IP address, and **Last seen**; your own session is marked **Current**. Click **Log out** on a session to sign that device out — logging out the current session signs you out here too.

## Step 3: Create and delete API keys on the API Keys tab

{{< panel-shot "my-account-api-keys" "Step 3: Create and delete API keys on the API Keys tab" >}}

1. Keys are listed masked, with only the last characters visible; each row also shows when the key was created, when it expires, and when it was last used.

2. Click **Create API Key**, choose a **Lifetime** — **1 month**, **3 months**, **6 months**, **12 months**, or **Forever** — and click **Create**.

3. **Your API key** is shown only once, with a copy button. Copy it immediately and store it somewhere safe, then **Close**; afterwards only the masked form appears in the list.

4. To delete a key, click the delete button on its row, enter your **Current password** in the **Delete API Key** dialog, and click **Delete**. A deleted key can no longer be used.

{{< callout type="warning" >}}
An API key is like a password and inherits its owner's permissions and limits. Create a separate key for each use, keep lifetimes as short as practical, and delete keys you no longer use.
{{< /callout >}}
