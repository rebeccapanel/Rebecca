---
title: "Hosts"
weight: 8
description: "Create host entries that turn an inbound into the address, port, SNI, and transport options that clients receive."
adminOnly: true
---

A **host** is the client-facing view of one inbound. The inbound owns the server side — protocol, transport, listening port, TLS/REALITY keys and certificates, and the credentials a user authenticates with. The host owns what the client is told to connect to: the public **Address** and **Port**, the display name (**Remark**), and optional per-host overrides such as **SNI**, **Request Host**, **Path**, **ALPN**, **Fingerprint**, FinalMask, and client tuning. One inbound can have many hosts — for example one per domain, CDN, entry server, or forwarded port — and each host can produce several links for one account.

Creating a host alone gives it to nobody. A user receives a host only when all of these are true:

| Layer | What it decides | Where it is set |
| --- | --- | --- |
| Inbound | Protocol, transport, server port, security, credentials | **Inbounds** tab of this page |
| Host | Address, port, remark, and client overrides for that inbound | **Hosts** tab of this page |
| Service | Which hosts a group of users receives, and in which order | [Services](../services/) |
| User | Which service (and therefore which hosts) the user belongs to | User create/edit form |
| MyHosts | Optional per-admin rename, reorder, and hide for that admin's own users | [MyHosts](../myhosts/) |

So the normal workflow is: create the inbound, create one or more hosts for it, add the hosts to a service in the order users should see them, and assign users to that service. Editing a host afterwards changes every subscription that contains it the next time the client refreshes; nothing is pushed to clients that never refresh.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/hosts">Open Inbounds &amp; Hosts</a></p>

## Before you start

- The **Inbounds & Hosts** page has two tabs and opens on **Inbounds**; switch to **Hosts** (the tab is also reflected in the page hash, `#hosts`). Managing hosts needs the **Hosts** section permission (`sections.hosts`); sudo and full-access admins always have it. Without it the page shows "You do not have permission to manage host or inbound settings." This permission is global: an admin who has it manages every host, not only the hosts of their own services. See [Roles](../roles/).
- **Add host** stays disabled until at least one host-capable inbound exists. MTProto and Web inbounds never take hosts and do not appear in the **Inbound** selector.
- When an inbound that supports hosts is created and has no host yet, Rebecca automatically creates a default host with remark `Rebecca ({USERNAME}) [{PROTOCOL} - {TRANSPORT}]` and address `{SERVER_IP}`. Edit that host or add your own; you do not have to keep it. The exception is a service inbound (`setservice-<service_id>`): it must stay without hosts — see [Service inbound auto-assign](../service-auto-inbound/).
- A host has **no priority or weight field**. Order is decided only by the service's host order and, for a standard/reseller admin's users, by MyHosts. The order of rows on this page is just a list view (inbound tag, then host ID, then remark) and has no effect on subscriptions.

## Step 1: The host list

Open the **Hosts** tab. The band at the top summarizes the total host count (with the filtered count while searching, otherwise the number of inbounds that have hosts), enabled and disabled counts, the **Security Layer** distribution, and how many hosts have an **SNI** set.

{{< panel-shot "hosts-list" "Step 1: The host list" >}}

1. **Search hosts...** matches remark, address, request host, path, SNI, inbound tag, and port. The **Aa** toggle makes matching case-sensitive and the **ab** toggle requires a whole-word match.
2. The sort menu orders the list by any column, ascending or descending; clicking a column header does the same. This only changes your view.
3. The tag filter limits the list to hosts carrying selected **Tags** (see "Tags" in step 2).
4. **Show inactive hosts** is off by default, so disabled hosts are hidden until you tick it. The overview counts always include disabled hosts.
5. The refresh button (**Refresh hosts**) reloads the list from the server.
6. **Add host** opens the create dialog (step 2).

Each row shows **Host** (the remark, or "Untitled host"), **Status** (**Active**/**Inactive**), **Address** (all rotation values; "No address configured" when empty), **Port** (empty when the inbound port is inherited), **Inbound** (the tag; a host whose inbound no longer exists, or whose inbound has a validation error, carries a **Broken** badge with the reason on hover), **Tags** (first two, the rest collapsed), **SNI**, **Request Host**, and **Security Layer** (`inbound_default`, `tls`, or `none`).

The row Actions menu holds **Edit**, **Enable** or **Disable**, and **Delete**. Delete asks for confirmation ("Are you sure you want to remove this host?") and cannot be undone: the host is removed from every service and every MyHosts customization at the same time. Prefer **Disable** when you may need the host again — a disabled host keeps its service assignments and order but is never sent to users.

Ticking row checkboxes selects hosts and opens a bulk bar with the selected count and **Enable**, **Disable**, and **Delete**. Bulk enable/disable only act on the selected hosts that are currently in the opposite state. Bulk delete asks "Delete N selected host(s)?" first. When the list is empty you see "No active hosts yet. Use the button above to add one." — remember disabled hosts may exist behind **Show inactive hosts**; a search with no match shows "No hosts match your search."

## Step 2: Add a host — Basic information

Click **Add host**. The **Add new host** dialog ("Start with the required connection details. Optional overrides are grouped below.") has **Form** and **JSON** tabs that edit the same host; switching tabs keeps your edits. The form is grouped into **Basic information** (badge **Required**), **Routing & TLS**, **Advanced** (badge **Optional**, or "N configured" when FinalMask layers exist), and **Per-host client settings**. The last two groups are collapsed until you open them. **Create host** stays disabled until the required fields are valid; **Cancel** discards the dialog.

{{< panel-shot "hosts-add-dialog" "Step 2: Add a host" >}}

1. **Inbound** — required, preselected to the first inbound. Options read `tag (PROTOCOL - network)`. The host inherits protocol and transport from this inbound, and the rest of the form only shows fields this inbound supports, so pick the inbound first and re-check the form if you change it. Changing the inbound of an existing host moves the host (with its service assignments) to the new inbound.
2. **Remark** — required. This is the name users see in their client, for example `Germany CDN`. Emoji shortcodes are supported, and remark variables such as `{DATA_LEFT}` are substituted per user (see "Remark variables"). For WireGuard and OpenVPN inbounds the remark is a profile name instead: WireGuard allows only English letters, numbers, and underscores, at most 15 characters; OpenVPN also allows dots and hyphens. Variables are not offered there, and the profile-name rules are enforced with an inline error.
3. **Tags** — optional organizational labels for filtering this list; they are never sent to clients. Pick existing host tags or type a new one and press Enter. Tags are stored lowercased with whitespace collapsed, at most 20 tags of at most 32 characters each. Tags are not groups: user/admin groups live on the [Groups](../groups/) page and do not affect hosts.
4. **Address** — required. Type one or more domains or IP addresses, or pick from the addresses of your non-disabled [nodes](../nodes/) (shown as `name - address`). Several values enable rotation (step 3). Remark variables work here too — the default host's `{SERVER_IP}` resolves to the first connected node's address. A `*` anywhere in the value is replaced with a random string when the subscription is generated, which suits wildcard DNS/CDN names. The address is what the client dials; it does not have to be the inbound server itself, so CDN and forwarding addresses belong here.
5. **Port** — optional, 1–65535. Leave it empty to use the inbound's port (the placeholder shows `Inbound default: <port>`). Set it when this host is reached through a different public port that forwards to the inbound, for example `8443`. The field is hidden for OpenVPN, L2TP, PPTP, IKEv2, and AnyConnect inbounds, whose port comes from the inbound alone.
6. **Primary DNS** and **Secondary DNS** — WireGuard inbounds only, both required, prefilled with `1.1.1.1` and `8.8.8.8`. They must be IP addresses and are written into the WireGuard profile/link as its DNS servers. For every other protocol they are ignored and cleared on save.

Click **Create host**. The new host starts **Active**, but remember it reaches users only after you add it to a service.

### Editing, cloning, resetting, deleting

**Edit** opens the same form titled with the host's remark. The footer holds **Delete** (with confirmation), **Clone**, **Reset**, and **Save**. **Save** stays disabled until something actually changed and the form is valid; **Reset** discards unsaved edits back to the last saved values. **Clone** opens the **Clone host** dialog with every setting copied (including tags and disabled state) but no ID; adjust it and click **Add host** to save it as a new host. A clone is not added to any service automatically. Sudo and full-access admins also see a **Private note** field at the bottom of the edit dialog (up to 4000 characters, saved separately with **Save note**); it is internal only and never reaches clients.

The **JSON** tab shows the whole host as one JSON object, including `inboundTag` and every field below (`address_options`, `sni_options`, `host_options`, the `*_selection_mode` and `*_ttl_seconds` rotation fields, `finalmask`, `client_settings`, and so on). Editing JSON updates the form live; invalid JSON or a non-object `finalmask` shows an error and blocks saving. Unknown keys are ignored. This is the fastest way to copy a host configuration between panels, but the form is safer for day-to-day edits because it hides fields the inbound does not support.

{{< panel-shot "hosts-json-tab" "Host JSON tab" >}}

## Step 3: Multiple values and rotation (address_options and friends)

{{< panel-shot "hosts-rotation-controls" "Step 3: Multiple values and rotation" >}}

**Address**, **SNI**, and **Request Host** each accept several values. In the form you add them as separate entries; values are deduplicated case-insensitively, and exactly one value is chosen each time a subscription is generated — the client never receives the whole list. As soon as a field has more than one value, two extra controls appear under it:

- **Selection mode**: **Random** (the default) picks a value at random on every subscription generation, independently per field and per host. **TTL** keeps one value for a fixed window and then moves to the next value in order; the window is aligned to the clock, so all users see the same value during a window.
- **TTL seconds**: the window length for TTL mode, 1 to 2592000 seconds (30 days). It is disabled in Random mode, and if left empty in TTL mode the effective window is 60 seconds.

Rotation is not load balancing with weights and not failover: there is no health checking, and a client keeps the value it received until its next subscription refresh. Use several addresses for spread across entry points, and TTL mode when you want the whole user base to move together, for example during a domain rotation.

One pairing rule applies between **SNI** and **Request Host**: if the chosen SNI also appears among the request-host values, that same value is used as the request host, so matched SNI/host pairs stay together instead of rotating independently. **Use sni as host** (step 5) overrides this by always copying the SNI.

## Step 4: Routing & TLS

{{< panel-shot "hosts-routing-tls" "Step 4: Routing and TLS" >}}

This section appears only for VMess, VLESS, Trojan, Shadowsocks, and Hysteria inbounds, and inside it only the fields the selected inbound's transport and effective security support. The guiding rule is inheritance: **an empty field inherits the inbound's value**, and a filled field overrides it for this host only. There is no way to clear an inherited SNI, request host, path, ALPN, or fingerprint back to empty from the host — to remove one, change the inbound or point the host at a different inbound.

- **Security Layer** — **Inbound's default** (the default) inherits the inbound's security; **TLS** forces TLS for this host, for example when a CDN or reverse proxy terminates TLS in front of a plain inbound; **None** records "no override" and, in the generated links, behaves like inheriting — it does not strip TLS or REALITY from a secured inbound. There is no host-level REALITY option: REALITY parameters (public key, short ID, spider X) always come from the inbound. The fields below follow the *effective* layer: **SNI** and **Fingerprint** appear for TLS and REALITY, while **ALPN**, **Verify peer certificate by name**, and **Certificate fingerprint (SHA-256)** appear for TLS only.
- **SNI** — the TLS/REALITY server name the client sends and verifies against. Leave empty to inherit; set it when this host's endpoint presents a certificate for a different name than the inbound's. Several values rotate (step 3), and `*` and remark variables work here. The name must be covered by the certificate actually served at the address — see [SSL certificates](../ssl-certificates/) — or by the REALITY destination.
- **ALPN** — TLS only. Pick or type values; the offered values are `h3`, `h2`, and `http/1.1`. Only these stored combinations take effect: a single value, `h3,h2`, `h2,http/1.1`, or `h3,h2,http/1.1`; any other combination (for example `h3` + `http/1.1`) is discarded on save and the inbound value is inherited. Match the ALPN to what the endpoint negotiates — XHTTP over HTTP/3 needs `h3` alone.
- **Fingerprint** — the uTLS client fingerprint: empty (inherit), `chrome`, `firefox`, `safari`, `ios`, `android`, `edge`, `360`, `qq`, `random`, or `randomized`. For REALITY inbounds the inbound default is `chrome` when nothing is set anywhere.
- **Verify peer certificate by name** — TLS only. Pins the name the peer certificate must be valid for, independent of the SNI sent. Leave empty unless the endpoint's certificate name differs from both address and SNI.
- **Certificate fingerprint (SHA-256)** — TLS only. Pins the expected certificate: 64 hexadecimal characters per pin, several pins separated by commas (colons inside a pin are tolerated). **Generate automatically** connects from the panel server to the host's first address on the host port (or the inbound port, else 443), using the first SNI, else request host, else verify name, else the address as the TLS server name, and fills in the SHA-256 of the certificate it receives. Verify the result out of band before trusting it, and remember the pin breaks when the endpoint renews its certificate. Note that standard Hysteria links carry exactly one pin; a host with several pins on a Hysteria inbound makes subscription generation fail for its users.
- **Request Host** — the HTTP `Host` value, shown for WebSocket, HTTP, gRPC, HTTPUpgrade, XHTTP, mKCP, and QUIC transports, and for raw TCP with an HTTP header. The label changes with the transport: **Authority** on gRPC, **QUIC security** on QUIC. Several values rotate, `*` generates a random label for wildcard domains, and remark variables work here. Empty inherits the inbound's host/authority.
- **Path** — shown with the same transports; placeholder `/`. Keep `/` unless a reverse proxy expects a different path. The label changes with the transport: **Service name** on gRPC, **mKCP seed** on mKCP, **QUIC key** on QUIC (placeholder `none`). A non-empty path must start with `/` — including a gRPC service name or mKCP seed entered here. Remark variables in the path are substituted per user. Empty inherits the inbound's path/service name/seed/key.

Transport summary for **Request Host** / **Path**:

| Transport | Request Host label | Path label | Link parameters |
| --- | --- | --- | --- |
| WebSocket (`ws`) | Request Host | Path | `host`, `path` |
| HTTP / H2 | Request Host | Path | `host`, `path` |
| HTTPUpgrade | Request Host | Path | `host`, `path` |
| XHTTP | Request Host | Path | `host`, `path` (+ inbound `mode`/`extra`) |
| gRPC | Authority | Service name | `authority`, `serviceName`, `mode` |
| mKCP (`kcp`) | Request Host (header domain) | mKCP seed | `host`, `seed` |
| QUIC | QUIC security | QUIC key | `quicSecurity`, `key` |
| Raw TCP + HTTP header | Request Host | Path | `host`, `path`, `headerType=http` |
| Raw TCP, no header | — (hidden) | — (hidden) | inherited values only |


## Step 5: Advanced

The **Advanced** section is hidden entirely for OpenVPN, L2TP, PPTP, IKEv2, and AnyConnect inbounds, and each option inside appears only when the inbound supports it.

{{< panel-shot "hosts-add-advanced" "Step 5: Advanced options" >}}

### FinalMask (fragment, noise, and more)

{{< panel-shot "hosts-finalmask-tcp" "FinalMask TCP masks" >}}

**FinalMask** configures Xray FinalMask for this host with guided fields — there is no raw JSON to write, and the old fragment/noise patterns are part of it: a legacy `fragment_setting` (`length,interval,packet[,maxSplit]`, for example `10-100,100-200,tlshello`) becomes a TCP **Fragment** layer and a legacy `noise_setting` (for example `rand:10-20,100-200`) becomes a UDP **Noise** layer when the host is opened. Every FinalMask option requires Xray **26.6.22 or newer** on the client; older clients may ignore or reject the config. **Enable MUX** stays a separate switch.

Which mask collections you see depends on protocol, transport, ALPN, security, flow, and (for Shadowsocks) whether the inbound carries TCP, UDP, or both:

- **TCP connection masks** for TCP-like transports (raw TCP, WebSocket, gRPC, HTTPUpgrade, and XHTTP unless it is TLS with ALPN `h3` alone).
- **UDP packet masks** for mKCP, Hysteria, XHTTP-H3, and Shadowsocks with native UDP.
- **QUIC parameters** for Hysteria and XHTTP-H3.

Pick a mask type and click **Add**; safe starter values are filled in (Fragment starts as packets `tlshello`, lengths `10-100`, delays `100-200`; Noise starts as one random packet `10-20` bytes with delay `100-200`). Layers are ordered: layer 1 runs closest to the original traffic. Use the up/down arrows to reorder a layer and the trash icon to remove it. On UDP, **Realm** and **XICMP** are forced to be the first (and only socket) layer, and **Sudoku** is forced last and may appear once. The whole FinalMask must fit in 64 KiB of JSON.

TCP mask types:

| Type | Fields | Purpose |
| --- | --- | --- |
| **Custom header** | **Client variants**, **Server variants**, **Error variants**; each variant is a list of **Packet chunks** with **Content source** (**Fixed packet** with **Packet type** `array`/`str`/`hex`/`base64` and **Packet bytes**/**Packet**, or **Random bytes** with **Random length** and **Random byte range**) and **Delay (ms)** | Build custom packets for the start of a connection |
| **Fragment** | **Packets** (`tlshello` or a range such as `1-3`), **Maximum split count**, **Fragment lengths (bytes)**, **Fragment delays (ms)** — one value or range per line | Split TCP packets (the classic fragment option) |
| **Sudoku** | **Password** (with a generate button), **ASCII mode** (Default/`entropy`/`prefer_entropy`/`ascii`/`prefer_ascii`), **Custom table**, **Custom tables**, **Minimum padding**, **Maximum padding** | Encode packet shapes with a password and optional padding; the server side must use the same settings |
| **Source IP filter** | `blockedSourceIPs`, `allowedSourceIPs` (one IP/CIDR per line) | Allow or block clients by source IP |
| **XMC (Minecraft)** | `hostname`, `password`, `profiles` (JSON) | Make the connection look like a Minecraft session |

UDP mask types:

| Type | Fields | Purpose |
| --- | --- | --- |
| **Custom header** | **Packet mode** (Core default/**Prefix**/**Standalone**), **Client packets**, **Server packets** (same packet editor as TCP) | Custom UDP packets |
| **mKCP legacy** | **Header** (AES-128-GCM / XOR, `dns`, `dtls`, `srtp`, `utp`, `wechat`, `wireguard`), **Password / domain** | Legacy mKCP-compatible header; must match the server |
| **Noise** | **Reset interval (s)**, `script`, **Noise packets** (random/fixed packets with **Delay range (ms)**) | Add configurable noise packets and delays (the classic noise option) |
| **Salamander / Gecko** | **Password**, and **Gecko packet size** on QUIC transports | Salamander/Gecko obfuscation; for Hysteria this becomes the link's `obfs`/`obfs-password` |
| **Sudoku** | Same fields as TCP Sudoku | As above, always the last UDP layer |
| **XDNS** | `domains` (JSON, e.g. `[{ "names": ["t.example.com"], "types": [16] }]`), `resolvers` (JSON, e.g. `[{ "addrs": ["udp://8.8.8.8:53"] }]`), `extraPoll` (max 3) | Carry traffic through DNS domains and resolvers; not offered on QUIC transports |
| **XICMP** | **Datagram mode**, **IP addresses** | Carry UDP traffic through ICMP endpoints; first UDP layer only |
| **Realm** | **Realm URL** (`realm://token@example.com/id`), **STUN servers**, `ipMode`, `portMapping` (JSON), **TLS configuration** (server name, verify name, TLS versions, cipher suites, fingerprint, pinned certificate, ECH, ALPN, curves, certificates, and related switches) | Route UDP traffic through a Realm endpoint; first UDP layer only |
| **Source IP filter** | `blockedSourceIPs`, `allowedSourceIPs` | Allow or block clients by source IP |
| **UDP hop** | `mode`, `interval`, `remoteIPs`, `remotePorts` | Switch UDP ports or server IPs while connected |

**QUIC parameters** (Hysteria and XHTTP-H3) has its own enable switch and fields: **Congestion control** (Transport default/`reno`/`bbr`/`brutal`/`force-brutal`; negotiated `brutal` is Hysteria-only), **BBR profile**, **Brutal upload rate** / **Brutal download rate** (for example `60 mbps`), **Debug logging**, **Disable path MTU discovery**, `brutalDisableLossCompensation`, `disableChromeParrot`, `disableGSO`, `disableStatelessReset`, **UDP port hopping** with **Hop ports** and **Hop interval (s)** (not combinable with a Realm/XICMP first layer; for Hysteria the hop ports become the link's `mport`), and the numeric windows/timeouts **Initial/Maximum stream receive window**, **Initial/Maximum connection receive window**, **Maximum idle timeout (s)** (4–120), **Keep-alive period (s)** (2–60), and **Maximum incoming streams**.

How FinalMask combines with the inbound: if the host defines any FinalMask, its `tcp` list replaces the inbound's TCP list and its `udp` list replaces the inbound's UDP list, while `quicParams` are merged key by key over the inbound's. If the host defines none, the inbound's FinalMask (and any legacy fragment/noise) is inherited. Changing the host's inbound re-checks compatibility and drops layers the new inbound cannot carry, and likewise switches **Enable MUX** off when the new inbound cannot mux.

FinalMask travels in share links as the `fm` parameter (VMess payload field `fm`) and in Xray/V2Ray JSON output as `streamSettings.finalmask`. Subscription formats that cannot represent it (Clash/Mihomo, sing-box, Outline) fail with an explicit error telling the user to use Xray JSON output instead of silently dropping the mask, so only enable FinalMask on hosts whose users use compatible clients.

### Encryption (client), Allow Insecure, MUX, and toggles

- **Encryption (client)** — shown for VLESS, VMess, and Shadowsocks. It sets the client-side encryption written into links: VLESS `encryption` (for example `mlkem768x25519plus.native.0rtt.<key>`), VMess `security` (`auto`, `aes-128-gcm`, `chacha20-poly1305`, `zero`), or the Shadowsocks `method`, which must match the server or the config cannot connect. Empty (or `none`) inherits the inbound value. It must be a single value without spaces, `&`, `#`, or `?`, at most 8192 characters.
- **Allow Insecure** — TLS hosts only, off by default. Skips certificate verification in the client (`allowInsecure=1` / `insecure=1`). Use it only when the destination certificate genuinely cannot be verified; prefer fixing the certificate, **SNI**, **Verify peer certificate by name**, or a pin. Turning it off on the host does not clear an allow-insecure inherited from the inbound.
- **Enable MUX** — off by default; shown only when the inbound can mux (not for VLESS with `xtls-rprx-vision` flow over TCP, and not for UDP-only Shadowsocks). It asks supported clients to multiplex connections and takes effect in Xray/V2Ray JSON output (default template: concurrency 8, xudpConcurrency 8, xudpProxyUDP443 `reject`, unless your mux template overrides it; never combined with Vision). Plain share links do not carry it.
- **Use random user agent** — shown when the transport has a request host, off by default. It is stored on the host for exported configurations; whether a given client/output actually sends a generated User-Agent depends on the subscription format, so verify with your client before relying on it. For a fixed header, use the client-settings `headers` instead (step 6), noting the `Host` header itself is set by **Request Host**.
- **Use sni as host** — shown when both **SNI** and **Request Host** are visible, off by default. When on and an SNI is in effect, the request host is replaced with the SNI value, even if **Request Host** is filled.

## Step 6: Per-host client settings

{{< panel-shot "hosts-client-settings" "Step 6: Per-host client settings" >}}

**Per-host client settings** changes client behavior for this host only, never the server inbound. It appears for the same stream protocols as **Routing & TLS** (VMess, VLESS, Trojan, Shadowsocks, Hysteria). Everything here is optional; an untouched section stores `{}` and changes nothing. The whole object must be valid JSON of at most 64 KiB, and only the allowlisted client-only keys below are accepted — flow, keys, and credentials are rejected. SNI must still satisfy certificate/REALITY checks, and paths, service names, and authentication must remain compatible with the server.

For TLS hosts, guided fields edit `tlsSettings`:

| Field | Values | Notes |
| --- | --- | --- |
| **ECH Config List** | Base64 ECHConfig, or `domain+DNS URL` such as `cloudflare-ech.com+udp://1.1.1.1` | Needs Xray client 25.7.26+ and an ECH-capable endpoint. Clearing the field stores an empty value that disables inherited ECH; **Inherit / default** removes the override |
| **TLS Cipher Suites** | Colon-separated suite names | Exported as `cs` in links; setting it forces the link fingerprint to `unsafe` |
| **TLS Curve Preferences** | Comma-separated, e.g. `X25519, CurveP256` | Stored as a list |
| `minVersion` / `maxVersion` | Inherit, `1.0`, `1.1`, `1.2`, `1.3` | Minimum must not exceed maximum |
| `enableSessionResumption` / `disableSystemRoot` | Inherit, `true`, `false` | Boolean TLS switches |

For VMess, **VMess Client Encryption** offers Inherit / `auto` / `aes-128-gcm` / `chacha20-poly1305` / `none` / `zero`; it is exported in share links and overrides **Encryption (client)** when both are set.

**Advanced client tuning** groups the remaining knobs. Guided fields appear for `sockopt` always, for the transport group matching the inbound, and for `mux`; **Client overrides (JSON)** at the bottom edits the same object directly and is where the extra keys go:

| Group | Keys | Applies when |
| --- | --- | --- |
| `sockopt` | `tcpFastOpen`, `tcpMptcp` (bool); `tcpKeepAliveIdle`, `tcpKeepAliveInterval`, `tcpUserTimeout` (integer ≥ -1); `tcpMaxSeg`, `tcpWindowClamp` (≥ 0); `tcpCongestion` (string); `domainStrategy` (`AsIs`, `UseIP`, `UseIPv4`, `UseIPv6`, `UseIPv4v6`, `UseIPv6v4`, `ForceIP`, `ForceIPv4`, `ForceIPv6`, `ForceIPv4v6`, `ForceIPv6v4`); `happyEyeballs` object (`prioritizeIPv6`, `tryDelayMs`, `interleave`, `maxConcurrentTry`) | Xray JSON output |
| `wsSettings` | `heartbeatPeriod` (≥ 0), `headers` | WebSocket; heartbeat also exported in links |
| `httpupgradeSettings` | `headers` | HTTPUpgrade |
| `grpcSettings` | `multiMode`, `permit_without_stream` (bool); `idle_timeout`, `health_check_timeout`, `initial_windows_size` (integer ≥ -1); `user_agent` | gRPC; `multiMode` also exported as link `mode=multi`/`gun` |
| `kcpSettings` | `uplinkCapacity`, `downlinkCapacity` (≥ 0) | mKCP |
| `xhttpSettings` | `headers`, `scMaxEachPostBytes`, `scMinPostsIntervalMs` (number or `low-high` range), `xmux` object (`maxConcurrency`, `maxConnections`, `cMaxReuseTimes`, `hMaxRequestTimes`, `hMaxReusableSecs` ranges; `hKeepAlivePeriod` integer) | XHTTP; post sizes must stay within the server's limit |
| `tcpSettings` | `header.request` with `method`, `version`, `headers` | Raw TCP |
| `tlsSettings` | `echSockopt` (a nested `sockopt` object) | TLS, via JSON only |
| `mux` | `concurrency`, `xudpConcurrency` (-1 to 32767), `xudpProxyUDP443` (`reject`/`allow`/`skip`) | Only when **Enable MUX** is on and the outbound is not Vision |

Header names must be valid HTTP field names and cannot be `Host` (use **Request Host**); header values cannot contain line breaks. Most tuning requires Xray JSON output — ordinary share links cannot carry it; the exceptions exported in supported links are ECH, cipher suites, VMess encryption, and gRPC mode. TLS fingerprint emulation may override cipher suites, curves, and version preferences in the client. Optional features such as Happy Eyeballs need client-core support.

## VLESS Routing

Create rules in Xray Routing Rules first. For example, send ID 1 to `de-out` and 14 to `fi-out`. Select the matching VLESS inbound on the host. Find a rule by ID or destination, or type the desired number and choose **Add**. For a range such as 10–20, add a specific number. Use the arrows to reorder entries. Removing every entry restores the original UUID.

Set Remark to `{ROUTE_NAME} · {ROUTE_ID}`. An optional display name overrides the automatic outbound or balancer tag. Clear the name to restore automatic naming. If several destinations match or none is known, the automatic name is `Route 14` for ID 14. `{ROUTE_TAG}` is the unambiguous tag or an empty string. These variables apply to routed links. Tags used in remarks are visible to subscribers.

For the host entry in `PUT /api/hosts`, merge the following object with its other client settings.

```json
{"client_settings":{"vlessRoutes":[{"id":1},{"id":14,"name":"🇫🇮 Finland"}]}}
```

IDs are unique integers from 0 to 65535. ID 0 explicitly writes `0000`. An empty list leaves the UUID unchanged. Each selected route produces a link per effective port, all sharing the account quota and expiration. Two routes on ports 443 and 8443 produce four links. A composite group can have at most 32 expanded outbounds including address and SNI choices.

Confirm support on every participating node before rollout. Local tests covered Xray 26.9.9 and 26.11.9. To revert, remove the host selections and refresh subscriptions. Previously imported links remain on devices until refreshed.

## Remark variables

The remark can contain variables that are substituted for each user when the subscription is generated; the info button beside **Remark**, **Address**, and **Request Host** lists them. The same variables also work in **Address**, **SNI**, **Request Host**, and **Path**. Fifteen variables are offered:

| Variable | Replaced with |
| --- | --- |
| `{SERVER_IP}` | Address of the first connected node (falling back to the first non-deleted node); empty when no node address exists |
| `{SERVER_IPV6}` | Always empty — it is removed |
| `{USERNAME}` | The user's username |
| `{user_id}` | The user's numeric ID |
| `{DATA_USAGE}` | Traffic used, human-readable |
| `{DATA_LIMIT}` | Traffic limit, or `∞` when unlimited |
| `{DATA_LEFT}` | Remaining traffic, or `∞` when unlimited, never below zero |
| `{DAYS_LEFT}` | Days until expiry (partial days count up), `∞` with no expiry, `0` after expiry |
| `{EXPIRE_DATE}` | Expiry date `YYYY-MM-DD` (UTC), `∞` with no expiry, `-` while on hold |
| `{JALALI_EXPIRE_DATE}` | Expiry date in the Jalali calendar, same rules |
| `{TIME_LEFT}` | Compact time left such as `2m 5d` or `1h 30m`, `∞`/`0` as above |
| `{STATUS_TEXT}` | `Active`, `Expired`, `Limited`, `Disabled`, or `On hold` |
| `{STATUS_EMOJI}` | ✅ active, ⌛️ expired, 🪫 limited, ❌ disabled, 🔌 on hold |
| `{PROTOCOL}` | Inbound protocol, upper-case (`VLESS`); WireGuard/OpenVPN stay lower-case in profile names |
| `{TRANSPORT}` | Inbound transport upper-case (`WS`), or `TCP` when none is set |

For example, `Germany — {DATA_LEFT} left` shows each user their own remaining traffic. Matching is exact and case-sensitive for the offered names; an unknown or misspelled variable is left literal in the output, so check spelling. A few extra forms also resolve (`{protocol}`, `{transport}`, `{username}`, `{id}`, `{status}`, `{used_traffic}`, `{REMAINING_DATA}`), but prefer the documented fifteen. Unbalanced braces in remark or address are rejected on save. The same variable set is used by [subscription placeholders](../subscription-placeholders/), where `{SERVER_IP}`, `{PROTOCOL}`, and `{TRANSPORT}` have no meaning and stay literal.

## Protocol-specific notes

- **VMess / VLESS / Trojan** — full Routing & TLS, Advanced, and client-settings support. VLESS flow comes from the inbound/user, never from the host; **Encryption (client)** can disable Vision flow in links when set to a non-`none` encryption. Trojan has no encryption field.
- **Shadowsocks** — Routing & TLS appears because Shadowsocks can run over Xray transports with TLS; a plain TCP/UDP Shadowsocks host mainly needs address, port, and **Encryption (client)** matching the server method. With an HTTP header on raw TCP the link becomes an `obfs-local` plugin link using the request host; with TLS, FinalMask, or other transports Rebecca emits a v2rayN-style link instead. UDP-only Shadowsocks cannot mux and only gets UDP masks.
- **Hysteria** — address/port/SNI/ALPN/fingerprint/verify/pin/allow-insecure apply; request host and path do not. Salamander/Gecko and QUIC hop settings are expressed through FinalMask and become `obfs`, `obfs-password`, and `mport` in the `hysteria2://` link. Exactly one certificate pin is supported in the standard link.
- **MASQUE / SSH** — hosts work (address, port, remark, tags, rotation, disabled), but the Routing & TLS, Advanced, and client-settings sections are not shown; SNI/ALPN/fingerprint for MASQUE come from the inbound. SSH links carry the username and address/port.
- **WireGuard / AmneziaWG** — remark is the profile name (WireGuard rules above), **Primary DNS**/**Secondary DNS** apply to WireGuard, and the endpoint is host address + inbound port (the host **Port** field is shown for WireGuard and overrides the endpoint port). Users receive a `wireguard://` link and downloadable profiles; keys and client addresses come from the user/inbound, not the host.
- **OpenVPN** — remark is the profile name; only remark, tags, address (with rotation), and disabled state matter. Port and every override are cleared on save, because the `.ovpn` profile takes port, transport, DNS, and certificates from the inbound. Users receive profile download links, not a share link.
- **L2TP / PPTP / IKEv2 / AnyConnect / SSTP / GRE** — virtual-tunnel inbounds: remark, tags, address with rotation, and disabled state are the host controls, and the override sections are hidden. The **Port** field is hidden for L2TP/PPTP/IKEv2/AnyConnect but shown (and applied) for SSTP/GRE. Connection details and credentials come from the inbound and user. For IKEv2 the host port is never applied even if set through the API.

## How a host becomes subscription links

When a subscription (or the user's link list) is generated, Rebecca takes the user's service, collects that service's hosts, drops disabled hosts and hosts whose inbound no longer exists, applies the service order and then the owning admin's MyHosts rename/reorder/hide choices, and emits links for the remaining hosts in that order. A user with no service receives no host configs. If the inbound listens on several ports (a comma-separated port list) and the host does not override the port, one link per inbound port is emitted for that host.

For each host, the effective client config is merged in this order: inbound values first, then host overrides (address, port, security, SNI, request host, path, ALPN, fingerprint, verify name, pin, allow-insecure, encryption, FinalMask, mux, client settings), then per-user substitution (credentials, remark variables, rotation choice, wildcard). The result is rendered per protocol — `vless://`, `vmess://`, `trojan://`, `ss://`, `hysteria2://`, `wireguard://`, and so on — with the remark as the config name, and then converted to the requested subscription format (raw links, Clash/Mihomo, sing-box, Xray/V2Ray JSON, Outline, profile downloads). Formats that cannot represent a host option either convert it or fail explicitly; they never silently weaken security settings such as pins. Expired, limited, or disabled users may instead receive a [placeholder](../subscription-placeholders/) dummy config, in which case no host data is included at all.

## Ordering, services, and MyHosts

Hosts are not reordered on this page, and there is no drag handle, priority, or weight here. The order users receive is the order of hosts inside their service: in the service editor's **Hosts** tab, drag the handle or use the move buttons, then save the service. Hosts in a service without a saved order fall back to inbound order, then to their original list position. A standard or reseller admin with the MyHosts permission can rename, reorder, or hide hosts for their own users only — see [MyHosts](../myhosts/); sudo/full-access users follow the service order. Disabled hosts are never sent, whatever the order. Deleting a host removes it from services and MyHosts immediately; disabling keeps both intact for when you re-enable it.

Related pages: [Services](../services/) for assigning and ordering hosts, [Nodes](../nodes/) for node addresses (disabling or deleting a node offers to strip its address from active multi-address hosts and warns when it is the only address of an active host), [SSL certificates](../ssl-certificates/) for the certificates behind SNI/pins, [HAProxy](../haproxy/) when a forwarded port fronts the inbound, [Groups](../groups/) for user/admin groups (unrelated to host tags), and [Service inbound auto-assign](../service-auto-inbound/) for the `setservice-*` inbound that must stay hostless.

## Changes affect every subscription

A host change applies to every subscription that uses the host, across all services and admins, on the client's next refresh. Saving one host rewrites that inbound's whole host list, so avoid editing the same inbound's hosts from two sessions at once — the later save wins and can drop the other session's changes. If you may need a host again, disable it instead of deleting it. Before changing an address, SNI, or pin on a busy host, clone it, test the clone in a test service, then swap the service assignment.

{{< callout type="info" >}}
If the Errors page reports that a host's inbound does not exist in the saved Xray configuration, either restore the inbound or change the host to an existing inbound. A **Broken** badge in the list points at the same problem.
{{< /callout >}}

## Option reference

Every host field, its default for a new host, and its effect. "Inherit" means the inbound value is used.

| Field (UI label) | Default | Shown for | Effect |
| --- | --- | --- | --- |
| **Inbound** | First inbound | Always | Binds the host to an inbound; protocol/transport and field visibility follow it |
| **Remark** | Empty (required) | Always | Config name in clients; variables substituted; profile-name rules for WireGuard/OpenVPN |
| **Tags** | None | Always | List filtering only; max 20 × 32 chars, lowercased |
| **Address** | Empty (required) | Always | Client dial address(es); rotation, variables, `*` wildcard, node-address picker |
| **Port** | Empty = inbound port | Except OpenVPN/L2TP/PPTP/IKEv2/AnyConnect | Public/forwarded port override, 1–65535 |
| **Primary DNS** / **Secondary DNS** | `1.1.1.1` / `8.8.8.8` | WireGuard | DNS servers in the WireGuard profile; must be IPs |
| **Selection mode** + **TTL seconds** | **Random**, TTL empty (= 60 s in TTL mode) | Address/SNI/Request Host with 2+ values | Per-generation random choice, or clock-aligned TTL rotation (1–2592000 s) |
| **Security Layer** | **Inbound's default** | VMess/VLESS/Trojan/Shadowsocks/Hysteria | Inherit, force **TLS**, or **None** (behaves as inherit in links) |
| **SNI** | Empty = inherit | Effective TLS/REALITY | Server name sent/verified; rotation, variables, `*` |
| **ALPN** | Empty = inherit | Effective TLS | `h3`/`h2`/`http/1.1`; only single, `h3,h2`, `h2,http/1.1`, `h3,h2,http/1.1` persist |
| **Fingerprint** | Empty = inherit | Effective TLS/REALITY | uTLS fingerprint (`chrome`…`randomized`) |
| **Verify peer certificate by name** | Empty | Effective TLS | Required certificate name, independent of SNI |
| **Certificate fingerprint (SHA-256)** | Empty | Effective TLS | Certificate pin(s), 64 hex chars, comma-separated; **Generate automatically** probes the endpoint |
| **Request Host** / **Authority** / **QUIC security** | Empty = inherit | ws/http/grpc/httpupgrade/xhttp/kcp/quic, raw TCP+HTTP header | HTTP Host/authority value; rotation, variables, `*` |
| **Path** / **Service name** / **mKCP seed** / **QUIC key** | Empty = inherit (placeholder `/`) | Same transports | Transport path/service/seed/key; must start with `/` when set; variables substituted |
| **FinalMask** | None | Capability-dependent (step 5) | TCP/UDP mask layers + QUIC parameters; Xray 26.6.22+; replaces inbound tcp/udp lists, merges quicParams |
| **Encryption (client)** | Empty = inherit | VLESS/VMess/Shadowsocks | Link encryption/security/method; single token, ≤ 8192 chars |
| **Allow Insecure** | Off | Effective TLS | Skips client certificate verification; off does not clear inbound inheritance |
| **Enable MUX** | Off | Mux-capable inbounds | Multiplexing in Xray/V2Ray JSON output |
| **Use random user agent** | Off | Request-host transports | Stored flag for generated User-Agent in exported configs |
| **Use sni as host** | Off | SNI + Request Host visible | Copies effective SNI into request host |
| **Per-host client settings** | `{}` | Stream protocols | Allowlisted client-only JSON (step 6), ≤ 64 KiB |
| Status (**Active**/**Inactive**) | Active | List / row menu / bulk bar | Disabled hosts are never sent; assignments and order are kept |
| **Private note** | Empty | Edit dialog, sudo/full-access | Internal note, ≤ 4000 chars, never sent to clients |

## Troubleshooting

- **The host does not appear in subscriptions.** Check, in order: the host is **Active** (tick **Show inactive hosts** to see it), it is added to the user's service, the user actually belongs to that service, the inbound still exists (no **Broken** badge), the owning admin has not hidden it in MyHosts, and the client refreshed its subscription. A user without a service gets no host configs.
- **The config appears but cannot connect.** Compare address/port with what actually forwards to the inbound; check SNI/ALPN against the endpoint's certificate and negotiated protocol; for Shadowsocks check **Encryption (client)** matches the server method; for FinalMask check the client core is Xray 26.6.22+ and the server side of password masks (Sudoku, Salamander, mKCP legacy) matches.
- **Certificate errors after a renewal.** A pinned **Certificate fingerprint (SHA-256)** or a stale **Verify peer certificate by name** no longer matches; regenerate or clear the pin.
- **Users keep getting different addresses.** That is **Random** rotation working as designed; switch the field to **TTL** for clock-aligned movement, or keep a single value.
- **A field you set disappeared after save.** ALPN combinations outside the stored set, DNS on non-WireGuard hosts, and overrides on OpenVPN hosts are discarded by design; FinalMask layers incompatible with the inbound are dropped when the inbound changes.
- **Saving fails.** Read the first validation error: remark/address required, port range, path must start with `/`, pin format, encryption token rules, DNS must be IPs, TTL range, FinalMask/client-settings JSON limits, and profile-name rules cover almost every rejection.
