---
title: "Get a single config"
weight: 2
description: "Copy the subscription link, QR code, or individual configs from the row icons or the Links tab."
---

<span id="section-single-config"></span>

For a quick hand-over you do not need to open the edit dialog: each row's icons in the users table reach the link and configs directly. For finer control, the **Links** tab in the edit dialog shows every option in one place.

## Step 1: Copy from the row icons

{{< panel-shot "users-table" "Step 1: Copy from the row icons" >}}

1. **Copy Subscription Link**: copies the user's subscription link.

2. **Copy Configs**: copies the user's configs, to hand over separately from the subscription.

3. **QR Code**: opens the QR dialog. When both are available it has two tabs, **Subscription link** and **Configs**; the Configs tab steps through the configs one by one with the previous/next arrows (or a swipe on touch screens). Clicking the QR image copies the picture itself, and the **Copy** button under it copies the link or config text.

## Step 2: Choose from the Links tab

Open the edit dialog and go to the **Links** tab:

{{< panel-shot "users-edit-links" "Step 2: Choose from the Links tab" >}}

1. **Subscription link**: each link form is listed on its own row — **Username + Key**, **Key** (marked **Recommended**), **Key + Username**, and **Token** — with copy and QR buttons on the row. Take the form you want to hand over; all forms open the same account. If extra subscription domains are configured, the same forms repeat per domain.

2. **Configs**: the list of the user's individual configs; each config has its own copy and QR buttons.

3. **Copy all configs**: copies every config at once.

{{< callout type="info" >}}
The subscription link suits everyday use, because the client fetches fresh configs when it updates. A single config helps when you want to hand over one specific connection, or when the subscription link is unavailable. If old links must stop working, revoke the subscription first, then share a fresh link — revoking invalidates every old link form and every old config at once (see [Renew user](../renew-user/)).
{{< /callout >}}

## Subscription link forms

The edit dialog's **Links** tab lists every form of the same subscription; all of them resolve to the same account and return the same configs, so the choice is about what the URL reveals and survives:

| Form | URL contains | When to use it |
| --- | --- | --- |
| **Username + Key** | Username and credential key | Readable support links; after a rename, newly copied links show the new name and old ones still resolve by key. |
| **Key** (**Recommended**) | Credential key only | Default hand-over: no username in the URL, unaffected by renames. |
| **Key + Username** | Key first, then username | Clients or workflows that expect the key first. |
| **Token** | Legacy subscription token | Compatibility with old clients/links; cleared on revoke. |

When extra subscription domains are configured, each form repeats per domain variant. Row **Copy Subscription Link** copies the primary form. Revoking the subscription or changing the custom credential key invalidates **all** forms and all previously copied configs at once; the retired key cannot be reused, so always send fresh links after a revoke.

## QR dialog

Row **QR Code** (and the QR buttons in **Links**) opens a dialog with **Subscription link** and **Configs** tabs when both exist, defaulting to the subscription; with only one kind it shows that panel directly, and with neither it says no configs are available. The **Configs** tab pages through configs with previous/next arrows, a counter, and swipe. Clicking the QR image copies the image where the browser allows it (otherwise the link text); the copy button under the QR copies the link/config text. There is no download button — screenshot the dialog if you need a file. After creating a user, this dialog opens automatically.


{{< panel-shot "gaps-users-qr" "QR dialog with Subscription link and Configs tabs" >}}

## Client apps

The panel does not push configs into a specific client app and has no per-app import buttons: hand over the subscription link (or its QR) and the customer pastes/scans it into their app's subscription/profile import, then refreshes the subscription there whenever hosts change. A single copied config imports as one static server entry that never updates; use it only for a one-off test or an app without subscription support, and expect to re-send it after host, service, or key changes. **Copy Configs** copies every config newline-separated for apps that accept multi-line import.

What the subscription returns depends on status and settings: Active and On Hold users get the service's real configs; for Expired, Limited, or Disabled users, [subscription placeholders](../admin/subscription-placeholders/) can return a single dummy config named with your message instead of real configs, so the app shows the reason instead of a connection error. The **Links** tab still lists generated configs for non-active users for support purposes, even when the subscription itself returns the placeholder.
