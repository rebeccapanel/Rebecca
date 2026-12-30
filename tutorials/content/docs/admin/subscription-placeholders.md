---
title: "Subscription placeholders"
weight: 12
description: "Show a clear message instead of connection details when a subscription is expired, has used its traffic, or is disabled."
adminOnly: true
---

Subscription placeholders replace the real connection details with a short message when a subscription can no longer be used. You set a separate message for each of the three states — **expired**, **limited** (traffic limit reached), and **disabled** — and the user receives a single dummy config named with your message instead of the list of real configs. The client still receives a valid subscription, and the message explains why it has stopped: instead of an unexplained connection error, the user sees the reason in the config name.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/placeholders">Open Placeholders</a></p>

Placeholders affect only users whose status is expired, limited, or disabled. **Active** and **on_hold** users are not changed and keep receiving their real configs.

## What the client receives

When a placeholder applies to a user, the real configs are not generated at all, and every subscription format contains only the one dummy config:

| Subscription format | Output |
| --- | --- |
| Share links (V2Ray and related clients) | One dummy VMess link pointing at `127.0.0.1` port `1` with a zero UUID; the message is the config name (ps). If the output format is Base64, that single link is delivered Base64-encoded. |
| Outline | One dummy Shadowsocks server at `127.0.0.1:1`, named with the message. |
| Clash and Clash Meta (Mihomo) | A YAML file with one dummy proxy named "message-1" and a group named with the message itself. |
| Xray/V2Ray JSON and sing-box | The same dummy config as the only outbound in the JSON template, named with the message. |
| OpenVPN, WireGuard, and AmneziaWG profiles | A text file whose only line is `#` followed by the message; it contains no keys or server addresses. |
| Subscription web page | The page still opens, but it carries the dummy config instead of the real ones, and the OpenVPN, WireGuard, and similar profile download links are empty. How the message is presented depends on your subscription page template. |

The subscription headers (profile title, support URL, update interval, and the usage and expiry figures in `subscription-userinfo`) are sent unchanged, and a configured [announcement](#announcement) is still sent as well; see [Security](#security).

## Prerequisites and permissions

- **Full-access** admins, and **sudo** admins with the **Subscription settings** (Subscriptions) permission, can see and edit the defaults of every service and the specific settings of every admin.
- A standard admin with the **Manage own placeholders** (`self_placeholders`) permission sees and edits only their own settings, for the services assigned to them; the service defaults are not available to them. This permission is off by default for standard admins and must be granted explicitly.
- At least one service must be assigned to the admin; otherwise the page shows **No assigned services** and there is nothing to configure.

## Step 1: Choose the configuration scope and service

{{< panel-shot "placeholders-form-card" "Step 1: Choose the configuration scope" >}}

1. The band at the top summarizes every settings row. Each row is either one service's default or one admin's setting for one service, so the large number counts rows, not services. Next to it you can see how many admins have services and how many **Service defaults** there are. The **Use placeholders for this service** row counts rows where placeholders are switched on directly, and the **Use the service default** row counts admins who inherit the default; the remaining rows appear as disabled in the distribution bar. Note that an inheriting row is counted as inheriting even when the service default is enabled; it is never counted as enabled. A standard admin with the `self_placeholders` permission sees only their own rows in this band.
2. Under **Configuration scope**, choose what you are editing: the **Service defaults** that apply to every admin of a service, or one named admin's specific settings. This selector is shown only to full-access admins and sudo admins with the Subscriptions permission; a standard admin always edits their own settings. Only admins with at least one assigned service appear in the admin list.
3. Under **Service**, choose the service whose setting you are editing. In the defaults scope every service is listed; in an admin's scope, only the services assigned to that admin.

{{< callout type="warning" >}}
Switching the scope or the service discards unsaved edits. Nothing takes effect before you click **Save changes**, so save before moving between scopes.
{{< /callout >}}

## Step 2: Inheritance and enabling

1. **Use the service default** appears only in an admin-specific scope. While it is on, that admin uses the service default exactly for that service, and the enable switch and all three messages are locked, showing the default values. Turn it off only when this admin needs different placeholder messages for this service; the fields then become editable, starting from the default values. If you turn it back on and save, the admin's specific setting is deleted and inheritance resumes.
2. **Use placeholders for this service** activates the messages in this scope. While the switch is off, the messages you wrote are not shown. Only inactive users owned by this admin in this service are affected; in the service-default scope, the users of every admin who inherits the default.

Everything starts switched off: a service that has never had anything saved has no placeholders, and the three default English messages below appear in the fields.

## Step 3: Write the three messages

Each state has its own single-line message field:

1. **Expired subscription message** is shown when the subscription has passed its expiry date. Default: `Subscription expired`
2. **Traffic limit message** is shown when the subscription has used all available traffic. Default: `Traffic limit reached`
3. **Disabled subscription message** is shown when the subscription has been disabled manually. Default: `Subscription disabled`

If you leave a field empty (or write only spaces), the default English message for that state takes its place when you save; emptying a field is not a way to remove the message. Leading and trailing spaces are also trimmed on save.

Each message is limited to **255 bytes**, not 255 characters. The input field accepts up to 255 characters, but the server measures length in bytes, and Persian characters take two bytes each in UTF-8, so a fully Persian message fits only about 127 characters and reaches the limit sooner than it looks. Emoji take four bytes. A longer message is rejected on save with the error "placeholder messages must be 255 characters or fewer". The limit applies to the stored text, before variables are substituted; the rendered message can be longer.

## Step 4: Save and check the result

1. Click **Save changes**. The "Placeholder settings saved" notice means the setting is in effect; if saving fails, an error notice shows the reason and nothing is stored.
2. To check, refresh the subscription of an expired, limited, or disabled user of that admin and service in a client, or open it in a browser. You should see only the dummy config named with the message. Also check an active user of the same service to confirm their real configs are untouched.

## Variables in the message text

Below the fields, **Available variables** lists the five most common variables: `{USERNAME}`, `{STATUS_TEXT}`, `{DATA_USAGE}`, `{DATA_LIMIT}`, and `{EXPIRE_DATE}`. These chips are display only and do not insert anything when clicked; type or paste the variable into the message yourself. Variables are replaced with the user's current values when the subscription is opened.

More variables work than the page shows. The full list of variables usable in a message:

| Variable | Replaced with |
| --- | --- |
| `{USERNAME}` | The username |
| `{STATUS_TEXT}` | The status as English text: `Expired`, `Limited`, or `Disabled` |
| `{STATUS_EMOJI}` | The status emoji: ⌛️ for expired, 🪫 for limited, ❌ for disabled |
| `{DATA_USAGE}` | Traffic used, human-readable, such as `12.50 GB` |
| `{DATA_LIMIT}` | The traffic limit, human-readable; `∞` for unlimited |
| `{DATA_LEFT}` or `{REMAINING_DATA}` | Remaining traffic, human-readable; `∞` for unlimited, never below zero |
| `{EXPIRE_DATE}` | The expiry date as `YYYY-MM-DD` (Gregorian); `∞` when there is no expiry |
| `{JALALI_EXPIRE_DATE}` | The expiry date in the Jalali calendar, as `YYYY-MM-DD`; `∞` when there is no expiry |
| `{DAYS_LEFT}` | Days left until expiry; `∞` when there is no expiry, `0` after expiry |
| `{TIME_LEFT}` | Time left in compact form, such as `2m 5d` or `1h 30m`; `∞` when there is no expiry, `0` after expiry |
| `{id}` or `{user_id}` | The user's numeric ID |
| `{username}` | The username (same as `{USERNAME}`) |
| `{status}` | The raw status: `expired`, `limited`, or `disabled` |
| `{used_traffic}` | Traffic used in bytes, as a raw number |
| `{data_limit}` | The traffic limit in bytes, as a raw number; if no limit is set, the variable itself stays literal |
| `{expire}` | The expiry time as a Unix timestamp (seconds); if no expiry is set, the variable itself stays literal |

### How values are formatted

- Traffic figures use a 1024 base with two decimals: `B`, `KB`, `MB`, `GB`, `TB`, and `PB`; only bytes have no decimals, such as `512 B`. Unlimited traffic, unlimited remaining traffic, and unlimited date and time are all shown as `∞`.
- The expiry date is computed in UTC, not in the panel's or the user's timezone; near midnight it can differ from the local date by a day. The Jalali date is converted from that same UTC date.
- The status text is always English, regardless of the panel language.
- `{DAYS_LEFT}` is at least `1` before expiry and counts a partial day as a whole day: expiry in one hour shows `1`, and expiry in 25 hours shows `2`.
- In `{TIME_LEFT}`, the letter `m` means two things: in `2m 5d` it is months (30 days each), and in `1h 30m` it is minutes. If that ambiguity would confuse your users, use `{DAYS_LEFT}` instead.

### Variable syntax rules

- A variable must be written exactly, with braces, and matching is case-sensitive: `{USERNAME}` works, but `{Username}` and `USERNAME` without braces stay literal in the message.
- An unknown or misspelled variable is not removed; it is shown to the user exactly as written. Check the spelling before saving.
- There is no escaping, no conditionals, no fallback values, and no custom formatting. You can repeat a variable several times in one message, and every occurrence is replaced.
- Three variables do not work in messages and stay literal: `{SERVER_IP}`, `{PROTOCOL}`, and `{TRANSPORT}` (and their lowercase forms). They only have meaning in host fields; see [The same variables in hosts](#the-same-variables-in-hosts). `{SERVER_IPV6}` is always replaced with an empty string and disappears from the message.

## Worked example

Suppose user `alice` has expired, used 12.50 GB of a 50 GB limit, and her expiry date was 15 January 2026 (UTC). If you write the expired message as:

```text
{STATUS_EMOJI} {USERNAME} — اشتراک شما در {JALALI_EXPIRE_DATE} منقضی شد. مصرف: {DATA_USAGE} از {DATA_LIMIT}، باقی‌مانده: {DATA_LEFT} ({STATUS_TEXT})
```

the user sees this config name in the client:

```text
⌛️ alice — اشتراک شما در 1404-10-25 منقضی شد. مصرف: 12.50 GB از 50.00 GB، باقی‌مانده: 37.50 GB (Expired)
```

## Precedence of settings

For each user, the effective setting is chosen in this order:

1. The **admin-specific setting** for that admin and service, if one has been saved. Even if its enable switch is off, this setting wins and the lower levels are ignored.
2. The **service default**, if anything has been saved for that service. A saved default with the switch off also wins, and turns placeholders off for every admin who inherits that service.
3. The **legacy global setting**: a single message for all three states from the older subscription settings. It applies only when neither an admin-specific setting nor a service default has been saved.

What this means in practice:

- Saving a switched-off setting is the reliable way to turn placeholders off for a scope: even if the legacy global setting is still enabled, the legacy message no longer appears.
- A service where nothing has ever been saved, whose admin has no specific setting either, may still show a message because of the legacy global setting, even though its switch looks off on this page.
- A user with no service is covered only by the legacy global setting; service defaults and admin-specific settings do not affect them.
- A user who has a service but no admin follows that service's default.

## The same variables in hosts

The same variables also work in host fields: in a host's **Remark**, address, SNI, host, and path, they are substituted per user when configs are built. In hosts, three more variables have meaning: `{PROTOCOL}`, the inbound protocol (such as `VLESS`); `{TRANSPORT}`, the inbound transport (such as `WS`, or `TCP` when no transport is set); and `{SERVER_IP}`, the address of the first connected node. The lowercase forms `{protocol}` and `{transport}` work too. None of these three is available in placeholder messages, because a message is not tied to a specific host or inbound. `{SERVER_IPV6}` is always empty in hosts as well.

## Announcement {#announcement}

The **Announcement** and **Announcement link** in [Settings](../../settings/#announcement) are separate from placeholders: a short note (up to 128 characters) that supported clients such as v2box and Throne show from the `announce` and `announce-url` subscription headers. The same variables as in placeholder messages work in both fields.

The two features do not replace each other. The announcement is sent for every user, including an expired, limited, or disabled user who is receiving a placeholder dummy config, and it does not change the placeholder message. If you do not want an announcement shown to inactive users, clear it in Settings; there is no per-status switch.

## Security

- When a placeholder applies, real addresses, IDs, passwords, and host remarks do not appear in the subscription output; the dummy config points at `127.0.0.1:1` and cannot connect. OpenVPN, WireGuard, and similar profile download links also come back empty on the subscription page and in the subscription info.
- The subscription headers do not change: the profile title, support URL, update interval, and `subscription-userinfo` with the real usage, traffic limit, and expiry time are still sent, and clients display them. A configured announcement (`announce` / `announce-url`) is sent too. Placeholders do not hide this information.
- Anyone holding the subscription link can see the message itself. If you use variables such as `{USERNAME}` or `{DATA_USAGE}`, those values appear in the config name; do not write sensitive information such as server addresses or private links into the message text.

## Troubleshooting

### The message does not appear

1. Make sure **Use placeholders for this service** is on in the right scope, that you clicked **Save changes** afterwards, and that you saw the success notice. An unsaved edit, or one discarded by switching scopes, has no effect.
2. Check the user's status: placeholders appear only for expired, limited, and disabled users. An active or on_hold user always receives real configs.
3. Check that you edited the right scope: the user must belong to that admin and that service. If a saved admin-specific setting is switched off, an enabled service default does not reach that admin's users; either switch the specific setting on, or turn **Use the service default** on and save to resume inheritance.
4. Refresh the subscription in the client; it may still hold the previous output. To be sure, open the subscription link directly in a browser.

### An old or unfamiliar message appears

If you see a message you did not write on this page, the legacy global setting is most likely still enabled and nothing has been saved yet for that service and admin. Save the setting you want on this page once; from then on it wins and the legacy message is set aside. To turn placeholders off completely, save the setting with the switch off.

### Persian message length error

If saving is rejected with a length error, the message is over 255 bytes. Shorten the Persian text; about 127 Persian characters is the practical ceiling, and emoji and variables count against the same budget. The character count in the input field is not a reliable guide for Persian.

### A variable appears literally in the message

Compare the variable character by character with the table above: the braces are required and case matters. `{SERVER_IP}`, `{PROTOCOL}`, and `{TRANSPORT}` are never substituted in a message, and `{data_limit}` and `{expire}` stay literal when no traffic limit or expiry date is set.

## Low traffic and expiry warnings

An active user can get one extra entry next to the real configs before the subscription ends:

- **Warn at used traffic (%)** adds the low traffic message once that share of the data limit is used.
- **Warn when days left** adds the expiry message once that many days or fewer remain.

`0` turns a warning off. The messages accept the same variables as the other placeholders, including `{DATA_LEFT}` and `{DAYS_LEFT}`. These warnings work even when placeholders for inactive users are turned off.

In the API they are the `warnings` object of `/api/settings/placeholders`. A request without it keeps the stored values.
