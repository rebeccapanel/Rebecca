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
