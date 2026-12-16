---
title: "My Account"
weight: 23
description: "Review your own usage and limits, manage your password and two-factor authentication, close login sessions, and create or delete personal API keys."
adminOnly: true
---

<span id="section-my-account-page"></span>

**My Account** shows the usage, limits, and security controls of the administrator account you are currently signed in with. It has three tabs — **Info**, **Security**, and **API Keys** — and the hashes `#info`, `#security`, and `#api-keys` link straight to each tab.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/myaccount">Open My Account</a><a class="rb-panel-button" href="#" data-panel-route="/myaccount#security">Go to Security</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/myaccount#api-keys">API Keys</a></p>

## Step 1: Who sees what

Access to this page is controlled by the self permissions, not by role alone. They default to on for every role — **Standard**, **Reseller**, and **Sudo** — and a senior admin can switch each one off; a **Full access** admin always has all of them and they cannot be switched off for that account.

| Self permission | What it opens |
| --- | --- |
| `self_myaccount` | The page itself and the **Info** tab; when off, the whole page is blocked with "Access to MyAccount is disabled for your account" and the other tabs are hidden too |
| `self_change_password` | The **Change Password** card on the Security tab |
| `self_2fa` | Enabling and disabling two-factor authentication |
| `self_sessions` | The **Login sessions** list and closing sessions |
| `self_api_keys` | The **API Keys** tab |
| `self_placeholders` | Subscription placeholders for your own users; not on this page — see [Subscription placeholders](../subscription-placeholders/) (defaults off for Standard and Reseller, on for Sudo) |
| `self_myhosts` | Personal host names and visibility; see [MyHosts](../myhosts/) |

The **Security** tab appears when at least one of change-password, 2FA, or sessions is on, and each card inside it follows its own permission. If a tab is missing, ask a senior admin to enable the matching permission under [Admins](../admins/).

{{< callout type="info" >}}
There is **no editable profile** on this page: you cannot change your own username, role, **Telegram ID**, group, or tags — a senior admin sets those under [Admins](../admins/), and there is no self-service Telegram linking in the panel. Your per-admin subscription domain is also set in Settings, on the Subscriptions tab, and the subscription announcement is a global setting on that same tab, not a personal setting here.
{{< /callout >}}

## Step 2: Info tab — your usage and limits

{{< panel-shot "my-account-info" "Step 2: Info tab — your usage and limits" >}}

1. The three cards at the top summarize the account: used or created traffic with its remaining amount and limit, the **User limit** with created, remaining, and maximum users, and **Days remaining** on the admin account. Any limit that is not set shows **Unlimited**, and an expired account shows the expired state instead of days. The user count includes both **active** and **on-hold** users.

2. The badge next to the remaining days shows the accounting basis: **Used traffic** is what your users actually consumed, **Created traffic** is the total volume you allocated to users; in the second mode the card titles switch to created-traffic wording. Each card's meter turns yellow at 70% and red at 90%.

3. With **per-service traffic limits** (Service limits) enabled for you, **Service balances** shows one card per assigned service: service name, that service's own basis, used, limit, and remaining traffic, created and remaining users, the account's remaining days, and that service's daily chart. The top card then summarizes all services, while each service limit applies separately — exhausting one service closes only that service's users.

4. The **Daily usage** chart shows the trend for the selected range, with the range total above it. Change the range with the **24H**, **7D**, **30D**, and **90D** presets or a custom **Relative** / **Absolute** range; the default is the last 30 days.

5. On used-traffic accounts without per-service limits, a **Per-node usage** donut beside the daily chart breaks the same range down by node (with **Master** for traffic on the main server itself). It is not shown in created-traffic mode or with per-service limits.

What happens when a traffic limit or the expiry date is reached, and how usage is recorded and reset, is covered in [Usage](../usage/).

## Step 3: Change your password

{{< panel-shot "my-account-security" "Step 3: Security tab — sign-in security and login sessions" >}}

On the **Security** tab, click **Change password** on the **Change Password** card.

{{< panel-shot "my-account-change-password" "Step 3: Change password dialog" >}}

1. Enter your **Current password** and **New password**; the new password needs at least 6 characters, and the sparkle button next to it generates a random 12-character one. The eye buttons reveal each field.

2. Click **Save**. A wrong current password is rejected and nothing changes.

3. After a successful change, **all of your login sessions are closed** and you are signed out of the panel; sign in again with the new password. API keys are not revoked by a password change and keep working (Step 6).

{{< callout type="warning" >}}
**New-device rule:** if your current session is less than 24 hours old and another active session exists on your account, changing the password and closing other sessions are blocked until that device's first 24 hours pass. This stops a fresh, unknown sign-in from immediately changing the password and locking the owner out; it does not apply when this device is the only active session.
{{< /callout >}}

## Step 4: Two-factor authentication (2FA)

On the same Security tab, the **Two-factor authentication** row shows the current state with an **Enabled** badge or the disabled state.

### Enable it

1. Click **Enable 2FA** to open the setup dialog.

{{< panel-shot "my-account-2fa-setup" "Step 4: Enable 2FA — QR code and secret" >}}

2. Scan the QR code with an authenticator app (such as Google Authenticator or Aegis); if scanning is not possible, enter the secret shown under the QR code manually. Codes are 6 digits on a 30-second cycle, and the phone and server clocks must agree.

3. Type the 6-digit code from the app into the field under the QR code and click **Confirm**. Until you confirm, 2FA is not enabled and closing the dialog cancels setup; reopening it generates a fresh secret each time.

4. After enabling, your current session stays signed in but **all other login sessions are closed**, and the next sign-in asks for an authenticator code after the password. Each code works only once, and after 5 wrong codes in a row during one sign-in, that sign-in attempt is cancelled and you start over.

### Disable it and recovery

1. Click **Disable 2FA**.

{{< panel-shot "my-account-disable-2fa" "Step 4: Disable 2FA — password and code" >}}

2. In the dialog, the first field is your **current password** and the second is the **6-digit code** from the authenticator app (the fields have no labels); enter both and click **Disable**. Your other sessions are then closed and sign-in needs only the password again.

{{< callout type="warning" >}}
**There are no recovery codes.** If you lose the phone or authenticator app, you cannot sign in by yourself; a senior admin with the manage-2FA permission must reset or remove 2FA for your account under [Admins](../admins/) (which also closes all of your sessions). If 2FA is required for your account, after disabling or a reset you must set it up again at the next sign-in before reaching the panel.
{{< /callout >}}

## Step 5: Login sessions

The **Login sessions** section on the Security tab lists every active browser session on your account; expired or closed sessions are not shown, and a session lives at most 90 days.

1. Each row shows the browser and its version, operating system, device type (**Desktop**, **Mobile**, or **Tablet**), IP address, and **Last seen**; this browser's session is marked **Current**.

2. The **Log out** button on a row signs that device out immediately. Logging out the current session signs you out here too.

3. Closing other sessions follows the same new-device rule as Step 3: a device signed in less than 24 hours ago cannot close other sessions while another active session exists.

If you see a session you do not recognize, close it, change your password (which closes every session), and review your API keys in the next step — a password change and session closes do not revoke API keys.

## Step 6: API keys

{{< panel-shot "my-account-api-keys" "Step 6: API Keys tab" >}}

An API key is for bots and automation and is sent as an `Authorization: Bearer` header instead of signing in with password and 2FA. Each key carries exactly its owner's role, permissions, services, and limits — there is no narrower scope you can set per key — so a Sudo or Full access admin's key is exactly that powerful.

1. Keys are listed masked, with only the last characters visible; each row shows **Created**, **Expires**, and **Last used**, and an unused key reads "Never used".

2. To create one, click **Create API Key**.

{{< panel-shot "my-account-create-api-key" "Step 6: Create API Key — choose a lifetime" >}}

3. Choose a **Lifetime** — **1 month** (30 days), **3 months** (90 days), **6 months** (180 days), **12 months** (365 days), or **Forever** — and click **Create**. Creating a key does not ask for your password.

4. **Your API key** is shown only that once, with a copy button. Copy it immediately and store it somewhere safe, then **Close**; afterwards only the masked form appears in the list, and a lost key cannot be recovered — delete it and create a new one.

5. To delete (revoke) a key, click the delete button on its row, enter your **Current password** in the **Delete API Key** dialog, and click **Delete**. A deleted or expired key is no longer accepted.

Key points about keys:

- Changing your password, enabling or disabling 2FA, and closing sessions do not revoke API keys; delete a leaked key itself.
- If your account is disabled or expires, its keys stop working too, and undeleted keys work again when the account is re-enabled.
- A senior admin (Sudo and Full access) can create keys for other admins or delete their keys under [Admins](../admins/); keys for a Full access admin cannot be created that way — that admin creates their own here.
- Create a separate key per use with the shortest practical lifetime, avoid **Forever**, and find unused keys by **Last used** and delete them.
- Each admin can hold at most 20 keys; delete an unused one when you hit the cap. Keys cannot create new keys — creating one requires a normal signed-in session, and the new-device rule from Step 3 also blocks creating a key during a session's first 24 hours while another active session exists.
