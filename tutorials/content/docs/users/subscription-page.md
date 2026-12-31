---
title: "Subscription page"
weight: 7
description: "What a user sees when they open their subscription link in a browser: usage, configs, formats, apps, languages, and themes."
---

<span id="section-subscription-page"></span>

When a user opens their subscription link in a browser, Rebecca serves a self-contained web page instead of raw configs: account status, usage, the config list, recommended apps, and one-tap import. The same link in a client app returns configs in the format that app expects (see [Formats](#formats)). Treat the link as a credential — anyone who has it can see the account and copy its configs.

{{< panel-shot "subscription-page-desktop" "Subscription page with announcement banner, usage rings, and account card" >}}

## Account card and usage rings

The top bar shows the profile title (or **Rebecca** when no title is set), an **online now** badge with the number of distinct IPs connected right now when it is above zero, and buttons for support, language, and theme. An optional **Alerts** button appears when [web push alerts](#admin-settings-that-affect-the-page) are enabled.

The account card shows the username, service name, and status badge, with two rings:

| Element | Meaning |
| --- | --- |
| Data ring | Percent of the data limit used. With no limit it shows the used amount instead of a percent. |
| Time ring | Whole days remaining until expiry; **Never** with no expiry, and **Starts on first connect** for On Hold. |
| **Used / Total / Remaining** | Used traffic, data limit (or **Unlimited**), and what is left. |
| **Expires** | Expiry date with a relative label (for example "in 20 days"). |
| Usage bar | Used against total with the same percent as the data ring. |
| **Last online** / **Member since** | Last connection time (or **Online now** / **Never connected**) and account creation date. |
| **Device limit** / **Lifetime used** | Shown when set / recorded: the IP limit and total usage including past resets. |
| **Quota reset** | For daily/weekly/monthly/yearly reset strategies: the strategy, next reset date, and a live countdown. |
| **Reserved plan** | When a next plan is queued, it is shown as activating automatically. |

## Usage history and server breakdown

Below the account card, **Usage history** charts recorded usage with **24H**, **7D**, **30D**, and **90D** ranges. The 24H range uses hourly points; the others use daily points. The card also shows the period total, daily average, peak day, a pace forecast (estimated depletion date, or whether data lasts until the next reset or expiry), and threshold notices at 50%, 80%, 90%, and 100% of the limit.

**By server** breaks the same period down per node/server with each server's share, so a user can see where their traffic went. History only exists while usage recording is on (Settings → Nodes → **Record user usage samples**); with no samples the card says no usage is recorded yet.

## Configurations

{{< panel-shot "subscription-page-mobile" "Subscription page on a phone" >}}

The **Configurations** card lists every config with its name and protocol. From here the user can:

- **Copy sub** — copy the subscription link; **Copy all** — copy every config, one per line.
- Open the **Subscription format** modal or the subscription **QR code** (see [Formats](#formats)).
- **Search configs** by name, and filter by protocol chip (**All** plus each protocol present). **Group by country** groups the list under country headings derived from config names.
- **Select** several configs and **Copy selected**, or **Export configs** / **Export JSON** to a file.
- Open a config for **Connection details** (protocol, transport, security, SNI, host, mode, UUID/secret, path, raw URI), copy or QR it, share it where the browser supports sharing, and **Pin to top** — pins are remembered on that device per username.

Each row also has its own copy and QR buttons. A QR that is too long for a code falls back to a "use Copy instead" message.

When the service has OpenVPN, WireGuard, AmneziaWG, L2TP, PPTP, IKEv2, AnyConnect, SSTP, or GRE access, a **VPN Files** card lists those profiles per protocol tab with downloads (`.ovpn`, `.conf`, `.pbk`) and the server/username/password details, with secrets hidden behind **Show**.

## Formats {#formats}

The format button in the Configurations card opens **Subscription format**: ten links, each with copy and QR buttons. They are the subscription URL plus a suffix, so they can also be typed by hand. An eleventh row, **WireGuard** (`/wireguard`), appears only when the account has WireGuard profiles.

{{< panel-shot "subscription-page-formats" "Subscription format modal with ten formats" >}}

| Format | URL suffix | Output |
| --- | --- | --- |
| **Standard (Auto)** | *(none)* | Detected from the client: the first matching [Subscription Rule](../settings/#subscriptions-tab) decides; browsers get this page, unknown clients get V2Ray Base64. |
| **V2Ray (Base64)** | `/v2ray` | Base64 list of share links. |
| **Xray / V2Ray JSON** | `/v2ray-json` | JSON client config built from the V2Ray template (`/json` also works). |
| **Clash** | `/clash` | Clash YAML. Warns **Not compatible with XHTTP configs** when an XHTTP config is present. |
| **Clash Meta (Mihomo)** | `/clash-meta` | Mihomo YAML (`clashmeta`, `mihomo` also work). |
| **Sing-box** | `/sing-box` | sing-box JSON from the sing-box template. Same XHTTP warning as Clash. |
| **Outline** | `/outline` | JSON with `servers`, Shadowsocks links only. |
| **Happ** | `/happ` | JSON from the Happ template. |
| **Incy** | `/incy` | JSON from the Incy template. |
| **RebConnect** | `/rebconnect` | JSON from the RebConnect template. |
| **OpenWrt PassWall** | `/passwall` | Base64 share links for PassWall/PassWall2 routers. |

More suffixes exist for specific clients even though the modal does not list them: `/xray-json`, `/clash-mi`, `/hiddify`, `/karing`, `/v2raytun`, `/throne`, `/shadowrocket`, `/nekobox`, `/openvpn`, `/wireguard`, and `/amneziawg`. An unknown suffix after a key-only link is treated as part of a username/key link, so a typo usually returns 404 rather than a format error.

{{< callout type="info" >}}
Give most users the plain link (Auto) or a one-tap import from [Recommended apps](#recommended-apps). Use a fixed suffix only when a client detects the wrong format, or for routers and tools that need one exact output.
{{< /callout >}}

## Recommended apps

**Recommended apps** suggests clients per platform — **iOS**, **Android**, **Windows**, **macOS**, and **Linux** tabs, opening on the visitor's own platform. Each app card shows whether it is **Recommended**, its download options (store, direct file, architecture variants, and all-versions details where available), and, where the app supports it, **One-tap import**: tapping **Add** opens the app with the subscription already filled in. Apps without an import scheme show **Copy link & paste in app** instead. When configs use XHTTP, apps with limited support carry a **Limited XHTTP support** warning. VPN-category apps (OpenVPN Connect, WireGuard, AmneziaVPN, and similar) are behind a **Show other VPN apps** toggle.

| Platform | Suggested apps |
| --- | --- |
| iOS | Happ, Hiddify, Karing, Streisand, V2Box, Shadowrocket, sing-box |
| Android | Happ, Hiddify, v2rayNG, Karing, FlClash, NekoBox, sing-box |
| Windows | Happ, Hiddify, Karing, FlClash, v2rayN, Clash Verge Rev, Throne, sing-box |
| macOS | Happ, Hiddify, Karing, FlClash, v2rayN, Streisand, V2Box, Clash Verge Rev, ClashX Meta, Throne, sing-box |
| Linux | Happ, Hiddify, Karing, FlClash, v2rayN, Clash Verge Rev, Throne, sing-box |

## Language, theme, and announcements

- **Language**: English, فارسی (Persian), Русский, and 中文. Persian switches the whole page to right-to-left. The choice is remembered on the device; `?lang=fa` (or `en`/`ru`/`zh`) in the link forces it once. With no saved choice the browser language decides.
- **Theme**: **Rebecca** (dark, default), **Light**, **Midnight**, and **AMOLED Dark**, remembered on the device; `?theme=auroralight` (or `rebecca`/`auroradark`/`amoleddark`) forces it once.
- **Announcement banner**: when an announcement is configured, it appears under the top bar and can be dismissed; the dismissal is remembered for that exact text, so a new announcement shows again. The same text is sent to client apps as the `announce` header (see [Announcement](../settings/#announcement)).
- **Offline / error banners**: losing the network shows **You're offline** and the page recovers by itself; a boot failure asks for a refresh instead of leaving a blank page.

## Statuses: expired, limited, disabled, on hold

| Status | Page behavior |
| --- | --- |
| **Active** | Normal page. Low-traffic and expiring-soon banners warn before the limit or expiry is hit, with a **Renew** action to the support URL. |
| **On hold** | Banner says the subscription has not started; the time ring shows **Starts on first connect**. Real configs are listed, and the first connection starts validity. |
| **Expired** / **Limited** / **Disabled** | Status banner explains the state. With [subscription placeholders](../admin/subscription-placeholders/) enabled, the config list contains a single placeholder config named with your message, VPN Files are empty, and every format returns that placeholder instead of real configs. Without placeholders, real configs are still listed and returned, but the account cannot connect. |

## Live refresh and endpoints

The page does not need manual refreshing. While the tab is visible it re-checks account info and usage about every five minutes (and immediately when the tab becomes visible again after that interval), updating rings, status, online count, announcement, and the chart in place. Usage is cached on the device, so a reload shows the last copy instantly, marked as an offline copy until fresh data arrives.

Both endpoints live under the subscription URL itself and need no extra login — the link is the credential:

| Endpoint | Returns |
| --- | --- |
| `GET <subscription-url>/info` | JSON: `user` (username, status, used/lifetime traffic, data limit, reset strategy, expiry, on-hold duration, IP limit, service name, online count, next plans), `announce`, `announce_url`, and VPN profile groups (`openvpn`, `wireguard`, `amneziawg`, `l2tp`, `pptp`, `ikev2`, `anyconnect`, `sstp`, `gre`). |
| `GET <subscription-url>/usage` | JSON: `username`, `start`, `end`, `usages` (daily `{date, used_traffic}`), `hourly_usages` (only when start and end are the same UTC day), and `node_usages` (per-server breakdown). Optional `?start=` / `?end=` (RFC 3339 or `YYYY-MM-DD HH:MM:SS`); defaults to the last 30 days. The page itself asks for the last 90 days. |

The footer **Usage data** link opens the `/usage` JSON directly. Responses are sent with no-store cache headers.

## Without JavaScript

With JavaScript disabled, a plain fallback card shows the profile title, username and status, used traffic against the limit, expiry with remaining days, the subscription link and each config in copyable fields, and the support link. No chart, formats, or apps — but everything needed to connect is there.

## Admin settings that affect the page {#admin-settings-that-affect-the-page}

All of these live in Settings → **Subscriptions** (see [Settings](../settings/#subscriptions-tab)); per-admin overrides apply to that admin's users.

{{< panel-shot "settings-subscriptions" "Subscriptions settings tab" >}}

| Setting | Effect on the page |
| --- | --- |
| **Subscription profile title** | Header name, page title, and `profile-title` header. Empty falls back to the template brand (**Rebecca**). |
| **Support URL** | **Get support** button, footer link, **Renew** action, and `support-url` header. |
| **Announcement** / **Announcement link** | Banner text (max 128 characters, user variables supported) and the `announce` / `announce-url` headers. |
| **Profile update interval** | `profile-update-interval` header telling clients how often to refresh. |
| **Subscription page template** | Replaces this whole page with your own `subscription/index.html`; turn off **Use built-in default** and point at a file in the custom templates directory. |
| **Client templates** (Clash, V2Ray, Happ, Incy, Sing-box, settings) | Shape the JSON/YAML each format suffix returns. |
| **Subscription Rules** | Decide what **Auto** returns per client user agent, including `blocked` (empty response). |
| **Subscription web push alerts** | Adds the **Alerts** opt-in (80%/95% usage, 24h expiry, limited, expired notifications). Off by default. |
| **Subscription URL prefix / ports / aliases / path** | Change the base the page and its `/info`, `/usage`, and format suffixes hang from. |
| **Subscription placeholders** | What expired/limited/disabled users see instead of real configs (see [Subscription placeholders](../admin/subscription-placeholders/)). |
| **Do not update subscription last-used metadata** (Panel tab) | Page and format fetches stop updating last-used metadata. |
