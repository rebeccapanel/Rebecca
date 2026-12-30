---
title: "Xray core settings"
weight: 10
description: "Complete Xray settings guide: target and saving, Basics, Routing Rules, Outbounds and outbound subscriptions, Reverse proxy, Balancers, DNS, and JSON editing."
adminOnly: true
---

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/xray-settings">Open Core Settings</a><a class="rb-panel-button" href="#" data-panel-route="/xray-logs">Open Xray logs</a></p>

{{< callout type="warning" >}}
An invalid configuration stops the core on every node that uses it. Back up the current configuration before large changes (Advanced tab), change one section at a time, and check node status and logs after saving.
{{< /callout >}}

The **Core Settings** page is where the panel's Xray configuration is edited: routing, outbounds, DNS, and core logging. The page does not show a single configuration; you always edit the configuration of one **Target** — either the default (Master) configuration or one node's custom configuration — and every tab works on that target.

The tabs are:

- **Basics** — server IPs, Freedom and routing domain strategies, stats, and log settings.
- **Routing Rules** — the routing rules.
- **Outbounds** — the outbounds.
- **Reverse proxy** — reverse proxy entries.
- **Balancers** — the balancers.
- **DNS** — DNS servers and FakeDNS.
- **Advanced** — direct JSON editing: the complete template, or only the inbounds, outbounds, or routing rules section.

There is no separate inbounds tab and no log viewer on this page; inbounds are managed on the [Inbounds](../inbounds/) page, and live logs are viewed on the Xray Logs page (log *settings* are on the Basics tab, explained below).

## Header controls

| Control | What it does | Values/default | Use it for |
|---|---|---|---|
| Save | Validates and stores the selected target's configuration in the panel and queues its synchronization to the nodes | Disabled until you change something | Applying any edit made in the tabs |
| Restart Core | Sends the target's currently stored configuration to the node(s) again (re-sync) | — | Making sure the current configuration is applied on the node again, without changing anything |
| Target | Chooses which destination's configuration you are editing | "Default configuration" (Master) or a node's name; Master by default | Editing one node separately, or the shared configuration for all nodes |
| Custom config | Turns the custom configuration on or off for the selected node | Off means the node uses the default configuration | Detaching a node from the shared configuration |

## Target: default configuration vs. a node's custom configuration

Every node is in one of two modes:

- **Default mode:** the node has no configuration of its own and runs exactly the Master configuration. Inheritance is whole-config, not field-by-field; there is no way to override just one section. Every change saved to Master applies to all default-mode nodes.
- **Custom mode:** the node has a complete, independent copy of the configuration. From the moment you enable it, later Master changes no longer reach that node, and that node's changes do not affect Master or other nodes.

Important details of these modes:

- When you turn **Custom config** on for a node, the current Master configuration is copied to that node as the starting point, and you can then edit it separately. Such nodes are marked `(custom)` in the Target list.
- When you turn **Custom config** off, the node's custom configuration is **deleted** and the node returns to the Master configuration. This happens without a confirmation prompt; if you change your mind, the change can be rolled back from Recent Actions.
- If a node is in default mode and you select it as the target, what you see is the Master configuration. If you edit in that state and press **Save**, the node automatically switches to custom mode and the whole edited configuration is stored as that node's custom configuration — Master is left untouched. So to change the shared configuration, make sure the "Default configuration" target is selected.
- Switching the target in the middle of editing does not keep unsaved changes; save first, then switch.
- The Target selector is only shown when at least one node exists.

The only exception to a custom configuration's independence is edits you explicitly send to several destinations: when editing a routing rule, outbound, or balancer, you can select additional targets so the same item is copied to them after saving; the result of that copy (applied/skipped/failed) is reported after the save. Creating and editing inbounds on the [Inbounds](../inbounds/) page likewise applies to the targets you select there.

## Save, apply, and restart

**Save** does three things: it validates the configuration, stores it in the panel, and queues a sync operation that sends the new configuration to the nodes. So you do not need to press "Restart Core" after saving to apply a change; saving itself starts the apply.

The scope of the apply depends on the target:

- **Saving Master:** a sync is queued for all connected nodes. Default-mode nodes receive the new Master configuration; custom nodes are re-synced too, but keep their own custom configuration, so the Master change does not affect them.
- **Saving a node:** only that node is synced.
- **Toggling Custom config:** saved and synced to that node immediately; the Save button is not needed.

The save success message means the configuration is stored in the panel and the sync is queued, not that every node is already running it. Delivery to each node happens separately; if a node is unreachable, the operation stays queued and is retried, and a sync is also queued when a node reconnects. If delivery to a node fails, the error is recorded on that node's status; after an important change, check the nodes' status instead of relying only on the success message.

**Restart Core** sends the target's currently stored configuration to the node(s) again: all connected nodes for Master, or just the one node. Unsaved edits are not included. Use it when you want to make sure a node is running exactly the panel's current configuration, or to retry after a sync error. Its success message likewise means the request was queued.

When building each node's final configuration, the panel also applies more than the stored configuration: database users are injected into the relevant inbounds (next sections), TLS certificate files are inlined into the configuration, and the configuration is adapted to that node's Xray version. What runs on the node can therefore differ in details from the stored JSON.

## Validation and errors

Validation runs on save, on the panel side; if the configuration is rejected, **nothing is stored** and the error text is shown. Checks include:

- The configuration must have at least one inbound and one outbound.
- All inbound and outbound tags must be unique, and an inbound tag cannot contain a comma.
- For each inbound: a valid port (1–65535), a supported network and security, and protocol-specific rules — for example REALITY only for VLESS and Trojan, the VLESS flow only `xtls-rprx-vision` with its own conditions, and a valid method and key for Shadowsocks 2022.
- If a TLS certificate is given as a file path, the file must be readable and non-empty on the panel server.

This validation is structural and does not catch everything; for example a routing rule referencing a non-existent outbound, or a port conflicting with another service on the node, can pass the panel and fail on the node. In that case the save succeeded but that node's sync fails and the error lands on the node's status. To find the cause, check that node's status and logs, fix the configuration, and save again (or press "Restart Core" to re-send the corrected stored configuration).

Before large changes:

- Keep your own copy of the current JSON from the **Advanced** tab's "Complete Template" mode.
- Every save and every Custom mode change is recorded in **Recent Actions** with its before/after state and can be rolled back from there; if the same configuration was changed again afterwards, the rollback may be rejected due to the conflict.
- To test a risky change, try it on one custom node first, then apply it to Master.

## Access

This page is only available to **Full access** admins and **Sudo** admins who have the **Xray** section permission; standard admins and resellers have no access and see a no-permission message if they open it. Note that the full configuration contains inbound private keys (for example the REALITY private key); grant the Xray permission only to people who need that level of access.

## Relationship to inbounds

Inbound definitions are stored inside each target's saved configuration, but their day-to-day management is on the [Inbounds](../inbounds/) page; there you choose which targets (Master and/or custom nodes) a created or edited inbound applies to. On the Core Settings page, inbounds can only be edited directly through the Advanced JSON, which bypasses the Inbounds page's checks (such as port availability within the same configuration), so prefer the Inbounds page for inbounds.

Users (clients) are not stored statically in the configuration. When a node is synced, the panel automatically injects the users whose service includes that inbound tag and whose protocol matches the inbound. So if a user does not work on an inbound, first check that their service includes that inbound and that the inbound exists in that node's effective configuration (Master or custom).

## Internal API inbound and stats

So the panel can manage users on the core and collect statistics, an internal inbound tagged `API_INBOUND` and a matching routing rule are added to the configuration at runtime, and the `api` and `stats` sections and the stats policy options are force-enabled. This inbound listens only on `127.0.0.1` and is not reachable from outside. Do not add it to the configuration manually and do not use the `API_INBOUND` tag for another inbound; if such an inbound exists in the configuration, it is reset to the internal settings at runtime. The outbound stats options can be adjusted on the Basics tab, but user and inbound stats are always kept enabled for the panel to work.

## Log settings

Core log settings are on the **Basics** tab, in the "Log" section: log level, access and error log paths and each one's automatic cleanup interval, mask address, and DNS log. They are part of the target's configuration and are applied to the nodes on save like everything else; leaving a log path empty means no separate file is written for that log. Live log viewing is not on this page; it is on the Xray Logs page.

## Basics tab

{{< panel-shot "xray-basics" "Basics tab" >}}

The **Basics** tab groups general core settings into collapsible sections: **Server IPs**, **General**, **WARP Routing**, **Statistics**, and **Log**. Click a section title to expand it.

### Step by step

1. Select the right target (Master or a node) and expand the section you need.

2. In **General**, set the Freedom strategy, the overall routing strategy, and, if needed, the Lua routing script path.

3. For WARP, first create the WARP outbound with **Create WARP** or **Manage WARP**, then add the domains or services that should go through WARP.

4. In **Statistics**, enable the counters you need, and in **Log** set the log level, file paths, and auto-clear intervals.

5. Click **Save** and check the node log; if the core does not come up, revert the last change.

### Basics fields

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **IPv4** (display, with copy button) | Shows the public IPv4 address of the selected target; for Master it comes from the panel itself, for a node from that node. It is not stored in the configuration. | Read-only; `Loading...` while loading | Quick check of the server's egress address, e.g. for DNS or destination firewall rules. |
| **IPv6** (display, with copy button) | Same as IPv4, for IPv6. | Read-only | Checking whether the node has public IPv6. |
| **Freedom Protocol Strategy** (`outbounds[].settings.domainStrategy` on the first `freedom` outbound) | Controls how the Freedom outbound resolves target domains: `AsIs` passes the domain to the system as-is, `UseIP` resolves both families through Xray's built-in DNS, `UseIPv4`/`UseIPv6` only one family, and `UseIPv6v4`/`UseIPv4v6` prefer one family with the other as fallback. Only the first Freedom outbound is edited; the field is disabled when there is none. | **Default** (removes the key), `AsIs`, `UseIP`, `UseIPv4`, `UseIPv6`, `UseIPv6v4`, `UseIPv4v6`; panel template default: key absent | When targets must resolve through built-in DNS, e.g. IPv4-only, or conversely when resolution should be left to the OS. |
| **Overall Routing Strategy** (`routing.domainStrategy`) | Controls when routing resolves a domain to IPs for `ip` rule matching: `AsIs` never resolves for routing, `IPIfNonMatch` only if no rule matched on the first pass and some rule has an `ip` condition, and `IPOnDemand` when the first rule with an `ip` condition is reached. | `AsIs`, `IPIfNonMatch`, `IPOnDemand`; if the key is absent Xray treats it as `AsIs` | `geoip:` rules never apply to domain traffic without `IPIfNonMatch` or `IPOnDemand`. |
| **Routing script** (`routing.script`) | Path to a Lua script file on the node's filesystem that takes over outbound selection from normal routing. Empty disables it. The file must exist on the node itself; the panel does not upload it. | Text path, placeholder `/path/to/routing.lua`; default empty | Programmable routing; a wrong path or broken script can break core startup or routing. |
| **WARP Routing** domain list (`routing.rules[]` with `outboundTag: "warp"`) | Shows the current WARP rule domains as badges; an **Empty** badge when there is no rule. There is no per-domain remove button in this tab; remove domains by editing the rule in the **Routing Rules** tab or the **Advanced** tab. | Display only in this section | Seeing at a glance what traffic goes through WARP. |
| **Create WARP** / **Manage WARP** | Opens the WARP management dialog (next table). The label depends on whether an outbound tagged `warp` exists. | Button | Creating or editing the Cloudflare WARP WireGuard outbound. |
| WARP service selector (**Select...**) | Adds a preset service to the WARP rule: Apple (`geosite:apple`), Meta, Google, OpenAI, Spotify, Netflix, Reddit, and Speedtest. Added services leave the list. If the `warp` outbound does not exist yet, the rule points at a missing outbound and does nothing until it is created. | Pick from list; default empty | Sending one service's traffic through WARP, e.g. to bypass regional restrictions. |
| WARP custom domain input + **Add** | Adds a custom domain or pattern (such as `domain:example.com` or `geosite:...`) to the same WARP rule; duplicates are rejected with a warning and the button is disabled while the input is empty. | Free text; default empty | A domain that is not in the preset list. |
| **Inbound Upload Statistics** (`policy.system.statsInboundUplink`) | Enables per-inbound sent-byte counters so the panel can read inbound traffic. | Switch on/off; if the key is absent the panel's merge logic treats it as on | Per-inbound traffic reporting. |
| **Inbound Download Statistics** (`policy.system.statsInboundDownlink`) | Enables per-inbound received-byte counters. | Switch; absent key means on in the panel merge logic | Per-inbound traffic reporting. |
| **Outbound Upload Statistics** (`policy.system.statsOutboundUplink`) | Enables per-outbound sent-byte counters; outbound traffic displays rely on them, so turning this off empties those reports. | Switch; absent key means on in the panel merge logic | Seeing each outbound's traffic, e.g. WARP or chained outbounds. |
| **Outbound Download Statistics** (`policy.system.statsOutboundDownlink`) | Enables per-outbound received-byte counters. | Switch; absent key means on in the panel merge logic | Seeing each outbound's traffic. |
| **Log Level** (`log.loglevel`) | Minimum Xray log severity: `none` nothing, `debug` everything, `info`, `warning`, and `error` errors only. `debug` greatly increases log volume and load and is for short troubleshooting. | `none`, `debug`, `info`, `warning`, `error`; panel template default `warning` | Troubleshooting with `info`/`debug`, quiet operation with `warning`. |
| **Access Log** (`log.access`) | Destination of the per-connection access log: **Empty** is Xray's default output, `none` disables the access log, and the file path writes to `/var/lib/rebecca/xray-core/access.log` on the node. Any other custom path is only possible from the Advanced tab, and this selector does not show an existing custom path. | **Empty**, `none`, default path; the panel converts a missing key to an empty string | Analyzing connections and destinations; the access log contains user IPs and destinations and must be kept restricted. |
| Access log auto-clear (`log.accessCleanupInterval`) | Auto-clear interval for the access log file, in seconds. Only these values are accepted; anything else is normalized back to `0` on save. | **No auto clear** (`0`), **Auto clear every 1 hour** (`3600`), **every 3 hours** (`10800`), **every 6 hours** (`21600`), **every 24 hours** (`86400`); default `0` | Preventing node disk fill when file access logging is on. |
| **Error Log** (`log.error`) | Destination of the error and core log: **Empty**, `none`, or the file `/var/lib/rebecca/xray-core/error.log`. | **Empty**, `none`, default path; missing key becomes an empty string | First place to look when the core fails to start or connections error. |
| Error log auto-clear (`log.errorCleanupInterval`) | Same as access log auto-clear, for the error file. | `0`, `3600`, `10800`, `21600`, `86400`; default `0` | Preventing unbounded error log growth, especially at `debug` level. |
| **Mask Address** (`log.maskAddress`) | Masks IP addresses in logs: `quarter`, `half`, or `full`. **Empty** means no masking. | **Empty**, `quarter`, `half`, `full`; default empty | User privacy in logs, at the cost of harder IP-based troubleshooting. |
| **DNS Log** (`log.dnsLog`) | Logs built-in DNS queries. | Switch; default off | Troubleshooting domain resolution and DNS rules; keep off normally for volume and privacy. |

Scope note: every field in this tab except the WARP account and the display IPs is written to the selected target's configuration — Master for all default-mode nodes, or only that node for a custom node.

### Manage WARP dialog

The WARP account is a single panel-wide account (not per node), but the `warp` outbound and its domain rule are stored in the selected target's configuration; with several custom nodes, the outbound must exist in each one's configuration.

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Access token** (display) | Shows the registered WARP device account token in plain text. | Read-only, `-` if absent | Account troubleshooting; this value is a secret and must not be shared. |
| **Device ID** (display) | The device identifier registered with Cloudflare. | Read-only | Identifying the device in the WARP account. |
| **License key** (display) | The account's current WARP+ license, if set. | Read-only | Checking WARP+ is active. |
| **Private Key** (display, account section) | Shows the registered account's WireGuard private key in plain text. | Read-only | Manual configuration transfer; it is a secret. |
| **Registered at** (display) | When the device was registered. | Read-only | Account records. |
| **Updated at** (display) | When the account last changed in the panel. | Read-only | Account records. |
| **Refresh info** | Fetches the remote configuration from Cloudflare and fills the manual form from it. | Button | Building the outbound automatically from the existing account. |
| **Remove account** | Deletes the WARP account from the panel and removes the `warp` outbound and its domain rule from the current configuration. | Button | Full WARP reset. |
| **Create WARP device** | Shown when there is no account; generates a WireGuard key pair and registers a new device with Cloudflare. | Button | Quick start without `warp-cli`. |
| **WARP+/License key** input + **Update license** | Registers a WARP+ license on the account; the button is disabled with empty input and a too-short license is rejected server-side. | Text; default is the account's current license | Upgrading to WARP+. |
| **Remote configuration** and status badge | State of the configuration fetched from Cloudflare: **Active**, **Pending**, or **Empty** when not fetched yet. | Display | Confirming the automatic outbound is ready. |
| **Name**, **Model**, **Status** (**Enabled**/**Disabled**), **ID** | Device details from the remote configuration. | Display, `-` if absent | Identifying the device. |
| **Type**, **Role**, **WARP+ data**, **Quota**, **Usage** | Account type and role and WARP+ volumes from the Cloudflare response. | Display | Checking WARP+ quota. |
| **Apply generated outbound** | Puts the WireGuard outbound built from the remote configuration into the target configuration (the page **Save** is still required). | Button, disabled without a remote configuration | Applying the automatic outbound quickly. |
| **Reset** | Clears the remote configuration display; it does not delete the account or the saved outbound. | Button | Fetching the info again. |
| **Tag** (`outbounds[].tag`, **Manual outbound** section) | Tag of the manual WireGuard outbound. The Basics domain rule only points at the tag `warp`; if you change the tag, a new outbound is added and the rule still points at `warp`. | Text; default `warp`, empty means `warp` | Naming the outbound; keep `warp` for compatibility with the domain rule. |
| **Private Key** (`settings.secretKey`) | WireGuard private key of the manual outbound; required. | Multiline text; default empty | Authenticating to WARP. |
| **Public Key** (`settings.peers[0].publicKey`) | Public key of the WARP peer; required. | Multiline text; default empty | WireGuard tunnel encryption. |
| **Generate Keys** | Creates a fresh WireGuard key pair and replaces both key fields. A fresh key alone does not work without registering a device with Cloudflare. | Button | Creating keys for manual registration. |
| **Endpoint** (`settings.peers[0].endpoint`) | WARP server address and port; required. | Text; default `engage.cloudflareclient.com:2408` | Tunnel connection point; alternate endpoints for restricted networks. |
| **Client IPv4** (`settings.address[]` with `/32` appended) | The device's tunnel IPv4 address without prefix; the panel appends `/32` itself. | Text; default empty | Required for IPv4 traffic through WARP. |
| **Client IPv6** (`settings.address[]` with `/128` appended) | The device's tunnel IPv6 address; the panel appends `/128` itself. | Text; default empty | IPv6 traffic through WARP. |
| **Reserved bytes** (`settings.reserved`) | The three WARP reserved bytes derived from `client_id`, comma-separated. | Comma-separated integers; default empty | Without the correct value the WARP connection may not establish. |
| **Insert random reserved bytes** | Puts three random numbers from 0 to 255 into the Reserved field; it is not a substitute for the real account value. | Button | Testing only; the real value must come from the WARP profile. |
| **MTU** (`settings.mtu`) | WireGuard tunnel MTU. | Number 576 to 1600; default `1420` | Lowering MTU when the path drops large packets. |
| **Notes (optional)** (`notes`) | Free-form note on the outbound; no effect on Xray behavior. | Multiline text; default empty | Internal documentation. |
| **Delete** (only when editing an existing outbound) | Removes the `warp` outbound and its domain rule from the current configuration; the panel WARP account is not deleted. | Button | Removing the outbound without deleting the account. |
| **Cancel** | Closes the dialog without applying the manual form; device registration, license update, and account removal already performed are not rolled back. | Button | Closing the dialog. |
| **Add** / **Save** | Puts the manual outbound into the target configuration; private key, public key, and Endpoint are required. The page-level save is still required. Fixed values written with the outbound: `protocol: "wireguard"`, `settings.domainStrategy: "ForceIP"`, and `settings.noKernelTun: false`. | Button | Applying the manual WARP configuration. |

## Routing Rules

{{< panel-shot "xray-routing" "Routing Rules tab" >}}

Routing rules decide which outbound or balancer each incoming connection leaves through. On the Core Settings page, the Routing Rules tab lists the rules and the Balancers tab holds the balancers. The Target selector at the top chooses which config you are editing: Default configuration (master) or one node's config. Nothing takes effect until you press Save; adding, editing, deleting, and reordering rules only changes the page form.

### How rules match

- Rules are checked **in list order** and the **first matching rule wins**; the rest are not evaluated. The number on each row (`#1`, `#2`, …) is that real order.
- Within one rule, every filled field must hold at the same time (AND); within a multi-value field, any one value matching is enough (OR). For example, Domains: `domain:a.com, domain:b.com` plus Ports: `443` means (a.com or b.com) and port 443.
- An empty field means "any value". A rule with every field empty matches all connections, and if it sits at the top it makes every later rule dead.
- If no rule matches, Xray uses the **default outbound**, which is the **first outbound in the Outbounds list**. Outbound order therefore matters too: the outbound you want as the default destination must be first (usually a direct/freedom outbound). Use the row actions on the Outbounds tab to reorder outbounds.
- One internal rule is always injected at the front of the runtime config, sending the internal `API_INBOUND` inbound to the `API` outbound. It is not shown in the panel, cannot be removed, and does not affect user traffic.
- The seeded default config contains one ready-made rule: `ip: geoip:private` → the `BLOCK` (blackhole) outbound, so private/local destinations are blocked, with `DIRECT` (freedom, first in the list and therefore the default) and `BLOCK` defined. If you delete that rule, users can connect to private addresses on the server's network.

### Overall routing strategy

These two settings live on the Basics tab, in the General section, not on the rules tab:

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Overall Routing Strategy (`routing.domainStrategy`) | When the destination is a domain, what Xray does to match IP-based rules | `AsIs` / `IPIfNonMatch` / `IPOnDemand` | Decides whether IP rules apply to domain traffic |
| Routing script (`routing.script`) | Path to a Lua script on the server/node that takes over outbound selection; empty disables it | File path, e.g. `/path/to/routing.lua`; empty by default | Advanced programmable routing; the file must exist on the node itself |

The three `domainStrategy` values:

- **`AsIs`** — the domain is matched against domain rules as-is, and no extra resolution is done for IP rules. Fastest, but a rule like `geoip:private` or `geoip:ir` does not apply to a connection whose destination is a domain (only when the client connects by IP directly).
- **`IPIfNonMatch`** — rules are first checked against the domain; if nothing matches, the domain is resolved and the rules are checked once more against the resulting IP. A good balance of speed and IP-rule coverage; pick this for most setups (for example sending domestic destinations direct via `geoip:`).
- **`IPOnDemand`** — whenever a rule needs an IP, the domain is resolved on the spot, even if domain rules also exist. The most complete coverage, at the cost of extra resolution delay and DNS load.

Note: this is different from Freedom Protocol Strategy in the same section; that one controls how the freedom outbound itself resolves, this one controls the routing engine.

### Fields of a rule

Add Rule, or Edit on a row, opens the rule dialog. It has three tabs: Form, JSON (edit this rule's JSON directly), and Target (propagate this same change to other nodes' configs on Save). The form fields:

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Rule Type (`type`) | Kind of rule | `field` (default) / `chained` | Keep `field` for all normal rules; `chained` depends on the core version and is not needed in ordinary configs |
| Domain Matcher (`domainMatcher`) | Domain-matching algorithm for this rule | Default (empty) / `hybrid` / `linear` | Normally leave on Default; `linear` for very specific lists, `hybrid` the faster combined mode |
| Inbound Tags (`inboundTag`) | Only connections that arrived on these inbounds | Multi-select from this config's inbound tags; empty = all inbounds | A different exit per inbound/protocol |
| Outbound Tag (`outboundTag`) | The rule's destination: one specific outbound | One tag from the config's outbounds (including subscription outbounds); None = empty | A fixed path for matched traffic |
| Balancer (`balancerTag`) | The rule's destination: a balancer that picks among several outbounds | One tag from the defined balancers; None = empty | Load balancing/failover; mutually exclusive with Outbound Tag — choosing one clears the other |
| Network (`network`) | Connection network type | `tcp` and/or `udp`; neither = both | Separating UDP (DNS, games) from TCP |
| Protocols (`protocol`) | Protocol detected from the connection content (sniffing) | `http` / `tls` / `bittorrent` / `quic`; none = all | For example blocking BitTorrent; depends on inbound sniffing (below) |
| Source (`source`) | Source IP of the connection (the user's address) | IP, CIDR, or `geoip:`/`ext:`, comma-separated; empty = all | Restrictions based on the user's IP |
| Source Ports (`sourcePort`) | Port on the user's side | Port or range, e.g. `80, 443, 1000-2000`; empty = all | Limited use; the source port is usually random |
| Node OS (Xray 26.9.8+) (`localOS`) | Operating system of the node the rule runs on | e.g. `linux, windows, darwin` (lowercased); empty = all | One shared config for different nodes; on a core older than 26.9.8 the whole rule is skipped on that node with a warning |
| IP Addresses (`ip`) | Destination IP | IP/CIDR or `geoip:`/`!geoip:`/`ext:`; empty = all | Geographic or private destinations; for domain traffic it depends on `domainStrategy` |
| Domains (`domain`) | Destination domain | Prefixes in the next table; empty = all | The most common field: a specific service or site via a specific exit |
| Users (`user`) | Xray user email/identity the connection belongs to | e.g. `email@example.com, user-tag`; empty = all users | A dedicated exit for a specific user or group |
| Local IP (`localIP`) | Local address the connection was received on | IP/CIDR or `geoip:`/`ext:`; empty = all | Multi-address servers: different paths per server ingress IP |
| Local port (`localPort`) | Local port the connection was received on | Port or range; empty = all | As above, per server port |
| Ports (`port`) | Destination port | Port or range, e.g. `80, 443, 1000-2000`; empty = all | For example only 443 via one path, or blocking SMTP port 25 |
| Process (`process`) | Process that created the connection (on the node itself) | Name or path, e.g. `curl, /usr/bin/curl`, or `self/` and `xray/`; empty = all | Preventing routing loops for Xray's own traffic with `self/` |
| VLESS route (`vlessRoute`) | VLESS route values | e.g. `53,443,1000-2000`; empty = no condition | Special VLESS scenarios; leave empty in normal configs |
| Rule tag (`ruleTag`) | Name/label of this rule | Free text; empty = unlabeled | Identifying the rule in logs/webhooks; no effect on matching |
| Webhook — URL (`webhook.url`) | Notified when the rule matches | URL such as `https://example.com/hook`, or a Unix socket path such as `/var/run/hook.sock`; empty = webhook off | External monitoring/automation |
| Webhook — Deduplication (seconds) (`webhook.deduplication`) | Minimum gap between repeated notifications | Seconds; empty = no deduplication | Preventing a flood of webhook requests |
| Webhook — Add header (`webhook.headers`) | Extra headers on the webhook request (key/value) | Multiple key/value pairs | For example an auth header for the webhook receiver |
| Attributes (`attrs`) | Attributes extracted from the connection (such as HTTP headers under sniffing) must equal these key/values | Multiple key/value pairs; empty = no condition | Fine-grained matching on HTTP request content |

Form notes:

- Multi-values are separated by commas or spaces ("Comma-separated items").
- If neither Outbound Tag nor Balancer is chosen, the rule has no destination and effectively does nothing; the panel does not block saving it, so always pick one.
- Next to Outbound Tag there is a Test button that tests that outbound on the selected node (disabled on the master target).
- The JSON tab shows the same rule as JSON; invalid JSON cannot be saved. Note: saving from the form keeps only the known fields above; an unknown key you put in the JSON by hand is dropped by the next form edit.
- System VPN inbounds (OpenVPN/WireGuard/L2TP/PPTP/IKEv2/AnyConnect) appear in the Inbound Tags list only when their tproxy is enabled.

#### Protocols and Domains depend on sniffing

Detecting `http`/`tls`/`quic` and extracting the domain from inside a connection is the inbound's sniffing job. In the inbound form, sniffing is enabled by default for supported protocols and detects the `http` and `tls` destinations (`quic` and `fakedns` can be added). If an inbound's sniffing is off, or that protocol is not in its list, rules based on Protocols and on the extracted domain do not match that inbound's traffic; only the domain the client itself sent as the destination counts. `bittorrent` likewise is only detected when sniffing can see it.

### Domain and IP syntax

The Domains, IP Addresses, Source, and Local IP fields offer a ready-made suggestion list; picking a prefix such as `geosite:` types it into the box for you to complete, and custom values can always be typed.

| Prefix | Meaning | Example |
|---|---|---|
| `domain:` | The domain and all its subdomains | `domain:example.com` |
| `full:` | Exactly this domain, no subdomains | `full:www.example.com` |
| `keyword:` | Any domain containing this text | `keyword:ads` |
| `regexp:` | Regular expression over the domain | `regexp:^.*\.example\.com$` |
| `geosite:` | Predefined domain list from the geosite file on the node | `geosite:category-ads` |
| `ext:` | Load from an external file on the node, as `ext:file:tag` | `ext:custom.dat:mylist` |
| (no prefix, in Domains) | Behaves like `keyword:`; use an explicit prefix for precision | `example.com` |
| `geoip:` | Predefined IP list from the geoip file on the node | `geoip:private` |
| `!geoip:` | Everything outside that list | `!geoip:cn` |
| CIDR / plain IP | A range or a specific address (IPv4 and IPv6) | `8.8.8.8`, `10.0.0.0/8`, `0.0.0.0/0` (all IPv4), `::/0` (all IPv6) |

The panel's ready-made `geosite:` suggestions: `category-ads` (common advertising domains), `category-ads-all` (advertising domains and their trackers), `category-ai-!cn`, `category-ai-cn`, `cn`, `apple`, `google`, `google@cn`, `microsoft`, `facebook`, `twitter`, `telegram`, `geolocation-cn`, `geolocation-!cn`, `tld-cn`, `tld-!cn`. For `geoip:`: `cn` and `private` (private and loopback addresses), plus both negated with `!geoip:`. These are only suggestions; any category present in your node's geo files (for example `geoip:ir`, if it exists in the geoip file) can be typed, and a category missing from the file makes the core error at runtime. `ext:` files must also exist on the node itself at the path the core expects; the panel does not upload them.

### VLESS route IDs

For a VLESS inbound tagged `entry`, place these rules before any general rule that would already match. Replace both destination tags with existing outbounds. A rule can use `balancerTag` instead of `outboundTag`.

```json
[
  {"inboundTag":["entry"],"vlessRoute":"1","outboundTag":"de-out"},
  {"inboundTag":["entry"],"vlessRoute":"14","outboundTag":"fi-out"}
]
```

Select 1 and 14 on the host. Xray reads the third UUID group in hexadecimal, so decimal 14 becomes `000e`. Users can change these bytes. Do not rely on route IDs for access control. Existing UUIDs also have a third group, so global or broad rules may catch older links.

Before saving, the dashboard warns about affected hosts. Removing a rule keeps their IDs and links. Traffic may use another rule or the default exit. Review the order and additional conditions on each target. See [Xray routing](https://github.com/XTLS/Xray-docs-next/blob/main/docs/en/config/routing.md#ruleobject).

### Managing rules

| Task | How |
|---|---|
| Add | Add Rule above the list; the new rule is appended to the **end** of the list, so move it if it must be checked earlier |
| Edit | Edit action on the row; the same dialog opens with current values |
| Delete | Delete action on the row; removed without extra confirmation, and not applied on the server until Save |
| Reorder | Move to top, Up, and Down actions on each row; disabled while searching so the real order is not lost |
| Duplicate | No direct button; build a similar rule with Add Rule, or copy rule JSON from the Advanced tab |
| Enable/disable | No direct switch; to turn a rule off temporarily, delete it (or keep it in the Advanced JSON and restore it later) |
| Search and display sorting | The Search box and sort menu only change how the list is displayed, never the real rule order; each row's `#` number is the real order |
| Bulk JSON editing | Advanced tab → Routing Rules mode: "Edit only the routing.rules array." |
| Propagate to nodes | The Target tab in the rule dialog: configs this same change should also be applied to on Save |

List columns: the rule (number and destination), Source (source and source port), Network (network, protocols, and attributes), Destination (IPs, domains, and ports), Inbound (inbound tags and users), and Outbound. Some fields (Local IP, Process, Webhook, …) are not shown in the list and are only visible inside the edit dialog. With no rules, "No routing rules defined yet." is shown and all traffic uses the default outbound.

### Test routing rule

The Test action on each rule row opens the Test routing rule dialog: "Runs a real request through a temporary Xray instance on {{target}}." The test runs on a **node**, not on master; if the target is Default configuration you see "Change the target to a node before testing this route." and the test button is disabled. The page's current config — including unsaved changes — is sent for the test, so you can see the result before saving.

| Field (label) | What it does | Values/default | Use |
|---|---|---|---|
| Test URL | Destination of the real request; "The URL determines the destination, port, and detected HTTP or TLS protocol." | Only `http://` or `https://`; default port 80/443 and protocol `http`/`tls` from the scheme | Prefilled from the rule itself: the first prefix-less domain as `https://domain/`, otherwise the first IP as `http://IP/`, otherwise `https://www.google.com/generate_204` |
| Inbound tag | "Use the inbound tag this rule should match." | Prefilled with the rule's first inbound tag, otherwise `route-test` | Simulating the connection arriving on that inbound |

The result: "Request completed through Xray" or an error message, plus delay (ms), HTTP status code, the outbound tag actually used, group tags (for a balancer), and each outbound's traffic volume during the test. Limits: the test is always TCP and does not simulate a user, a source IP, or other protocols (udp/bittorrent/quic), so a rule that only matches under those conditions will not show up in the test. The whole test times out at about 35 seconds, and the node must run a version that supports practical route tests.

### Common recipes

In all examples the outbounds are assumed to exist already and the rules are placed in the order written; more specific rules always go above more general ones.

**Block ads and private destinations** — two rules pointing at a blackhole outbound (such as `BLOCK`):

1. Domains: `geosite:category-ads-all` → `BLOCK`
2. IP Addresses: `geoip:private` → `BLOCK` (this rule is in the default config; for it to affect domain traffic, set Overall Routing Strategy to `IPIfNonMatch`)

**Send domestic destinations direct** — domestic traffic leaves from the server itself and the rest uses the main exit (first in the Outbounds list, or set by a final rule):

1. IP Addresses: `geoip:ir` (if present in the node's geoip file) → `DIRECT`, with `domainStrategy` on `IPIfNonMatch`
2. Domains: `domain:example.ir` and your other domestic domains → `DIRECT`

**A different exit per inbound** — for example the second inbound leaves via another country:

1. Inbound Tags: the second inbound's tag → the second country's outbound (no other condition; this rule must sit above general rules or a general rule matches first)

**A dedicated exit for one user**:

1. Users: the user's email → their dedicated outbound

**Block BitTorrent and sensitive ports**:

1. Protocols: `bittorrent` → `BLOCK` (depends on inbound sniffing)
2. Ports: `25` → `BLOCK` (prevents SMTP spam sending)

**Split by service** — for example AI services via one exit and everything else via the default:

1. Domains: `geosite:category-ai-!cn`, or `geosite:openai` (if present in the geosite file) → the chosen outbound

## Outbounds

{{< panel-shot "xray-outbounds" "Outbounds tab" >}}

An **outbound** is the path traffic takes out of Xray: directly from the node itself, through another proxy or server, through a WireGuard tunnel, or nowhere (Blackhole). Creating an outbound moves no traffic by itself; a routing rule or a balancer must reference its **tag**, otherwise only the first outbound in the list is used by default for traffic no rule matches. Inbounds receive traffic ([Inbounds](../inbounds/)) and hosts are their client-facing shape ([Hosts](../hosts/)); outbounds are the other end of the connection.

{{< callout type="warning" >}}
Most changes on this tab stay in the page form until you press **Save** at the top of the page. Closing the add/edit dialog, or building an outbound with the one-click tools (WARP, NordVPN, Mullvad, and the rest), applies nothing to a node by itself. The exception is Tor, Windscribe, and Psiphon, which start their local service on the node immediately — but their outbounds still need the page **Save**.
{{< /callout >}}

### Before you start: target and saving

- The **Core Settings** page requires the **Xray** section permission; without it you see "You do not have permission to manage Xray settings." Outbounds live on the **Outbounds** tab (page hash: `#outbounds`).
- The **Target** selector chooses whose configuration you edit: **Default configuration** is the shared template for all default nodes; each node is listed separately as `name - address` and carries a `(custom)` marker when it has its own configuration. For a node, the **Custom config** switch toggles between inheriting the template (default) and a node-specific configuration (custom).
- Changing the target loads that target's configuration. Save unsaved edits on the previous target with **Save** first.
- **Save** stores the selected target's configuration; **Restart Core** runs it on the node. Check the logs after saving and restarting.
- Tests run only on a specific node, never on the default template; set the target to a node before testing.

### Step 1: The outbound list

The toolbar above the tab shows:

- The total outbound count, **Listed** (rows in the main table after searching; managed Tor/Windscribe/Psiphon outbounds are not counted here), and **Selected** (checked rows in the main table).
- **Search**: searches the outbound's whole JSON, not just tag and address, so a fragment of a key or setting can match a row. **Aa** makes matching case-sensitive and **ab** makes it whole-word.
- A sort menu by column, ascending or descending. Sorting and searching only change the view, but row moves (up/down) are disabled while either is active.
- The test-type selector — **Latency** (default), **TCP**, or **ICMP** — and **Test all**.
- **Outbound subscriptions** opens the outbound subscriptions dialog (step 6).
- **Reset all** zeroes traffic for every outbound on every target (step 3).
- The **More** menu holds the one-click tools: **Create WARP / Manage WARP**, **NordVPN**, **Mullvad**, **Tor**, **Windscribe**, and **Psiphon** (step 7).
- The refresh button reloads outbound traffic and can auto-refresh on an interval; auto-refresh runs only while the Outbounds tab is open and refreshes traffic only, not the configuration.
- **Add Outbound** opens the manual creation dialog (step 4).

The main table has **Tag**, **Address**, **Inbounds - Traffic** (despite the name, this is the outbound's own traffic), **Latency**, and a test column. The tag cell shows the tag and a protocol badge, plus network and TLS/Reality badges for VMess/VLESS/Trojan/Shadowsocks. Addresses are copyable; outbounds with no extractable address (Freedom, Blackhole, Hysteria) show a dash. An empty list shows "No outbound found".

When managed outbounds exist, a second table titled **Managed outbounds** appears below the main one: the Tor, Windscribe, or Psiphon outbounds on this target, with the same columns but no checkboxes or bulk actions, and an extra **Check service health** button. Managed detection uses the outbound's internal metadata; an ordinary outbound whose tag ends in `-tor` or `-psiphon-de` and the like can also land in this table by mistake, so do not use such tags for manual outbounds.

Subscription outbounds are not on this tab; they appear on the Routing tab under **Subscription outbounds** (step 6).

#### Bulk selection and the row menu

Checking rows in the main table opens the bulk bar:

- **Reset target**: despite sitting in the selection bar, this zeroes traffic for **all** outbounds on the selected target, not just the checked rows. To reset only a few, use **Reset traffic** in each row's menu.
- **Delete**: deletes the selected rows. If an outbound is used by a routing rule or a balancer selector, it first asks "This outbound is used by N routing rule(s) or balancer(s). Delete it anyway?". That count only sees those two places; other references (balancer fallback, `dialerProxy` chains, reverse proxy, the WARP domain rule) are not counted and are not fixed up after deletion. Deletion is local until the page **Save**.

Each row's action menu:

| Action | What it does |
| --- | --- |
| **Edit** | Opens the manual edit dialog (step 4). |
| **Edit Mullvad** | Only for a WireGuard outbound recognized as Mullvad; opens the Mullvad dialog on that outbound. |
| **Move to top** | Makes the outbound first, i.e. the default for traffic no rule matches. |
| **Move up / Move down** | Changes the real order of the configuration array. Disabled on the first/last row and while searching or sorting. |
| **Reset traffic** | Zeroes this outbound's counters on the selected target. |
| **Delete** | As bulk delete, with the same reference warning. |

List order matters: the first effective outbound is the default for traffic no rule or balancer claims. Managed outbounds sit in their own table but keep their real place in the same array; moving them changes the overall order even though their table shows only a subset.

Renaming (changing the tag) in the manual or Mullvad edit updates routing-rule references (`outboundTag`) and balancer selectors; fix other references (fallback, `dialerProxy`, reverse, WARP) by hand.

### Step 2: Testing outbounds

A test runs on the selected node with the outbound's current, unsaved JSON; the rest of the list is sent along so `dialerProxy` chains work. The buttons are disabled on the default template. Blackhole outbounds and outbounds tagged `blocked` cannot be tested.

| Test type | What it proves | Limits |
| --- | --- | --- |
| **Latency** | A real request from inside the outbound on the node to `https://www.google.com/generate_204`; shows delay in milliseconds and the HTTP status. The test URL cannot be changed in the UI. | 30-second timeout per test. For WireGuard it silently becomes ICMP, so a second WireGuard session cannot disturb the running tunnel; a WireGuard result therefore only proves the endpoint answers, not that the tunnel is healthy. |
| **TCP** | Only that a TCP connection to the outbound's address and port opens; it does not prove proxy authentication. | Needs an extractable address; Freedom, Blackhole, and Hysteria (despite having an address in its settings) have none and cannot be tested this way. WireGuard uses its peer endpoint. |
| **ICMP** | Pings the endpoint host. | Same address limit as TCP. |

- The bolt button on each row tests that row with the selected type. The result lands in the **Latency** column: a green delay badge or a red failure badge; hovering shows the output/error and address. Changing the outbound configuration clears previous results.
- **Test all** tests the main table, managed, and subscription outbounds; Blackhole/`blocked` are skipped, as are address-less outbounds in TCP/ICMP mode. If nothing is testable it warns. One request accepts at most 50 outbounds and the UI does not split it, so with more than 50 testable outbounds **Test all** fails and you must test row by row. Tests run two at a time.
- **Check service health** exists only on managed Tor/Windscribe/Psiphon rows and is always a real latency test through the local proxy, independent of the selected test type. WARP, NordVPN, and Mullvad do not have this button and are checked with the ordinary test.

### Step 3: Traffic and resets

The traffic column shows each outbound's upload (↑) and download (↓), formatted from B to PB. On the default template, traffic for the same outbound identity is summed across all targets; on a node, only that node's traffic shows. Subscription outbounds show their own traffic in the subscription table on the Routing tab.

Resetting only zeroes counters; it does not restart the core and does not affect user traffic quotas. There are three scopes, and all three ask for confirmation:

| Action | Scope |
| --- | --- |
| **Reset traffic** in the row menu | That outbound on the selected target. |
| **Reset target** in the bulk bar | All outbounds on the selected target, regardless of the checked rows. |
| **Reset all** in the toolbar | All outbounds on all targets. |

### Step 4: Adding and editing manually

**Add Outbound** and **Edit** open a dialog with three tabs: **Form**, **JSON**, and **Target**. The dialog's **Add** or **Save** button only returns the form to the page list; the final save is the page **Save**.

#### Basic settings

| Field (key) | What it does | Values / default | Use |
| --- | --- | --- | --- |
| **Tag** (`tag`) | The unique name rules and balancers reference. | Required; must not duplicate a tag in the list or from subscriptions (its own tag is allowed while editing). | `direct`, `blocked`, `de-exit` |
| **Protocol** (`protocol`) | The outbound type; decides the rest of the form. | `vless` (default), `vmess`, `trojan`, `shadowsocks`, `hysteria`, `socks`, `http`, `freedom`, `blackhole`, `dns`, `wireguard` | Match the destination server |
| **Send through** (`sendThrough`) | Source IP for the outbound connection on the node. | Optional; example `0.0.0.0`; no visible validation. | A multi-IP node that must exit from a specific IP |

#### Endpoint and credentials per protocol

VLESS, VMess, Trojan, Shadowsocks, Hysteria, SOCKS, and HTTP have an **Endpoint** section: **Address** (`address`, required) and **Port** (`port`, required, 1–65535, default 443).

| Protocol | Field (key) | What it does | Values / default |
| --- | --- | --- | --- |
| VLESS | **ID** (`id`) | The user UUID on the destination server. | Required |
| VLESS | **Encryption** (`encryption`) | VLESS encryption. | Free text, default `none` |
| VLESS | **Flow** (`flow`) | Shown only with TCP plus TLS/Reality security. | Free text; example `xtls-rprx-vision` |
| VMess | **ID** (`id`) | The user UUID. | Required |
| VMess | **User security** (`security`) | The VMess user cipher. | Free text, default `auto`; known values: `aes-128-gcm`, `chacha20-poly1305`, `none`, `zero` |
| Trojan | **Password** (`password`) | The Trojan server password. | Required |
| Shadowsocks | **Password** (`password`) | The server password. | Required |
| Shadowsocks | **Method** (`method`) | The cipher. | Default `aes-128-gcm`; options: `aes-256-gcm`, `chacha20-poly1305`, `chacha20-ietf-poly1305`, `xchacha20-poly1305`, `xchacha20-ietf-poly1305`, `2022-blake3-aes-128-gcm`, `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305` |
| Shadowsocks | **Enable IV Check** (`ivCheck`) | Rejects repeated IVs. | Switch, default off |
| Hysteria | **Hysteria Auth** (`auth`) | The Hysteria auth string. | Optional |
| Hysteria | **Version** (`version`) | Hysteria version. | 1 or 2, default 2 |
| Hysteria | **UDP idle timeout** (`udpIdleTimeout`) | Idle seconds before a UDP session closes. | 2–600, default 60 |
| SOCKS / HTTP | **Username** (`user`) and **Password** (`pass`) | Destination proxy authentication. | Both optional; both empty means no authentication |
| Freedom | **Strategy** (`domainStrategy`) | How domains resolve on direct exit. | Free text, empty omits it; example `UseIP`; known values: `AsIs`, `UseIPv4`, `UseIPv6`, `UseIPv6v4`, `UseIPv4v6`, `ForceIP`, `ForceIPv4`, `ForceIPv6`, `ForceIPv4v6`, `ForceIPv6v4` |
| Blackhole | **Response** (`response.type`) | What happens to blocked traffic. | Free text; example `none`; the value `custom` reveals **Custom response data (Base64, Xray 26.9.8+)**, which must be valid Base64. |
| DNS | **Network** (`network`) | DNS query transport. | `udp` (default) or `tcp` |
| DNS | **Address** (`address`) and **Port** (`port`) | The destination DNS server. | Address required (example `8.8.8.8`); port default 53 |
| WireGuard | The **Wireguard** section | Separate table below. | — |

Freedom exits directly from the node and Blackhole drops traffic; neither has an address, transport, or security. DNS forwards queries to a specific DNS server. SOCKS and HTTP are plain proxies with no transport/security section.

#### Manual WireGuard

| Field (key) | What it does | Values / default | Use |
| --- | --- | --- | --- |
| **Secret key** (`secretKey`) | This side's private key. | Not required by the form, but the tunnel cannot work without it. | From the service's exported config |
| **Address** (`address`) | In-tunnel addresses, comma-separated. | Example `10.0.0.1/32` | The address assigned to this device |
| **MTU** (`mtu`) | Tunnel packet size limit. | Default 1420 | Lower it on problem paths |
| **Workers** (`workers`) | Encryption worker count. | Default 2 | Performance tuning |
| **Domain Strategy** (`domainStrategy`) | Endpoint and destination resolution. | Empty, `ForceIP`, `ForceIPv4`, `ForceIPv4v6`, `ForceIPv6`, `ForceIPv6v4` | Domain endpoints |
| **Remote DNS (Xray 26.9.8+)** (`remoteDNS`) | In-tunnel DNS, comma-separated. | Example `1.1.1.1,8.8.8.8` | Resolve names inside the tunnel |
| **Reserved** (`reserved`) | Reserved bytes, comma-separated; non-numeric entries are dropped. | Example `1,2,3` | WARP |
| **No Kernel Tun** (`noKernelTun`) | Runs WireGuard in Xray user space instead of a kernel TUN. | Switch, default off | Turn on where the node has no TUN access |
| **Peers** (`peers`) | Repeatable peer list; add button, and a peer can be removed only when more than one exists. | At least one peer | Usually one server |
| **Public key** (`peers[].publicKey`) | The server's public key. | — | From the service config |
| **Allowed IPs** (`peers[].allowedIPs`) | Routes into the tunnel, comma-separated. | Default `0.0.0.0/0,::/0` | All traffic, or one subnet |
| **Endpoint** (`peers[].endpoint`) | Server address and port. | Example `example.com:51820` | The UDP tunnel destination |
| **Keep alive** (`peers[].keepAlive`) | Keepalive interval in seconds. | Default 0 (omitted) | Behind NAT |
| **Preshared key** (`peers[].preSharedKey`) | Extra shared key. | Optional | When the service issued one |

#### Transport

The **Transport** section exists only for VMess, VLESS, Trojan, Shadowsocks, and Hysteria. **Network** (`network`) is `tcp`, `kcp`, `ws`, `grpc`, `httpupgrade`, or `xhttp` for the first four; Hysteria has a fixed `hysteria` network and forced TLS security.

| Network | Field (key) | Values / default |
| --- | --- | --- |
| TCP | **Header** (`header.type`) | `none` (default) or `http` |
| TCP + http | **Host** and **Path** | Comma-separated; an empty Path becomes `/` |
| KCP | **mKCP header** (`header.type`) | `none`, `srtp`, `utp`, `wechat-video`, `dtls`, `wireguard`, `dns` |
| KCP | **Seed** (`seed`) | Optional. The other KCP parameters are not in the form and are rewritten with fixed defaults (mtu 1350 and the like) on save. |
| WS | **Host** and **Path** | Optional |
| gRPC | **Service name** (`serviceName`), **Authority** (`authority`), **MultiMode** (`multiMode`) | MultiMode is a switch |
| HTTPUpgrade | **Host** and **Path** | Path default `/` |
| XHTTP | **Mode** (`mode`) | Empty, `auto`, `packet-up`, `stream-up`, `stream-one` |
| XHTTP | **Host** and **Path** | Path default `/` |
| XHTTP | **No gRPC Header** (`noGRPCHeader`) | Only in `stream-up` and `stream-one` |
| XHTTP | **Min Upload Interval (Ms)** (`scMinPostsIntervalMs`) | Only in `packet-up`; default `30` |
| XHTTP | **Max Concurrency** (`xmux.maxConcurrency`) | Default `16-32` |
| XHTTP | **Max Connections** (`xmux.maxConnections`) | Default 0 |
| XHTTP | **Max Reuse Times** (`xmux.cMaxReuseTimes`) | Default 0 |
| XHTTP | **Max Request Times** (`xmux.hMaxRequestTimes`) | Default `600-900` |
| XHTTP | **Max Reusable Secs** (`xmux.hMaxReusableSecs`) | Default `1800-3000` |
| XHTTP | **Keep Alive Period** (`xmux.hKeepAlivePeriod`) | Default 0 |

#### Security: TLS and Reality

The **User security** section sets stream security with **None**, **TLS**, and **Reality** options; an option impossible for the current protocol/network is disabled:

- TLS: VMess/VLESS/Trojan/Shadowsocks on tcp, ws, grpc, httpupgrade, and xhttp; not on KCP. Hysteria is always TLS.
- Reality: only VLESS and Trojan, on tcp, grpc, and xhttp.
- Switching security clears the previous security's fields. Empty fields are omitted from the JSON.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **SNI** (`serverName`) | TLS/Reality server name. | Example `example.com` |
| **uTLS** (`fingerprint`) | TLS client fingerprint. | Empty, `chrome`, `firefox`, `safari`, `ios`, `android`, `edge`, `360`, `qq`, `random`, `randomized`, `randomizednoalpn`, `unsafe` |
| **ALPN** (`alpn`), TLS only | Comma-separated ALPN protocols. | Example `h3,h2,http/1.1` |
| **ECH Config List** (`echConfigList`), TLS only | ECH configuration. | Optional |
| **Certificate SHA-256 pin** (`pinnedPeerCertSha256`), TLS only | Pins the server certificate fingerprint. | Optional |
| **Verify certificate name** (`verifyPeerCertByName`), TLS only | Expected certificate name. | Example `example.com` |
| **Public key** (`publicKey`), Reality only | The server's Reality public key. | From the server config; not required by the form, but the connection cannot work without it |
| **Short ID** (`shortId`), Reality only | The server's short ID. | From the server config |
| **SpiderX** (`spiderX`), Reality only | SpiderX path. | Optional |
| **mldsa65 Verify** (`mldsa65Verify`), Reality only | Post-quantum verify key. | Optional |

There is no allowInsecure field in the form; for a server with an invalid certificate use a pin or a verify name instead of disabling verification.

#### Mux

The Mux section exists for VMess, VLESS, Trojan, Shadowsocks, HTTP, and SOCKS; a non-empty VLESS Flow or the xhttp network hides and disables it.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Enable Mux** (`mux.enabled`) | Carries many connections over one. | Switch, default off; off omits the whole mux object |
| **Concurrency** (`mux.concurrency`) | Connection cap per carrier connection. | Default 8 |
| **xudp Concurrency** (`mux.xudpConcurrency`) | UDP concurrency over xudp. | Default 16 |
| **xudp UDP 443** (`mux.xudpProxyUDP443`) | UDP port 443 handling. | `reject` (default), `allow`, `skip` |

#### Sockopt and outbound chaining (dialerProxy)

The Sockopt section exists for every protocol and sets socket options on the outbound connection:

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Enable sockopt** | Applies the whole section. | Switch, default off |
| **TCP fast open** (`tcpFastOpen`) | TCP Fast Open. | Switch |
| **Multipath TCP** (`tcpMptcp`) | Multipath TCP. | Switch |
| **Penetrate** (`penetrate`) | Socket penetrate mode. | Switch |
| **Dialer proxy** (`dialerProxy`) | The tag of another outbound through which this outbound's connection is dialed; this is outbound chaining. | Free text; the form does not check that the tag exists, is not itself, or forms no loop, so type the tag exactly and never make a cycle. |
| **TCP keep-alive interval** (`tcpKeepAliveInterval`) | Keepalive interval in seconds. | Default 0 (omitted) |
| **Address Port Strategy** (`addressPortStrategy`) | Uses SRV/TXT records for address and port. | `none` (default), `srvportonly`, `srvaddressonly`, `srvportandaddress`, `txtportonly`, `txtaddressonly`, `txtportandaddress` |

Chaining example: build a VLESS outbound `de-exit`, then set **Dialer proxy** to `de-exit` on outbound `via-de`; traffic for `via-de` first goes to `de-exit` and connects to its own destination from there. Both outbounds must be in the same list.

#### The JSON tab and link import

The **JSON** tab shows the same outbound as JSON. Above it is the **Link** row: paste a config link and press the convert button to fill the form; you still press the dialog **Add/Save** and the page **Save** afterwards.

- Supported schemes: `vmess://`, `vless://`, `trojan://`, `ss://`, `hysteria://`, `hysteria2://`, `hy2://`, and WireGuard configs/links (a `.conf` file, `wireguard://`, `wg://`, outbound or sing-box JSON, and Clash-like YAML). There is no link import for SOCKS, HTTP, Freedom, Blackhole, or DNS.
- The tag comes from the link name (`#remark`, or `ps` in VMess); without one it becomes `out-{protocol}-{port}`. An imported Shadowsocks has **Enable IV Check** on. Hysteria from `hysteria://` is version 1, from `hysteria2://`/`hy2://` version 2.
- Multi-config WireGuard: the first config converts and the rest stay in the Link box; save the first, then convert again. Keys must be valid 32-byte Base64; a non-IP DNS entry is skipped with a warning.
- Editing the JSON maps back into the form immediately, and invalid JSON shows an error. The dialog saves from the form, so advanced fields the form does not have (for example Freedom fragment/noise, DNS `nonIPQuery`, Shadowsocks UoT, KCP numeric parameters, Hysteria masquerade, and extra sockopt/xhttp keys) are dropped when saving from this dialog. To keep them, use the page's advanced JSON editor and do not open this dialog on that outbound.

#### The Target tab: propagating to custom nodes

The **Target** tab chooses which custom nodes receive the same change: "Changes apply to default nodes automatically. Select the custom nodes that should get the same change." **Select all** checks every applicable node. A node that lacks the outbound (**missing**), has a different version (**different**), or already uses the destination tag (**conflict**) cannot be selected. With no custom nodes it says so. Selections queue and apply only after the page **Save** succeeds; an applied/skipped/failed summary is shown. A rename during propagation also updates rule references, balancer selectors, and observatory selectors on that node.

The one-click tools in step 7 have no such tab; WARP, NordVPN, and Mullvad work on the current target's list, Tor on the default template reaches every active node, and Windscribe and Psiphon work on one specific node only.

### Step 5: A quick example

1. Set the target to a node, press **Add Outbound**, choose tag `de-exit` and protocol VLESS, enter the address, port, ID, and Reality security (SNI, public key, short ID) from the server config, and press **Add**.
2. On the Routing tab, make a rule sending the intended traffic to `de-exit`, or make the outbound the default with **Move to top**.
3. Press **Save** and **Restart Core**, then test the row with **Latency**.

### Step 6: Outbound subscriptions

**Outbound subscriptions** in the toolbar opens a dialog that fetches a list of config links from a subscription URL and merges its outbounds into every node's runtime configuration without saving them into the template.

| Field (key) | What it does | Values / default | Use |
| --- | --- | --- | --- |
| **Remark** (`remark`) | Display name of the subscription. | Optional; example `Provider name` | Recognizing the source |
| **Subscription URL** (`url`) | Where the link list is fetched from. | Required; http/https only. A username/password in the URL is stored as-is and shown in the list to authorized admins. | A provider subscription |
| **Tag prefix** (`tagPrefix`) | Prefix for generated outbound tags, for stability after refresh. | Optional; empty means an automatic `subN-` prefix | Stable rule references |
| **Refresh interval** (`updateInterval`) | Minutes between automatic refreshes. | Default 10; minimum 1 | Shorter for a fast-changing source |
| **Enabled** (`enabled`) | Whether the subscription joins the runtime configuration. | Default on | Pausing without deleting |
| **Prepend** (`prepend`) | Whether its outbounds come before or after the template's. | Default off (after the template) | On means the first subscription outbound can become the default for unmatched traffic. |
| **Allow private hosts** (`allowPrivate`) | Allows fetching from a private/local host. | Default off; off rejects private, loopback, and link-local hosts. | Only for a trusted internal source; turning it on opens requests into the panel's internal network. |

- The eye button (**Preview**) fetches the URL without saving and shows `tag · protocol` badges; preview tags are the raw link tags, not the final prefixed ones.
- **Add/Save** stores the subscription but does not fetch immediately; a background refresher checks every minute and a new subscription is fetched on the next check. A row's refresh button fetches at once, even when the subscription is disabled (it still stays out of the runtime configuration until enabled).
- The **Saved subscriptions** list has move up/down (priority order), **Remark**, outbound count, status (a red error with its message, or the last successful fetch time), the **Enabled** switch, and edit/refresh/delete actions. Delete is immediate and asks for no confirmation. An empty list shows "No outbound subscription yet."
- The body may be plain text, one link per line, or whole-body Base64; blank lines and lines starting with `#` are ignored, and unknown or broken lines are silently skipped. Accepted schemes: `vmess://`, `vless://`, `trojan://`, `ss://`, `v2rayn://shadowsocks/`, `hysteria2://`, `hy2://`, `wireguard://`, and `wg://`; version-1 `hysteria://` is not accepted in subscriptions. The body cap is 8 MiB, the fetch timeout 30 seconds, and at most 10 redirects are followed.
- The final tag is built from the prefix and the link name (or its row number without a name) and stays fixed for the same link across refreshes; duplicate tags inside one subscription get `-1`, `-2` suffixes. Changing the prefix later does not rename existing links; only new links take the new prefix. If a subscription tag collides with a template tag or another subscription's, the merge does not deduplicate it and can break the node configuration; choose a unique prefix.
- Runtime order: **Prepend** subscriptions in priority order first, then the template/custom outbounds, then ordinary subscriptions. This applies on every node, including custom ones. A failed fetch records the error but keeps the previously fetched outbounds. Deleting or disabling a subscription removes its outbounds from the runtime after sync; rules referencing its tags are neither checked nor fixed.
- Active subscription outbounds appear on the Routing tab under **Subscription outbounds** with a green `subscription` badge: tag, protocol, address, traffic, latency, and a per-row test, but no edit/delete/reset from that table.

### Step 7: One-click providers

All of them open from the **More** menu. WARP, NordVPN, and Mullvad build a WireGuard outbound in the current target's list and need the page **Save**. Tor, Windscribe, and Psiphon run a local proxy service on a node and build a local SOCKS outbound (`127.0.0.1`); they sit in the managed table and have **Check service health**. Deleting a managed outbound from the list does not stop or remove the service on the node.

#### WARP

Cloudflare WARP: a WireGuard outbound with the default tag `warp`, no Cloudflare account needed to register a device. It opens from **Create WARP** or **Manage WARP**; the latter shows when an outbound tagged `warp` exists.

- **Create WARP device**: the browser generates a WireGuard key pair and registers a device through Cloudflare's API. The account is stored in the panel and shown in the dialog in plain text: **Access token**, **Device ID**, **License key**, **Private key**, and the registered/updated dates. Treat this dialog like a keys page and do not screenshot it.
- **Refresh info** fetches the remote configuration; **Apply generated outbound** builds or replaces the `warp` outbound from it (/32 and /128 addresses, reserved bytes from the client_id, `ForceIP` strategy). The reset button only clears the remote display.
- **WARP+/License key**: enter an optional WARP+ license and press **Update license**; empty means the free tier. There is no way to clear a license in the UI.
- **Remove account** removes the stored account, the `warp` outbound, and the WARP routing domains; removal is local only and does not revoke the device at Cloudflare.

The manual form (**Manual outbound**) is for credentials exported from warp-cli or the official client:

| Field (key) | Values / default |
| --- | --- |
| **Tag** (`tag`) | Default `warp` |
| **Private Key** (`secretKey`) and **Public Key** (`publicKey`) | Both required; **Generate Keys** makes a fresh pair and replaces the current one. |
| **Endpoint** | Required; default `engage.cloudflareclient.com:2408` |
| **Client IPv4** and **Client IPv6** | Optional; `/32` and `/128` are appended automatically. |
| **Reserved bytes** (`reserved`) | Usually three numbers from the client_id. **Insert random reserved bytes** fills random values, but valid reserved bytes must come from the official client; random ones usually do not work. |
| **MTU** | 576–1600, default 1420 |
| **Notes (optional)** (`notes`) | Stored on the outbound itself. |

Saving manually replaces the same-tag outbound or appends a new one, and still needs the page **Save**. WARP health uses the ordinary test, and the WireGuard latency test becomes ICMP (step 2).

Domain routing for WARP lives on the Basics tab under **WARP Routing**: pick from the ready list (Apple, Meta, Google, OpenAI, Spotify, Netflix, Reddit, Speedtest, as `geosite:...`) or add a custom domain to create the `outboundTag: warp` rule. A domain cannot be removed from that section; edit the rule on the Routing tab.

#### NordVPN

Builds a WireGuard outbound from a NordLynx server on your NordVPN account; an active NordVPN account is required. The dialog is titled **NordVPN NordLynx**.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Access token** (`token`) | Your NordVPN account token; fetches the NordLynx private key. | The help text says it is used once, but the token and the private key are both stored in the panel, and the private key is shown in the dialog in plain text. |
| **Manual private key** (`privateKey`) | Alternative: enter the NordLynx private key directly. | No format validation; saving it clears any stored token. |
| **Country** | Server country. | The country list loads once a key is ready. |
| **City** | City filter; **All cities** means all. | Servers are sorted by load. |
| **Server** | The specific server; city, name, and load percentage show. | The first server is selected automatically. |

**Add outbound** or **Update outbound** builds `nord-{hostname}` with the fixed address `10.5.0.2/32` and the server endpoint on port 51820; only one Nord outbound is kept and building again replaces it. The logout button removes the stored data and the Nord outbound, and also deletes routing rules referencing its tag. The page **Save** is required, and the ordinary WireGuard test applies.

#### Mullvad

Builds a WireGuard outbound from a device config from your Mullvad account; the panel does not log in and you bring the config yourself. A Mullvad key (device) works on one node at a time; create a separate device for each node.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Mullvad outbound** | Picks an existing outbound to edit, or **New outbound**. | Shown only when a Mullvad outbound exists. |
| **Outbound name** (`tag`) | The outbound tag. | Automatic `Mullvad`, then `Mullvad-1`, and so on; duplicates are rejected. |
| **Mullvad WireGuard config** | The WireGuard file text from your account; **Fill fields** fills the four fields below and clears the text. | Must contain PrivateKey and PublicKey. |
| All-servers zip | Drop or select Mullvad's all-servers zip to read its server list. | Only `.conf` files inside the zip are read; processing happens in the browser. |
| **Country** and **Server** | After the zip, pick a server to fill the fields. | Each country shows its server count. |
| **Ping** and **Ping all servers** | ICMP from the selected node to the server endpoint; the result sits next to the server name and sorts the list fastest first. | Disabled on the default template; batches of 50. Ping only proves network reachability, not a working tunnel. |
| **Private Key**, **Address**, **Server public key**, **Endpoint** | The final outbound values. | Keys must be 44-character Base64 and the endpoint must look like `host:port`. |

**Add N servers in {country}** adds every server of the selected country at once; duplicate names are skipped and their count reported. The built outbound has `noKernelTun` on and the `ForceIP` strategy. Deleting inside the dialog removes the outbound and keeps the dialog open. The page **Save** is required.

#### Tor

Runs one independent Tor instance per exit country on the node and builds a local SOCKS outbound without authentication. No account or credentials are needed. On a specific node it builds only there; on the default template it builds on every active node (not disabled or limited ones). Setup is background and asynchronous: the success message means the work started, not that every node finished; node failures land only in the panel log, so after the page **Save**, check each row with **Check service health**.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Exit locations** (`locations`) | Exit countries, one Tor instance each. | Default `de`; 1–20 countries, no duplicates, two-letter codes |
| **Starting SOCKS port** (`startPort`) | Local port of the first instance. | Default 9050; the generated range must stay within 1024–65535 |
| **Port direction** (`direction`) | Later instances' ports **Increase** or **Decrease**. | Default Increase |
| **Port step** (`portStep`) | Port spacing between instances. | 1–1000, default 1 |
| **Tag prefix** (`tagPrefix`) | The country code is appended automatically. | Default `tor`; final tags like `tor-de`; a tag already in the list is rejected |
| **Require selected exit countries** (`strict`) | Restricts Tor exits to the chosen countries. | Switch, default on; off makes the country a preference and Tor may exit elsewhere |

The **Generated outbounds** preview shows each tag and `127.0.0.1:port`. A port or country already taken by another managed outbound on the same target is a conflict error. **Start setup** starts the service and adds the outbounds to the list; the page **Save** is still required.

#### Windscribe

Installs the official Windscribe CLI on the selected node, signs in with your account, and exposes the active location as an authenticated local SOCKS outbound. It works on one specific node only, not the default template. Each node has one active location and one Windscribe outbound.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Username** (`username`) | Your Windscribe account. | 3–128 characters |
| **Password** (`password`) | The account password; sent to the node so the CLI can sign in. | 8–256 characters |
| **Location** (`location`) | The active country; selectable only after **Login and load locations**. Locations outside your account's reach are disabled with a `(Pro)` marker. | Exactly one location |
| **SOCKS port** (`port`) | The local proxy port. | Default 18888; 1024–65535 |
| **Tag prefix** (`tag`) | The country code is appended automatically. | Default `windscribe`; letters, numbers, dots, underscores, and hyphens only; a duplicate final tag is rejected |

**Set up outbound** applies on the node at once (it can take a few minutes) and generates a random username/password for the local SOCKS, stored inside the outbound itself. Changing country means setting up again with a new tag and deleting the old outbound by hand, because the second one conflicts with the singleton first. Then the page **Save** and **Check service health**.

#### Psiphon

Runs one local Psiphon SOCKS proxy per requested exit region on the selected node. It has no username or password; it needs the configuration issued for your distribution, and it works on one specific node only.

| Field (key) | What it does | Values / default |
| --- | --- | --- |
| **Psiphon configuration** (`config`) | The distribution config JSON; sent to the node to run the proxies. | Required; a valid JSON object, at most 1 MB |
| **Available exit regions** (`locations`) | The regions Psiphon reports for this config on the node; press **Load available regions** first. Editing the config text invalidates the loaded list. | 1–20 regions, no duplicates |
| **Starting SOCKS port** (`port`) | Each region takes the next port. | Default 20888; all ports must stay within 1024–65535 |
| **Tag prefix** (`tag`) | The country code is appended automatically. | Default `psiphon`; letters, numbers, dots, underscores, and hyphens only; a duplicate final tag is rejected |

The **Generated outbounds** preview shows each region's tag and port. **Set up outbounds** applies on the node and builds unauthenticated local SOCKS outbounds; then the page **Save** and **Check service health**. Unlike Tor and Windscribe, a port clash with an existing outbound is not checked before setup; pick ports that are free on the node.

## Reverse proxy tab

{{< panel-shot "xray-reverse" "Reverse proxy tab" >}}

A reverse proxy connects an internal device with no public IP to a public server through an outbound VLESS connection, so traffic from the public server's inbounds returns over that connection and reaches a target outbound on the internal device; its main use is exposing an internal service, such as a home server or LAN, to the internet through the public server. In current Xray it is built from two roles: **Internal device** (the old bridge), which has a VLESS outbound toward the public server on the internal device and whose reverse tag becomes a local virtual inbound, and **Public server** (the old portal), which has a static client with the same tag on its VLESS inbound and whose reverse tag becomes a virtual outbound. The legacy top-level `reverse` key with `bridges` and `portals` is no longer used and the panel deletes it on save.

The tab table shows **Type**, **Tag**, **Connection** (the VLESS inbound or outbound tag), and **Target outbound** (for a public server, the source inbound list) columns, with the total count and per-role counts above it. The sort menu only sorts the display.

### Step by step: two-sided setup

1. Prepare a VLESS inbound on the public server that is reachable from the internet and always has TLS, Reality, or VLESS Encryption; build a VLESS outbound to that inbound on the internal device. Address, port, UUID, flow, and transport and security settings must pair exactly on both sides.

2. In the internal device's target configuration, go to the **Reverse proxy** tab, click **Add reverse proxy**, choose the **Internal device** role, keep or change the tag, select the VLESS connection outbound and the **Target outbound**, and save. Note the displayed UUID and flow. The panel rejects a VLESS outbound without transport security for a public destination; private or local destinations are exempt from this check.

3. In the public server's target configuration, do the same with the **Public server** role: the same tag, the VLESS connection inbound, the same UUID and flow as the internal side, and the **Source inbounds** whose traffic should return through the tunnel.

4. **Save** both sides and wait for node synchronization. The public side tag only activates after the internal device connects; until then, source inbound traffic does not reach the virtual outbound.

5. Test from a source inbound and, on failure, check both nodes' logs; a UUID or flow mismatch is the most common cause of not connecting.

Scope note: each side is stored in its own target configuration; if both roles are on one node they share that configuration, and if the internal device and public server are separate nodes, each lives in its own custom configuration or in a shared Master, provided each side's VLESS inbound or outbound is in the same configuration. Editing or deleting a row also rewrites or removes the routing rule built for it, and other manual rules pointing at the same tag are also removed on delete; keep rules more complex than a plain `inboundTag` in the Advanced tab afterwards, knowing that editing the row returns it to a plain rule.

### Reverse proxy fields

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Add reverse proxy** | Opens the create dialog. | Button | Creating an internal or public role. |
| **Edit** on a row | Opens the **Edit reverse proxy** dialog with the row's values; the row's routing rule is replaced with a fresh plain rule. | Row button | Changing the tag, connection, or target. |
| **Delete** on a row | Without a confirmation prompt, removes the reverse marker from the outbound or inbound client and deletes rules pointing at the tag; the VLESS inbound and outbound themselves are not deleted. | Row button | Removing the reverse tunnel. |
| **Server role** (`type` in the form; in JSON the `reverse.tag` marker on the outbound or client) | **Internal device** means this side connects with a VLESS outbound and the tag becomes a local virtual inbound; **Public server** means this side has the VLESS inbound and the tag becomes a virtual outbound. | **Internal device** / **Public server**; default **Internal device** | Setting the tunnel direction. |
| **Tag** (`settings.reverse.tag` on the internal VLESS outbound, or `settings.clients[].reverse.tag` on the public inbound) | The tunnel's unique name on each side; on the internal side a rule `inboundTag: [tag]` to the target outbound is built, and on the public side a rule `outboundTag: tag` from the source inbounds. It must not collide with an inbound, outbound, or other reverse tunnel tag. The two sides may use different tags, but keeping them the same simplifies troubleshooting. | Text; default `reverse-N` based on the current count | Identifying the tunnel in rules and logs. |
| **VLESS connection** on the internal side (VLESS outbound tag) | The VLESS outbound the internal device uses to connect to the public server; only complete, secure VLESS outbounds are listed, and an outbound that already has a reverse tunnel is hidden except when editing itself. The **Test** button beside it tests the outbound on the target node. On save, the outbound settings are rewritten in flat form and only its first account is kept. | Pick from VLESS outbounds; default empty and required | The tunnel's return path to the public server. |
| **Target outbound** (`routing.rules[].outboundTag` for the virtual inbound rule) | Returned tunnel traffic leaves the internal device through this outbound; it can be `DIRECT` for the LAN, a proxy outbound, or even `BLOCK`. The VLESS connection outbound itself is not in the list. It also has a **Test** button. | Pick from outbounds; default empty and required | Delivering traffic to an internal service or to the internet as seen from the internal device. |
| **Connection UUID** on the internal side (display, from the VLESS outbound) | Shows the connection outbound account UUID so it can be entered exactly on the public side. | Read-only | Pairing the two sides. |
| **Flow** on the internal side (display, from the VLESS outbound) | The connection outbound account flow; **None** means empty. | Read-only | Pairing the two sides. |
| **VLESS connection** on the public side (VLESS inbound tag) | The VLESS inbound the internal device connects to; all VLESS inbounds are listed and their transport security is not checked in this dialog, so do not pick an inbound without TLS/Reality/Encryption. | Pick from VLESS inbounds; default empty and required | The tunnel landing point on the public server. |
| **Connection UUID** on the public side (`settings.clients[].id`) | UUID of the static reverse client on the inbound; it must be exactly the internal VLESS outbound's UUID. The UUID format is validated. This UUID is the tunnel credential: anyone who has it and can reach the inbound can impersonate the internal device. | UUID; default a fresh random UUID | Authenticating the internal device to the public server. |
| **Flow** on the public side (`settings.clients[].flow`) | Must match the internal outbound's flow. This dialog only offers **None** and `xtls-rprx-vision`; other flows such as `xtls-rprx-vision-udp443` must be set from the Advanced tab. | **None** / `xtls-rprx-vision`; default **None** | Pairing the two sides. |
| **Source inbounds** (`routing.rules[].inboundTag`) | Inbounds on the public server whose traffic returns through the reverse tunnel; the VLESS connection inbound itself is not in the list and at least one inbound is required. One plain rule with all these inbounds is built per row; extra domain or IP conditions are JSON only. | Multi-pick from inbound tags; default empty | Choosing which services' traffic goes to the internal device. |
| **Cancel** in the dialog | Closes the dialog without changes. | Button | Aborting. |
| **Add** / **Save** in the dialog | Puts the row and its routing rule into the target configuration; disabled until required fields are complete and the tag is unique. On the public side the client email is built as `reverse.<tag>`. The page-level save is still required. | Button | Applying the tunnel to the configuration. |

### Mapping, domains, and operational notes

- **Traffic mapping**: a user connects to a source inbound on the public server, the routing rule sends them to the reverse tag's virtual outbound, traffic returns over the internal device's VLESS connection, appears on the internal device as the same tag's virtual inbound, and its rule hands it to the **Target outbound**. Restricting by domain, IP, or port requires JSON rules with extra conditions and the same tag.
- **Credential pairing**: UUID and flow must match on both sides, and the internal outbound's transport and security must fit the public inbound; the panel only checks that the internal outbound is complete and secure and cannot verify the pairing, because each side is saved separately.
- **Security**: a reverse tunnel is a way into the internal network. Keep the UUID secret, protect the public inbound with TLS/Reality or VLESS Encryption, scope the **Target outbound** and **Source inbounds** as narrowly as possible, and use a separate tag and UUID per internal device so removing one does not cut off the others.
- **Static client**: the reverse client on the public inbound is not a panel user and is kept when the runtime configuration is built; regular users of the same inbound are added from the database. A duplicate UUID with a regular user or another tunnel is not checked in the dialog and must not be used.
- **Delete and edit**: deleting a row only removes the reverse marker and the tag's rules; to fully close the entry, also change the UUID or disable the public inbound, because the old credential stays valid while the client exists on the inbound.

## Balancers

{{< panel-shot "xray-balancers" "Balancers tab" >}}

A balancer is a group of outbounds that a routing rule points at instead of one fixed outbound; for each connection it picks one member of the group according to its strategy. The Balancers tab lists the balancers (tag, strategy, selectors) with the Observatory settings below. With none defined: "No balancers configured yet."

### Balancer fields

The Add Balancer / Edit Balancer dialog also has Form, JSON, and Target tabs:

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Tag (`tag`) | The balancer's unique name that rules reference | Free text, required and unique; empty or duplicate gives "Tag is required and must be unique." | For example `eu-pool`; renaming the tag updates referencing rules automatically |
| Strategy (`strategy.type`) | How a member is picked from the group | `random` (default) / `roundRobin` / `leastLoad` / `leastPing`; shown in the list as Random / Round Robin / Least Load / Least Ping | See the strategy table below |
| Selectors (`selector`) | Tag prefixes of the outbounds that belong to the group | At least one, required ("Select at least one outbound tag."); pick from the list or type custom values (`tag1, tag2`) | A prefix, not an exact tag: `eu-` makes every outbound whose tag starts with `eu-` a member |
| Fallback (`fallbackTag`) | Outbound used when no healthy member is available | One outbound tag, or None (empty) | Safety net; empty means no fallback |

Notes:

- Blackhole outbounds and the outbound tagged `blocked` cannot be balancer members or the fallback; the panel removes them from the pick lists, and if they are already in the config they are silently dropped when the balancer is edited.
- Selectors are prefixes: a new outbound created with the same prefix joins the group automatically; conversely, a very short prefix (such as `e`) may pull in unintended outbounds.
- Next to Selectors and Fallback there is a Test button that tests the selected outbounds on the node.
- The `random` strategy is not written to the config (a missing `strategy` means random), and `fallbackTag` is written even when empty, as an empty string.

### Strategies and health dependence

| Strategy | Behavior | Depends on |
|---|---|---|
| `random` | Random pick from the group members | No health checking; a broken outbound can still be picked |
| `roundRobin` | Rotates through the members in turn | No health checking for the pick itself |
| `leastPing` | The member with the lowest measured latency | Observatory: outbounds are probed in the background and the pick uses the latest latency/health |
| `leastLoad` | The member with the best score from latency samples and the least-load settings | Burst Observatory: burst probing and latency sampling |

With `leastPing` and `leastLoad`, a member whose probe fails is excluded from selection; if all members are unhealthy, or the selector matches no outbound, the Fallback (if set) is used. Until the first probes complete there is no latency data and picks are made on incomplete data; wait a few minutes after creating a balancer for selection to stabilize.

#### Least load settings

Only when the strategy is `leastLoad`, a Least load settings section (`strategy.settings`) appears; every field is optional and leaving it empty means the core default:

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Expected nodes (`expected`) | Number of healthy outbounds the algorithm expects to be available | Integer ≥ 1; empty = core default | Tuning selection sensitivity when part of the group is down |
| Tolerance (`tolerance`) | Tolerance band relative to the best score | Number between 0 and 1 in 0.01 steps; empty = core default | Preventing all traffic from sticking to one member |
| Max RTT (`maxRTT`) | Latency ceiling for eligibility | Duration such as `1s`; empty = no explicit ceiling | Excluding very slow members |
| Baselines (`baselines`) | Baseline latencies for comparison | List of durations such as `1s, 2s`; empty = core default | Grading member scores against a baseline |
| Cost weights (`costs`) | A cost weight per matched outbound; "A higher value makes the matching outbound less likely to be picked." | Each row: Outbound tag (`match`), a `regexp` checkbox (match by regular expression instead of prefix), and a numeric value (`value`, default 1); Add weight button | Preferring a cheaper/local outbound and pushing back an expensive one without removing it from the group |

### Observatory and Burst Observatory

These two sections sit below the balancer list and are **created and deleted automatically**: "Observatory is created automatically for leastPing and leastLoad balancers." Exactly what the panel does on every balancer add/edit/delete:

- If at least one `leastPing` balancer exists, the Observatory section is created (otherwise deleted), and those balancers' selectors are added to its Subject selector.
- If at least one `leastLoad`, `roundRobin`, or `random` balancer exists, the Burst Observatory section is created (otherwise deleted), and their selectors are added to its Subject selector. So even a random balancer creates a Burst Observatory, although it does not use its data.
- Values you added to Subject selector by hand are kept, with balancer selectors merged in; but a selector removed from a balancer is not automatically removed from Subject selector, so review it by hand after changing selectors.
- Editing Observatory fields directly only changes the form until Save; automatic creation/deletion happens only when balancers change.

**Observatory** — "Probes outbounds in the background. Used by leastPing balancers.", with a "Used by:" line naming the balancers (or "no balancer"):

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Subject selector (`observatory.subjectSelector`) | Tag prefixes of outbounds to probe; "Prefixes of outbound tags to probe. Balancer selectors are added automatically." | Comma-separated prefix list | Normally leave alone; only to probe extra outbounds |
| Probe URL (`observatory.probeUrl`) | URL requested through each outbound to measure latency/health | Default `https://www.google.com/generate_204` | If that destination is unreachable from your node, set a reachable one, or every member looks unhealthy |
| Probe interval (`observatory.probeInterval`) | How often probing repeats | Duration such as `10s`, `5m`, or `1h`; default `10m` | Shorter interval = faster reaction to failures, more load |
| Probe concurrently (`observatory.enableConcurrency`) | "Probe all outbounds at once instead of one by one." | Switch; the panel-created default is on | Keep on for larger groups |

**Burst Observatory** — "Probes outbounds in bursts. Used by leastLoad balancers.":

| Field (label + config key) | What it does | Values/default | Use |
|---|---|---|---|
| Subject selector (`burstObservatory.subjectSelector`) | Tag prefixes of outbounds under burst probing | Prefix list | As with Observatory, normally automatic |
| Destination URL (`burstObservatory.pingConfig.destination`) | Probe URL | Default `https://connectivitycheck.gstatic.com/generate_204` | A destination reachable from all outbounds |
| Connectivity check URL (`burstObservatory.pingConfig.connectivity`) | "Checked only after a probe fails, to tell local network problems apart. Leave empty to skip." | Empty by default | Separating outbound failure from the node's own network failure |
| Interval (`burstObservatory.pingConfig.interval`) | "Minimum 10s. Expected average probe interval per outbound." | Duration; default `1m` | Denser sampling = fresher data and more load |
| Sampling (`burstObservatory.pingConfig.sampling`) | Samples per burst | Integer ≥ 1; default `10` | More samples, a more stable score |
| Timeout (`burstObservatory.pingConfig.timeout`) | Deadline for each probe | Duration; default `5s` | An outbound slower than this counts as failed |
| HTTP method (`burstObservatory.pingConfig.httpMethod`) | Probe request method | `HEAD` (default) / `GET` | Set `GET` if the destination does not answer HEAD |

### Managing balancers and interaction with rules

| Task | How |
|---|---|
| Add/edit | Add Balancer, or the Edit action on a row; balancer order in the list does not affect selection |
| Delete | Delete action; if a rule references it, a warning appears: "This balancer is used by N routing rule(s). Delete it anyway?" — after deletion those rules point at a missing balancer and must be fixed or removed |
| Use in a rule | In the rule dialog, choose Balancer instead of Outbound Tag; higher rules still match first, and the balancer only decides that rule's destination |
| Rename a balancer tag | Referencing rules are updated automatically |
| Rename an outbound tag | Selectors equal to that exact tag are updated; a prefix selector that no longer matches is not fixed automatically |
| Propagate to nodes | The Target tab in the balancer dialog, as with rules |

**Full example:** you have three outbounds tagged `eu-de`, `eu-nl`, and `eu-fi`. Create a balancer tagged `eu-pool` with strategy `leastPing` and selector `eu-`, and set Fallback to the direct outbound; the panel creates the Observatory automatically and adds `eu-` to its Subject selector. Then, on the rules tab, add a rule with your domains and destination Balancer: `eu-pool`, and move it above the general rules. That traffic now always leaves via the fastest healthy European outbound, and if all three go down it leaves via the direct fallback. To see the result before saving, set the Target to a node and use that rule's Test action.

## DNS and Fake DNS tab

{{< panel-shot "xray-dns" "DNS tab" >}}

The **DNS** tab configures Xray's built-in DNS module for the selected target: the module is used for IP-based routing decisions and for resolving target domains in outbounds, and with a DNS outbound or tunnel inbound it can also take over user DNS traffic. Only A and AAAA records are supported. The **Fake DNS** section defines the pool of synthetic IPs handed out for domains by the special `fakedns` server, so that sniffing on the inbound can later recover the original domain.

Xray resolves a domain in this order: first the static `hosts` mapping (JSON only, below), then servers whose `domains` match the domain in list order, and finally the fallback servers — the remaining servers except those with **Skip Fallback** on. Each server's result is filtered by **Expect IPs** and **Unexpected IPs**, and if it becomes empty the next server is tried.

### Step by step

1. Turn on **Enable DNS**; if there is no DNS configuration, a default one is created (`servers: []`, strategy `UseIP`, tag `dns_inbound`, parallel query off).

2. Set the **General** options; for most installs the defaults are fine and only **Strategy** needs to match the node's IPv4/IPv6 reality.

3. Install a ready-made set with **Presets** or build servers one by one with **Add Server**; server order matters, and domain-specific servers should be scoped with **Domains** and **Skip Fallback**.

4. If you want Fake DNS, create a pool in the **Fake DNS** section and always add a DNS server with address `fakedns` as well; the pool alone receives no queries. Sniffing with `destOverride` including `fakedns` must also be enabled on the inbound receiving the traffic (in the inbound settings, not this tab).

5. **Save** and verify resolution using **DNS Log** in the Basics tab or the core log.

{{< callout type="warning" >}}
Turning **Enable DNS** off deletes both the `dns` and `fakedns` keys from the configuration. Also, if the existing DNS configuration has no servers and no `hosts` and the Fake DNS pool is empty, the page shows it as off and saving from any tab deletes it. Installing a **Presets** set replaces all current servers without asking.
{{< /callout >}}

### General DNS fields

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Enable DNS** (the `dns` and `fakedns` keys) | Whether the built-in DNS module exists in the target configuration. Turning it on creates the default configuration and shows the server and Fake DNS sections; turning it off deletes both keys. The initial state is detected from non-empty servers, `hosts`, or Fake DNS pools. | Switch; default off when `dns` is absent | When resolution must use specific servers and domain rules instead of the node's system DNS. |
| **Tag** (`dns.tag`) | Tag of query traffic generated by built-in DNS; routing rules can match it via `inboundTag` to send the queries themselves through a specific outbound. It does not apply to `localhost`, `fakedns`, or `+local` modes. | Text; default `dns_inbound` | Sending DNS queries through a tunnel or specific outbound and avoiding routing loops. |
| **Client IP** (`dns.clientIp`) | IP sent in the EDNS Client Subnet extension to the upstream server so answers come back closer to that network; Xray masks it to a /24 subnet for IPv4 and /96 for IPv6 itself. It must be a valid IP and the panel does not validate it. | Text; default empty (not sent) | Getting CDN answers near the users when the DNS server is elsewhere. |
| **Strategy** (`dns.queryStrategy`) | Caps all servers' capabilities and sets Xray's own default query type: `UseIP` both A and AAAA, `UseIPv4` A only, `UseIPv6` AAAA only, and `UseSystem` follows the node OS IPv4/IPv6 gateways. A server's own strategy cannot exceed this cap; a conflict (e.g. global `UseIPv4` with server `UseIPv6`) makes that server return empty. | `UseSystem`, `UseIP`, `UseIPv4`, `UseIPv6`; panel default `UseIP` | A node without working IPv6 should use `UseIPv4` so it does not wait on AAAA answers. |
| **Disable Cache** (`dns.disableCache`) | Turns off built-in DNS answer caching for all servers; it does not affect `localhost`. | Switch; default off (cache on) | When records change quickly and stale answers cause problems; the cost is more queries and latency. |
| **Disable Fallback** (`dns.disableFallback`) | Fallback servers are not built; only servers whose `domains` match are queried. If no server matches, resolution stays limited to domain-scoped servers. | Switch; default off | Strict separation: each domain resolves only from its designated server. |
| **Disable Fallback If Match** (`dns.disableFallbackIfMatch`) | If at least one domain-scoped server matches, no fallback is built; for unmatched domains, normal fallback still applies. | Switch; default off | Ruled domains must never resolve from a general server, while other domains resolve normally. |
| **Parallel Query** (`dns.enableParallelQuery`) | Instead of querying sequentially and moving on after failure, selected servers are grouped and queried concurrently: within a group the fastest valid answer wins, and the next group is tried only if the previous group fails completely. | Switch; default off (sequential) | Lower latency with several equivalent servers; more queries and network load. |
| **Use System Hosts** (`dns.useSystemHosts`) | Appends the node OS hosts file to the built-in DNS static mapping so those names resolve before any query. | Switch; default off | Internal names defined on the node itself. |

### Server list, presets, and the server dialog

The server table shows **Address**, **Domains**, and **Expect IPs** columns, with the server count and total domain count above it. The sort menu only sorts the table display and does not change the real server order in the configuration; the real order is the order servers were added, and changing it requires deleting and re-adding servers or editing the JSON.

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Presets** | Opens the **DNS Presets** dialog. | Button | Installing a ready-made set quickly. |
| **Install** for Google DNS | Replaces the servers with `8.8.8.8`, `8.8.4.4`, `2001:4860:4860::8888`, and `2001:4860:4860::8844`. | Button in the presets dialog | Google public DNS. |
| **Install** for Cloudflare DNS | Replaces the servers with `1.1.1.1`, `1.0.0.1`, `2606:4700:4700::1111`, and `2606:4700:4700::1001`. | Button | Cloudflare public DNS. |
| **Install** for Adguard DNS | Replaces the servers with `94.140.14.14`, `94.140.15.15`, `2a10:50c0::ad1:ff`, and `2a10:50c0::ad2:ff`. | Button | Ad and tracker filtering at DNS level. |
| **Install** for Adguard Family DNS (**Family** badge) | In the current version it installs exactly the same four addresses as Adguard DNS. | Button | Family label; verify the addresses in the table before relying on it. |
| **Install** for Cloudflare Family DNS (**Family** badge) | Replaces the servers with `1.1.1.3`, `1.0.0.3`, `2606:4700:4700::1113`, and `2606:4700:4700::1003`. | Button | Cloudflare family filtering. |
| **Add Server** | Opens the create-server dialog; the new server is appended to the end of the list. | Button | A custom or domain-scoped server. |
| **Edit** on a row | Opens the **Edit Server** dialog with that server's values. A string server (such as from presets) becomes an object on save and gains the dialog defaults, including **Skip Fallback** on; JSON-only server fields (below) are dropped when editing from this dialog. | Row button | Changing one server. |
| **Delete** on a row | Removes the server from the list without a confirmation prompt; until the page **Save**, reloading the page brings it back. | Row button | Removing a broken or extra server. |
| **Address** (`dns.servers[].address`) | Upstream server address. Supported forms: a plain IP for UDP, `localhost` for the node's system DNS, `tcp://host` for DNS over TCP, `https://host/dns-query` for DoH, `fakedns` for Fake DNS, and `+local` forms such as `https+local://...` and `quic+local://...` that query directly from the node without routing. An empty address is not rejected by the dialog but does not make a valid server. | Text; default empty with placeholder `8.8.8.8` | Choosing the DNS protocol and provider; DoH to prevent query tampering on the path. |
| **Port** (`dns.servers[].port`) | Server port for UDP and TCP modes. It has no effect for DoH and `+local` modes, where a non-standard port belongs in the URL itself. An invalid or empty value becomes 53 when the dialog is saved. | Number 1 to 65535; default `53` | A DNS server on a non-standard port. |
| **Strategy** per server (`dns.servers[].queryStrategy`) | This server's strategy, capped by the global strategy. The dialog always writes it, even if it was absent in JSON. | `UseSystem`, `UseIP`, `UseIPv4`, `UseIPv6`; default `UseIP` | For example A-only for one service's domains. |
| **Domains** (`dns.servers[].domains`) | Domains this server is prioritized for; the format matches routing rules (`domain:`, `full:`, `geosite:`, etc.) and entries are comma-separated. Empty means a general server. | Text list; default empty, placeholder `example.com, *.example.com` | Separate DNS for internal domains, one country, or one service. |
| **Expect IPs** (`dns.servers[].expectIPs`) | Only IPs inside these ranges or `geoip:` sets are accepted; if none remain, the next server is tried. Adding `*` to the list means the original answer is returned if nothing matches, so the query does not fail. Comma-separated. | IP range list; default empty | Detecting poisoned or wrong-region answers and moving to the next server. |
| **Unexpected IPs** (`dns.servers[].unexpectedIPs`) | The inverse of the previous field: IPs inside these ranges are removed, and `*` has the same return-original behavior. | IP range list; default empty | Rejecting answers pointing into a specific range, e.g. filtered IPs. |
| **Skip Fallback** (`dns.servers[].skipFallback`) | This server is not placed in the fallback list for other domains and is only queried when its `domains` match. Note: the dialog default is on, while Xray's own default is off; a newly created general server with this default will not act as fallback for others. | Switch; dialog default on | A domain-dedicated server must not answer for other domains. |
| **Disable Cache** per server (`dns.servers[].disableCache`) | Turns off caching only for this server's answers; either the global or the per-server switch being on disables that server's cache. | Switch; default off | Fast-changing records of one specific domain. |
| **Final Query** (`dns.servers[].finalQuery`) | This server is the final attempt: the server list is truncated here and its result, even if empty after filtering, is final with no fallback. | Switch; default off | When a domain-scoped server's answer must be definitive and query leakage to another server is unacceptable. |
| **Cancel** in the server dialog | Closes the dialog without changing the list. | Button | Aborting. |
| **Add Server** / **Edit Server** in the dialog | Adds or replaces the server in the list; the page-level save is still required. All dialog fields are always written, including empty lists and off switches. | Button | Applying the server. |

### Fake DNS

The pool table shows **IP Pool** and **Pool Size** columns. Fake DNS gives each domain a synthetic IP from the pool and remembers the domain-to-IP mapping; when a connection to that IP returns to the inbound, sniffing with `destOverride: ["fakedns"]` recovers the domain so routing and outbounds work with the domain name. If the synthetic IP is not recovered, the connection fails, and the user's local DNS cache can also be polluted with synthetic IPs.

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Add Fake DNS** | Opens the create-pool dialog. Separate pools can be created for IPv4 and IPv6. | Button | Enabling Fake DNS for one IP family. |
| **Edit** on a row | Opens the **Edit Fake DNS** dialog. | Row button | Changing a pool. |
| **Delete** on a row | Removes the pool; deleting the last pool turns the `fakedns` key into `null`. | Row button | Turning Fake DNS off. |
| **IP Pool** (`fakedns[].ipPool`) | CIDR range of synthetic IPs. It must not overlap real user or destination networks. The panel does not validate the CIDR format, and an invalid value errors on the node. | CIDR; dialog default `198.18.0.0/16` (Xray's own IPv4 default pool is `198.18.0.0/15`) | Choosing the synthetic range; a common IPv6 example is `fc00::/18`. |
| **Pool Size** (`fakedns[].poolSize`) | Maximum number of domain-to-IP mappings kept; beyond it, the oldest mappings are evicted by LRU. It must not exceed the number of addresses in the pool, and the panel does not check this. An invalid value becomes 65535 when the dialog is saved. | Positive integer; default `65535` | Busy installs need a larger pool and size. |
| **Cancel** in the Fake DNS dialog | Closes the dialog without changes. | Button | Aborting. |
| **Add Fake DNS** / **Edit Fake DNS** in the dialog | Adds or replaces the pool in the `fakedns` list; the page-level save is still required. | Button | Applying the pool. |
| The `fakedns` server (`dns.servers[].address: "fakedns"`) | The link between the pool and the DNS module; it must be in the server list like a normal server. With **Domains** it can be limited to specific domains (whitelist), or kept away from domains by another domain-scoped server. | Fixed address `fakedns` | Without this server, the pool has no effect. |

### JSON only: DNS parts with no field in this tab

These keys have no field in the DNS tab and can only be edited from the **Advanced** tab; editing a server from the dialog drops the per-server keys in this list.

| Key | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| `dns.hosts` | Static domain-to-IP or IP-list mapping checked before any query; the value can also be a domain name to resolve recursively, and a `#3` value means immediate rejection with DNS response code 3. Without a prefix, matching is `full:`. A non-empty `hosts` alone makes the page show DNS as enabled. | Object of domain to address or address list; no default | Fixed IPs for internal domains, or avoiding a DNS loop for a domain-named DoH server. |
| `dns.script` | Path to a Lua script on the node that takes over the whole built-in DNS processing flow. | Path; default empty | Programmable resolution logic. |
| `dns.serveStale` and `dns.serveExpiredTTL` | Optimistic caching: an expired answer returns immediately and refreshes in the background; TTL is in seconds and `0` means never expires. Only effective with cache on. | Boolean and number; defaults `false` and `0` | Lower resolution latency. |
| `dns.servers[].id` | Server identifier for Lua scripts. | Text; default empty | Identifying the upstream in a script. |
| `dns.servers[].tag` and `dns.servers[].clientIP` | Per-server routing tag and client IP; absent means inheriting the global setting. | Text and IP; no default | Different routing or ECS for one server. |
| `dns.servers[].timeoutMs` | This server's response timeout in milliseconds; does not affect `localhost`. | Number; Xray default 4000 | Faster fallback from a slow server. |
| `dns.servers[].serveStale` and `serveExpiredTTL` | Per-server optimistic caching. | Boolean and number; default inherits global | Per-server cache tuning. |
| String server form (`dns.servers[]: "8.8.8.8"`) | A plain server with no domain rules; presets write this form. | Address string | Simple general server. |
| Object form of `fakedns` | Instead of an array of pools, a single object `{"ipPool": ..., "poolSize": ...}` is also accepted; this tab's table only shows the array form. | Object or array; no default | Compatibility with older configurations. |

## Advanced tab

{{< panel-shot "xray-advanced" "Advanced tab" >}}

The **Advanced** tab is the JSON editor for the selected target's configuration, for everything with no field in the other tabs: `policy` and levels, `api` and `stats`, `transport`, `dns.hosts`, inbound sniffing, outbound mux, and the like. Edits land in the page form immediately and show up in the other tabs, but nothing is sent to the panel until the page **Save** is clicked.

### Step by step

1. Select the right target and, before editing, take a backup of the current JSON with the **Copy** button.

2. Pick the editing mode: **Complete Template** for the whole configuration, or one of the section modes for only inbounds, outbounds, or routing rules.

3. Edit and watch the status badge: **Valid JSON** or **Invalid JSON** with line and column. Invalid text is silently ignored and does not enter the form; if you save, the last valid text is saved, not the invalid text on screen.

4. Use **Format** to make the text readable; keys are reordered to the panel's fixed order but values do not change.

5. **Save** and check the node log; valid JSON does not mean Xray accepts it.

### Editor controls

| Field | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| **Complete Template** | Edits the target's whole Xray configuration object; replacing it replaces every section, including inbounds and outbounds. | Default editor mode | Top-level keys such as `policy`, `dns`, `log`, and `transport`. |
| **Inbounds** | Edits only the `inbounds` array; the rest of the configuration is untouched. | JSON array | Sniffing or inbound settings with no UI field. |
| **Outbounds** | Edits only the `outbounds` array. | JSON array | Mux, sockopt, and outbound settings with no UI field. |
| **Routing Rules** | Edits only the `routing.rules` array; `domainStrategy` and balancers are not in this mode. | JSON array | Complex rules and their exact order. |
| **Status** badge | Shows syntactic validity of the current JSON; hovering shows the error text, and the error is also marked in the editor with a gutter annotation and line highlight. Empty text counts as valid but changes nothing. | **Valid JSON** / **Invalid JSON** / **Invalid JSON at line …, column …** | Finding syntax errors before saving. |
| **Format** | Rewrites valid JSON with two-space indentation and the panel's fixed key order; does nothing on invalid text, and turns empty text into `{}`. | Button | Readability and diffing versions. |
| **Compact** | Compacts the JSON onto one line; does nothing on invalid text. | Button | Transferring or storing a small backup. |
| **Copy** | Copies the editor's current text to the clipboard. A complete configuration contains secrets such as WARP and Reality private keys and reverse connection UUIDs. | Button | Backing up before editing; store it somewhere safe. |
| Full-screen button (expand/collapse icon) | Toggles the editor full-screen; on mobile an **Exit full screen** button also appears at the bottom. | Icon button | Editing large configurations. |
| The editor itself | Text editing with JSON highlighting, search, and basic autocompletion. Every valid change applies to the page form immediately and enables the page **Save** button; switching editing modes discards unsaved invalid text. | JSON text | Direct editing. |

### What breaks

- **Deleting or emptying `inbounds` or `outbounds`**, and empty or duplicate inbound/outbound tags, are rejected by the panel on save and nothing is stored.
- **Wrong types in section modes**, such as an object instead of an array in **Inbounds** mode, or an array of non-objects, usually error on save or on the node.
- **Semantically invalid keys** in `dns`, `policy`, `log`, `transport`, routing rules, and outbound settings pass panel validation, get saved, and can take the node's core down during sync; a routing rule pointing at a missing tag also saves, and matching traffic then never reaches its destination.
- **Deleting keys the panel relies on**, such as the `DIRECT` outbound or inbounds that hosts reference, silently breaks services; the panel injects users into inbounds itself when building the runtime configuration, and static clients inside `settings.clients` are not kept except reverse proxy clients.
- **The legacy top-level `reverse` key** with `bridges` and `portals` is deleted on read and save, along with routing rules depending on it; the new reverse proxy is built on VLESS (next section).
- **File and script paths** such as `routing.script`, `dns.script`, and log paths are interpreted on the node's filesystem; a wrong path or missing file fails startup, and Lua scripts execute on the node.
- **Secrets in the text**: copying or sharing a complete configuration leaks keys and UUIDs.

### JSON only: policy, statistics, API, and transport

| Key | What it does | Values & default | Use case |
| --- | --- | --- | --- |
| `policy.levels."0".handshake` | User connection handshake timeout for level 0, in seconds. | Number; Xray default 4 | Closing half-open connections faster. |
| `policy.levels."0".connIdle` | Connection idle timeout in seconds. | Number; Xray default 300 | Releasing abandoned connections. |
| `policy.levels."0".uplinkOnly` and `downlinkOnly` | How many seconds the other direction stays open after one direction closes. | Seconds; Xray default 1 | Letting final responses complete. |
| `policy.levels."0".bufferSize` | Per-connection buffer size in KB; `0` means no internal buffer limit. | Number; Xray default 0 | Memory versus throughput trade-off. |
| `policy.levels."0".statsUserUplink`, `statsUserDownlink`, and `statsUserOnline` | Per-user traffic and online counters; panel accounting needs them and the panel's merge logic keeps them on. Turning them off breaks user traffic accounting. | Boolean; `true` in the panel merge logic | Counting user traffic; do not touch. |
| `policy.system.statsInboundUplink/Downlink` and `statsOutboundUplink/Downlink` | The same four switches as the **Statistics** section of the Basics tab. | Boolean; absent key means on in the panel merge logic | Inbound and outbound counters. |
| `api` (`api.tag` and `api.services`) | Xray internal API services such as `HandlerService`, `StatsService`, and `LoggerService` under one tag; the panel sets this itself when building the runtime configuration and adds the `API_INBOUND` inbound and its routing rule. | Object; no default | Panel user management and statistics; manual edits are usually ineffective or breaking. |
| `stats` | Enables Xray's statistics module; an empty object is enough and the panel puts it in the runtime configuration. | Empty object; no default | Prerequisite for traffic counters. |
| `transport` | Legacy global transport settings for inbounds and outbounds without their own; in current Xray most settings live in each endpoint's `streamSettings`. | Object; no default | Compatibility with older configurations; use `streamSettings` for new settings. |
| `observatory` and `burstObservatory` | Outbound health and latency probing for balancers; they have fields in the **Balancers** tab and only their JSON form appears here. | Object; no default | Picking a healthy outbound in a balancer. |
| `inbounds[].sniffing` (`enabled`, `destOverride`, `routeOnly`, `metadataOnly`, `domainsExcluded`, `ipsExcluded`) | Detects the destination protocol and domain from inbound traffic; `destOverride` can include `http`, `tls`, `quic`, and `fakedns`. It has fields in the inbound settings, not in these four tabs. | Object; default off | Domain-based routing and Fake DNS domain recovery. |
| `outbounds[].mux` (`enabled`, `concurrency`, `xudpConcurrency`, `xudpProxyUDP443`) | Multiplexes outbound connections over one connection; incompatible with the Vision flow. It has fields in the outbound dialog, not in these four tabs. | Object; default off, `xudpConcurrency` default 16 | Reducing overhead of many connections. |
| `outbounds[].sendThrough` and `streamSettings.sockopt` | Egress source IP and socket options such as `domainStrategy`, `dialerProxy` for outbound chaining, and `tcpFastOpen`. | Text and object; no default | Egress from a specific IP or chaining outbounds. |
| `log.access` and `log.error` with a custom path | Log file path on the node beyond the three Basics options; Xray opens the file as its own user, and an invalid or unwritable path breaks core startup. | Path; default empty | Logging to a custom path. |
| `routing.domainMatcher` | Domain matching engine for rules, such as `hybrid` or `linear`. | Text; Xray default `hybrid` | Very large rule sets. |

## Xray logs

Log settings (level and paths) live on the Basics tab; live log output is on the separate **Xray logs** page: level filter (All / Errors / Warnings / Info / Debug), node and inbound selection, search by UUID, username, or inbound tag, and Wrap lines, Pause, Download, and Clear. See the full [Logs](../logs/) guide.

{{< panel-shot "xray-core-logs" "Xray logs" >}}
