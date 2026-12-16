---
title: "Dialog guide"
weight: 1
description: "Catalog of the panel's main dialogs: what each one is for, its main fields, and where it is documented in full."
---

<span id="dialog-guide"></span>

Most panel work happens in dialogs. This page catalogs the main ones — what opens them, what they control, and the fields that matter — and links to the guide that documents each in full. The user dialog is explained field by field first, because it is the one used every day.

## Create and edit user {#dialog-dialog-basics}

{{< panel-shot "users-create-dialog" "Details and limits {#dialog-dialog-basics}" >}}

The current form has no status field and no inbound or protocol picker; **Service** is required, and the shared connection settings come from the service. Fields may open pre-filled from **Settings → Defaults** (see [Defaults in the FAQ](../faq/#faq-defaults)); anything you type replaces the suggestion.

1. **Username**: the account username; the button next to it generates a random name. With the matching default on, a random name is already filled in when the dialog opens.
2. **Data Limit**: the quota cap, with an **MB**, **GB**, or **TB** unit. Empty or zero means unlimited, if your permissions allow unlimited data.
3. **IP limit**: the maximum number of unique IPs allowed for the user; empty means unlimited.
4. **Speed limit**: the maximum download and upload speed in Mbps; empty means unlimited.
5. **Expiry Date**: when access ends. The **On Hold** toggle sits next to this field; turning it on changes the field to **Expires in (days)**: the validity after the first connection, not a deadline to connect by.
6. **Service**: the user's service, and it is required. A summary of the selected service (such as its host and user counts) appears under the field so you can confirm the choice before saving. If the service is **Broken** (no enabled host), the user will receive no configs until a host is enabled; see the [Status guide](../statuses/#service-broken).

Full walkthrough: [Create user](../../users/create-user/) and [On-hold user](../../users/on-hold/).

### Edit dialog fields {#dialog-dialog-edit}

{{< panel-shot "users-edit-details" "Edit dialog fields {#dialog-dialog-edit}" >}}

1. The edit dialog has three tabs: **Details**, **Usage**, and **Links**. If the user is tied to a service, a service notice appears at the top of the form, and shared settings are changed by updating the service itself.
2. The current **Status** is shown, and the switch next to the username enables or disables the user; there is no status dropdown. See the [Status guide](../statuses/) for what each status means. The **Username** itself can be edited to rename the user: it stays the same account, an old token-style subscription link still resolves to it, and a fresh link shows the new name.
3. **Periodic Usage Reset**: resets usage automatically **Daily**, **Weekly**, **Monthly**, or **Annually**; **No** means no periodic reset.
4. **Custom key**: with the matching permission, you can enter the user's credential key yourself; otherwise it is generated.
5. **Reset Usage** zeroes the usage counters, and **Revoke Subscription** invalidates the old links so a fresh link is issued.

### Auto Renew {#dialog-dialog-auto-renew}

The **Auto Renew** collapsible holds the renewal rule that starts a new period automatically when time or quota runs out:

1. **Data limit (GB)**: the quota of the new period after renewal.
2. **Time limit (days)**: the length of the new period in days.
3. **Reset usage**: when on, usage is zeroed at renewal.
4. **Carry over remaining traffic**: unused traffic from the previous period moves into the new one.
5. The **On hold** button in the renewal rule makes the new period on-hold as well, so its timer starts on the first connection after renewal.

### Other info {#dialog-dialog-other}

The **Other info** collapsible is for management and support and does not affect the user's connection:

1. **Group** and **Tags**: categorize the user for filtering and bulk actions.
2. **Note**: a short note about the plan type, account owner, or support history.
3. **Telegram ID** and **Contact number**: contact details for quick follow-up.

### Links {#dialog-dialog-access}

The **Links** tab shows the subscription link in four forms — **Username + Key**, **Key** (**Recommended**), **Key + Username**, and **Token** — plus the list of individual configs and **Copy all configs**; see [Get a single config](../../users/single-config/).

### Small user dialogs

| Dialog | Opened from | Purpose and main fields |
| --- | --- | --- |
| Quick edit | Clicking the traffic or expiry cell in the users table | Change just the **Data Limit** or just the **Expiry Date** without opening the full edit dialog |
| Add traffic | Row Actions menu | Add a chosen amount of traffic to the user; see [Renew user](../../users/renew-user/) |
| QR code | Row QR icon | Shows the subscription QR code and the link text to copy; see [Get a single config](../../users/single-config/) |
| Advanced / bulk actions | Users page toolbar and selection bar | Bulk create, edit, renew, disable/enable, reset, and delete by filter or selection; see [Bulk actions](../../users/bulk-actions/) |

## Admin dialogs {#admin-dialogs}

| Dialog | Purpose and main fields | Full guide |
| --- | --- | --- |
| Create / edit admin | Username, password, **Role** (standard, reseller, sudo, full access), traffic limit mode and data limit, users limit, expiry, assigned services, group/tags. Opens pre-filled from Settings → Defaults when set. | [Admins](../../admin/admins/), [Admin roles](../../admin/roles/) |
| Permissions | The detailed permission switches for one admin: user capabilities, admin management, section access, self permissions (including MyHosts and placeholders), and sudo access. Changing the role resets the switches to that role's template. | [Admins](../../admin/admins/) |
| API keys | Create, list, and delete an admin's `rk_` API keys, with lifetime. A key acts with that admin's permissions; keys cannot create new keys, and each admin is capped at 20 keys. | [Admins](../../admin/admins/), [My account](../../account/my-account/) |
| Security | Sessions and two-factor authentication for an admin: revoke sessions, reset or require 2FA (needs the matching permission for 2FA-protected admins). | [Admins](../../admin/admins/) |
| Edit limits (per service) | One admin's limits inside one service: traffic mode, data limit, users limit, delete cap, usage coefficient, show-user-traffic. | [Services](../../admin/services/) |

Permission boundaries worth knowing before opening these: nobody can grant the sudo role or sudo-management permission unless they already hold it (or are full access); a sudo admin cannot manage another sudo admin's API keys by default, nor keys of a 2FA-protected admin without the 2FA-management permission; and editing your own account is limited to password, Telegram ID, and the 2FA requirement — role, permissions, and limits are changed by someone else.

## Node dialogs {#node-dialogs}

| Dialog | Purpose and main fields | Full guide |
| --- | --- | --- |
| Add / edit node | Name, note, direction (master-to-node or reverse node-to-master), address, control/API ports, usage coefficient, data limit, forward proxy, geo and Xray config mode. Editing connection fields returns the node to **Connecting**. | [Nodes](../../admin/nodes/) |
| Install bundle | The one-command install for the node, with the direction-specific command and certificate material. Treat its contents as a secret. | [Nodes](../../admin/nodes/) |
| Node service update | Updates the node agent/binary and shows progress and result. | [Nodes](../../admin/nodes/) |
| Reverse listener settings | In Settings → Nodes: the listener reverse nodes connect to, its port and TLS. | [Nodes](../../admin/nodes/), [Settings](../../settings/) |

## Host, inbound, and service dialogs {#host-inbound-service-dialogs}

| Dialog | Purpose and main fields | Full guide |
| --- | --- | --- |
| Add / edit host | **Form** and **JSON** tabs over the same host: remark, inbound, address (with rotation values), port, Routing & TLS (security, SNI, host, path, ALPN, fingerprint), Advanced (FinalMask, encryption, allow insecure, MUX), per-host client settings, tags, disabled switch. New hosts open pre-filled from Settings → Defaults. **Clone** copies everything except the ID and service assignments. | [Hosts](../../admin/hosts/) |
| Create / edit inbound | Protocol, tag, port(s), transport and security settings, targets (master/nodes), plus a JSON tab. Inbound secrets (private keys, passwords, PSKs) are only returned to full-access admins and sudo admins with the Xray permission; other admins see the inbound with those fields removed. | [Inbounds](../../admin/inbounds/) |
| Create / edit service | Name, description, usage coefficient, assigned admins, assigned hosts and their order. Only enabled hosts can be added; disabled hosts already assigned are kept. Opens pre-filled from Settings → Defaults. | [Services](../../admin/services/) |
| View service | Read-only summary of the service's admins (with their limits) and hosts. Non-global admins see only their own row. | [Services](../../admin/services/) |
| Delete service | Choose to move users to another service or delete them with it, and unlink admins when required. | [Services](../../admin/services/) |
| Group create / edit | Group name and membership for users or admins, used for filtering and bulk actions. | [Groups](../../admin/groups/) |

## Xray core dialogs {#xray-dialogs}

These edit the target configuration chosen at the top of Core Settings (default configuration or one node's custom config). Nothing takes effect until the page-level **Save**; adding, editing, or reordering in a dialog only changes the form. Full guide: [Xray core settings](../../admin/xray-core/).

| Dialog | Purpose and main fields |
| --- | --- |
| Routing rule | Outbound/balancer target plus match fields (domains, IPs, ports, protocols, inbound tags, user, network). Rules match in list order, first match wins. A rule with `enabled: false` (set in the JSON tab) is kept in the list but skipped at runtime, and editing it in the form no longer drops that flag. |
| Test routing rule | Runs a real request through a temporary Xray instance on a node; disabled for the default-configuration target. |
| Balancer | Tag, selector outbound prefixes, strategy, fallback. |
| Outbound | Protocol, endpoint and credentials, stream/security settings; managed outbounds (WARP, NordVPN, Mullvad, Tor, Psiphon, Windscribe, reverse) have their own dialogs that also create their routing rule. |
| Outbound subscriptions | Saved subscription URLs that contribute outbounds, with priority order and an Enabled switch. |
| DNS server / presets | DNS servers with domains, expect IPs, skip-fallback, and ready-made preset sets. |
| Fake DNS | The fake-IP pool and size; an invalid pool is rejected instead of saved. |
| Core version / geo update | Choose and install the Xray core version; update geo data files. |

## Other dialogs {#other-dialogs}

| Dialog | Purpose | Full guide |
| --- | --- | --- |
| HAProxy configuration | Shared-port listeners, targets, Xray routes, and websites with TLS modes. | [HAProxy](../../admin/haproxy/) |
| External app files / settings | Browse and edit an external app's files; domain, template, and runtime settings. | [External apps](../../admin/external-apps/) |
| SSL certificate | Obtain (Certbot/ZeroSSL), import manual PEM, serve, renew, or revoke certificates. | [SSL certificates](../../admin/ssl-certificates/) |
| Wallet settings / recharge / history | Pick an admin's deduction mode (no wallet, on creation, on usage), add or deduct balance with a note, and read the ledger. Choosing **No wallet** deletes the wallet account and its balance. | [Wallet](../../admin/wallet/) |
| Send notification | Message selected admins from the notifications inbox. | [Notifications](../../account/notifications/) |
| Confirmation dialogs | Destructive actions (delete user/host/service/node, reset usage, revoke) ask first and name the target. Cancelling changes nothing. | — |

If a dialog or field described here is missing from your panel, it is almost always a permission: section access, sudo permissions, and self-permissions decide which pages and dialogs an admin sees at all. See [Admin roles](../../admin/roles/).
