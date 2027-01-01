---
title: "Inbounds"
weight: 8
description: "Create the protocol endpoints that listen on the master and nodes — VLESS, VMess, Trojan, Shadowsocks, Hysteria2, MASQUE, WireGuard, OpenVPN and more — with their transports, TLS/REALITY security, and every dialog option."
adminOnly: true
---

An **inbound** is a listening endpoint: one protocol, on one port (or a short list of ports), on the master server and/or on selected [nodes](../nodes/). It owns the server side of a connection — protocol, transport, security layer (TLS, REALITY, or none), keys and certificates, and how user traffic is counted. What the client is *told* to connect to is a separate object, the [host](../hosts/): public address, public port, remark, SNI and per-host overrides. One inbound can have many hosts, and a user only receives an inbound when a host for it sits in the user's [service](../services/).

| Layer | What it decides | Where it is set |
| --- | --- | --- |
| Inbound | Protocol, transport, listen port, security, keys, traffic coefficient | **Inbounds** tab of this page |
| Host | Address, port, remark, and client overrides for that inbound | [Hosts](../hosts/) tab of this page |
| Service | Which hosts a group of users receives, and in which order | [Services](../services/) |
| User | Credentials, quota, expiry, device/IP limits | [Create user](../../users/create-user/) |
| Node / target | Where the inbound actually runs | [Nodes](../nodes/), **Targets** tab of the dialog |

The normal workflow is: create the inbound, check the default host Rebecca made for it (or add your own hosts), add those hosts to a service, and assign users to that service. Changing an inbound afterwards — port, transport, path, SNI, keys — changes every subscription that contains it the next time each client refreshes; nothing is pushed to clients that never refresh.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/hosts">Open Inbounds &amp; Hosts</a></p>

## Before you start

- The **Inbounds & Hosts** page has two tabs and opens on **Inbounds**. Creating, editing, cloning, and deleting inbounds requires a `sudo` admin with the Xray scope, or a `full_access` admin; see [Roles](../roles/).
- The port must be free on every selected target and reachable through that server's firewall. Rebecca checks for port conflicts inside the panel configuration, but it cannot open your cloud firewall for you.
- When an inbound that supports hosts is created and has no host yet, Rebecca automatically creates a default host with remark `Rebecca ({USERNAME}) [{PROTOCOL} - {TRANSPORT}]` and address `{SERVER_IP}`. Edit that host or add your own; you do not have to keep it. The exception is a service inbound (`setservice-<service_id>`), which must stay without hosts — see [Service inbound auto-assign](../service-auto-inbound/).
- Seven protocols never take hosts and never appear in subscriptions: **MTProto**, **WEB**, **HTTP**, **Mixed**, **Tunnel**, **TUN**, and **WireGuard (Xray)**. They are configured entirely on the inbound itself.
- There is **no enable/disable switch** for an inbound. To stop distributing one, disable its hosts; to stop it listening on one server, remove that target; to remove it everywhere, delete it (which also deletes its hosts). See [Disable, delete, and reset usage](#disable-delete-and-reset-usage).

## Step 1: Read the inbound list

{{< panel-shot "inbounds-list" "Step 1: The Inbounds tab with overview, filters, and traffic" >}}

The band at the top summarises the list: total inbounds, the protocol distribution (top four plus **Other**), how many have sniffing enabled, how many run on multiple targets, and total traffic with the current upload/download speed. When filters are active, the totals describe the filtered set.

Controls above the table:

- **Search** matches tag or port.
- **Tag** filter and protocol filter (**All protocols**) narrow the list; **Sort** reorders it.
- **Refresh** reloads the list. Speeds also refresh on their own every few seconds.
- **Add inbound** opens the create dialog. An empty panel shows "No inbounds configured yet."

Each row shows **Tag** (with the listen address underneath when one is set), **Protocol**, **Port**, **Network**, **Security** (`-` means none), **Traffic** (upload/download totals), **Speed**, **Sniffing** (enabled/disabled badge, or `–` when the protocol has no sniffing), organizational **Tags**, and **Targets** (up to three chips plus `+N`). An inbound whose stored configuration no longer validates shows a **Broken** badge with the validation error; a compatibility problem that still runs — for example a plain VLESS/Trojan inbound that current Xray clients refuse on a public address — shows an amber warning instead. Fix broken inbounds before anything else: they do not serve traffic correctly.

Row actions are **Edit**, **Reset usage**, and **Delete**. Selecting rows with the checkboxes enables one bulk action, **Delete**. There is no bulk enable/disable because inbounds have no disabled state.

## Step 2: Create an inbound

{{< panel-shot "inbounds-add-basic" "Step 2: Add inbound — Basic settings for a new VLESS inbound" >}}

1. Click **Add inbound**. The dialog has three tabs: **Form**, **JSON**, and **Targets**. Most work happens in **Form**; the sections shown depend on the protocol you pick.
2. In **Basic settings**, set the **Tag**, **Port**, and **Protocol** (details below). A new dialog starts as VLESS on a random port.
3. Fill the protocol, transport, and security sections that appear for that protocol.
4. Open the **Targets** tab and confirm where the inbound runs: **Default** (the master, which also covers nodes in default mode) and/or individual custom-config nodes. At least one target is required.
5. Click **Create**. The configuration is validated, saved, and synced to the selected targets; a default host is created for host-capable protocols.

{{< panel-shot "inbounds-targets" "Step 2: The Targets tab — Default plus custom-config nodes" >}}

### Basic settings

| Field | Default | Effect |
| --- | --- | --- |
| **Tag** | empty, required | Unique name used by hosts, routing rules, traffic accounting, and service auto-assign. It cannot contain a comma and cannot be changed after creation. Emoji shortcodes are accepted except for SSH, MTProto, WEB, and the virtual-tunnel protocols, which need plain ASCII tags. |
| **Listen address** | empty (placeholder `::`) | Interface address to bind. Empty listens on all interfaces. Set `127.0.0.1` when a reverse proxy or [HAProxy](../haproxy/) on the same server is the only intended entry point. Hidden for TUN, which has no socket. |
| **Tags** | none | Organizational labels for filtering the list. Never sent to clients. |
| **Port** | random 10000–64999, **Random** button re-rolls | Listen port. A warning appears for ports that are commonly blocked by servers/firewalls. VMess, VLESS, Trojan, Shadowsocks, and Hysteria accept several comma-separated ports (`443,8443`); each port becomes its own client link. Fixed for L2TP (1701), IKEv2 (500), GRE (47 — an IP protocol number, not a port), and WEB (443); PPTP must be 1723. TUN has no port. |
| **Protocol** | VLESS | One of the 29 protocols below. Switching protocol applies that protocol's defaults. It cannot be changed after creation — clone or create a new inbound instead. |
| **Inbound usage coefficient** | `1` (0.01–100) | Multiplier applied to this inbound's traffic before it counts against user quota: billed usage = raw traffic × inbound coefficient × node coefficient. Values other than 1 need up-to-date nodes; older nodes cannot identify the inbound and count 1×. |

### The JSON tab

{{< panel-shot "inbounds-json" "The JSON tab mirrors the form payload" >}}

The **JSON** tab shows the generated inbound payload. Editing the form updates the JSON, and editing valid JSON updates the form; invalid JSON blocks saving. Targets, tags, and the note live outside this payload. Use it to inspect exactly what will be stored, or to paste an inbound from another Xray configuration — then re-check every section in the form, because fields Rebecca does not manage may not survive a later form edit for the service protocols (HTTP, Mixed, Tunnel, TUN, WireGuard-Xray), whose settings are rebuilt from known fields.

### Targets

- **Default** is the master configuration. Nodes in default mode run the master configuration, so selecting **Default** also runs the inbound on those nodes.
- Each custom-config node holds its own copy; selecting it writes the inbound into that node's configuration. **Select all custom nodes** appears when custom nodes exist.
- Port uniqueness is checked per target: the same port may be reused on different targets, never twice on one target. The check also reserves TCP 80 for WEB inbounds and the internal Xray tunnel port of virtual-tunnel inbounds that route through Xray.
- Removing a target while editing removes the inbound from that server on save. At least one target must remain.
- Only one **L2TP** inbound and only one **IKEv2** inbound can exist across the master and all custom configs, because both own fixed node-wide UDP ports. The protocol option disappears from the create/clone dialog while one exists.

## Step 3: Edit, clone, and the note

**Edit** opens the same dialog with the stored values. **Tag** and **Protocol** are locked; everything else can change. Saving validates, stores, and re-syncs every affected target, including targets you removed the inbound from. Expect client impact whenever you change port, transport, path/host headers, SNI, security, keys, or credentials: users must refresh their subscription (or re-download a profile) before the new settings work, and old links stop working as soon as the server side changes.

**Clone** (in the edit dialog footer) opens **Clone inbound** with every setting copied, a suggested tag (`name` → `name-1`, `name-2` → `name-3`), and each port incremented by one. Secrets are copied too — rotate passwords, keys, and PSKs on the clone unless sharing them is intentional. Clone is the supported way to "change protocol": clone, switch the protocol in the clone dialog is not possible either, so create the new protocol fresh, move hosts/services over, then delete the old inbound.

The **Note** section at the end of the dialog stores an admin-only note (up to 4,000 characters) with the inbound. Tags and note are saved separately after the inbound itself; if that secondary save fails, the dialog reports it separately and the inbound change still stands.

## Disable, delete, and reset usage

- **Disable:** there is no inbound-level disable. Disabling all of its [hosts](../hosts/) stops it being distributed in subscriptions while the listener keeps running for anyone who already has the link. Removing a target stops it on that server. For hostless protocols (MTProto, WEB, HTTP, Mixed, Tunnel, TUN, WireGuard-Xray) only target removal, deletion, or the server firewall stops traffic.
- **Delete:** row action, edit-dialog footer, or bulk delete, each with a confirmation naming the tag. Deleting removes the inbound from every target configuration, deletes its hosts and their service/MyHosts links, and drops its traffic record. Users lose those configs at their next subscription refresh. This cannot be undone from the dialog; [Recent actions](../recent-actions/) keeps a change history with rollback.
- **Reset usage:** zeroes the inbound's uplink/downlink counters (and any queued unprocessed usage) after confirmation. It does not affect user quota already billed.

## Protocol comparison

Rebecca offers 29 protocols. There is no TUIC inbound; the closest equivalents are Hysteria2 and MASQUE. There is no protocol literally named dokodemo-door — **Tunnel** is that Xray inbound. **Mixed** is the SOCKS/HTTP combined proxy, and **HTTP** is a standalone HTTP proxy inbound (not the HTTP transport).

| Protocol | Kind | Hosts / subscription | User credentials | Best for | Watch out |
| --- | --- | --- | --- | --- | --- |
| VLESS | Xray proxy | Yes | Per-user UUID | Default choice; REALITY, Vision flow, VLESS encryption | Plain VLESS without TLS/REALITY/encryption is refused by current clients on public addresses |
| VMess | Xray proxy | Yes | Per-user UUID | Older clients that lack VLESS | Heavier than VLESS; keep **Disable insecure encryption** on |
| Trojan | Xray proxy | Yes | Per-user password | TLS-shaped traffic, REALITY, fallbacks | Needs TLS/REALITY to look like anything; plain Trojan has the same client refusal as plain VLESS |
| Shadowsocks | Xray proxy | Yes | Shared server password + per-user keys | Simple, fast, wide client support | One shared password per inbound; 2022 chacha method is single-user only |
| Hysteria (Hysteria2) | QUIC proxy | Yes | Per-user password | Lossy/high-latency links, UDP-heavy use | UDP must pass the firewall; always TLS |
| MASQUE | HTTP/3 CONNECT-IP | Yes | Per-user | IP tunnel over HTTP/3 | Needs a recent Xray core on the node; client support is narrower |
| SSH | Forwarding proxy | Yes | Per-user | Networks that allow SSH-shaped traffic | Forwarding only — no shell, no file transfer |
| MTProto | Telegram MTProxy | No | Shared secret | Telegram-only access | No hosts, no per-user quota |
| WEB | Telegram WEB proxy | No | Shared secret | Telegram over a website-shaped endpoint | Needs a dedicated clean node; owns TCP 80 and 443 |
| MasterDNS | DNS tunnel | No | One shared key per inbound | Networks where only DNS works | Port 53, own domain, single node, no per-user usage |
| CottenDNS | DNS tunnel | No | One shared key per inbound | Same, with more tuning | Same as MasterDNS |
| VayDNS | DNS tunnel | No | One shared public key and proxy login | Same, with many tuning options | Same as MasterDNS |
| dnstt | DNS tunnel | No | One shared public key and proxy login | Same; works with many iOS clients | Single domain; same as MasterDNS |
| Slipstream | DNS tunnel | No | One shared proxy login | Same, QUIC based | Unmaintained upstream; needs Ubuntu 22.04 or Debian 12 or newer |
| Soar | DNS tunnel | No | None (public key only) | Same, with an access limit by country | No login at all: anyone with the domain and key can use it |
| OpenVPN | Virtual tunnel | Yes (profile) | Per-user username/password | Maximum device compatibility | Slower; profile files are credentials when credentials are embedded |
| WireGuard | Virtual tunnel | Yes (profile) | Per-user key pair | Fast, modern, battery-friendly full tunnel | UDP only; easily fingerprinted without obfuscation |
| AmneziaWG | Virtual tunnel | Yes (profile) | Per-user key pair | WireGuard where its handshake is blocked | Needs AmneziaWG clients; parameter changes force profile re-download |
| SSTP | Virtual tunnel | Yes | Per-user username/password | Windows built-in client over TLS/443 | Needs a certificate matching the host name |
| GRE | Virtual tunnel | Yes | Inner-address identity | Controlled site-to-site style links | No encryption and no authentication of its own |
| L2TP/IPsec | Virtual tunnel | Yes | Per-user + shared PSK | Built-in clients on old devices | Fixed ports; one inbound total; dated crypto |
| PPTP | Virtual tunnel | Yes | Per-user username/password | Legacy devices only | Obsolete, weak encryption — avoid for real traffic |
| IKEv2 | Virtual tunnel | Yes | Password and/or certificate | Native iOS/macOS/Windows clients, roaming | Fixed UDP 500/4500; one inbound total; certificate SAN must match |
| AnyConnect | Virtual tunnel | Yes | Password and/or certificate | Cisco-compatible clients, rich session controls | Largest option surface; DTLS needs UDP |
| HTTP | Xray service | No | Accounts on the inbound | Local/LAN HTTP proxy for apps | Open-proxy risk if exposed without accounts |
| Mixed | Xray service | No | Accounts on the inbound | SOCKS5 + HTTP on one port for apps | Same open-proxy risk with **Require authentication** off |
| Tunnel | Xray service | No | None (forwarding) | Fixed port forwarding, DNS, internal services | Forwards to whatever you point it at — mind internal addresses |
| TUN | Xray service | No | None (interface) | Capturing the server's own traffic into Xray routing | Routing/DNS changes can cut the node's connectivity |
| WireGuard (Xray) | Xray service | No | Manual peers | Hand-managed WireGuard peers inside Xray | No per-user profiles or quota; peers are manual |

## Xray proxy protocols

VMess, VLESS, Trojan, and Shadowsocks share the **Stream settings** section (transport + security), **Sniffing**, **FinalMask**, and **Sockopt**. Hysteria and MASQUE fix their transport and require TLS. Per-user credentials come from the user records — see [Create user](../../users/create-user/) — except Shadowsocks, which also has a server password on the inbound.

### VLESS

The default and the most capable option. Extra fields:

- **Flow** (Basic settings) — empty, or `xtls-rprx-vision`. Vision splices TLS traffic with minimal copying and is the usual pairing with REALITY or TLS on TCP. It requires TCP with TLS/REALITY and no HTTP header camouflage, or VLESS encryption; other combinations are rejected on save.
- **Fallbacks** — see [Fallbacks](#fallbacks). VLESS and Trojan only.
- **Authentication / VLESS encryption** — an additional encryption layer inside VLESS, independent of TLS/REALITY. **Authentication** offers `X25519, not Post-Quantum` and `ML-KEM-768, Post-Quantum`; picking one generates the **Decryption** (server) and **Encryption** (client) strings. **Encryption mode** is `native` (plain frames), `xorpub` (hides the public key), or `random` (whole stream looks random). **Server ticket lifetime** (for example `600s`, `100-500s`; `0s` disables resumption) and **Client handshake** (`0rtt` reuses tickets for speed, `1rtt` always does the full handshake) trade speed against replay surface. **Server padding** and **Client padding** take dot-joined chance-min-max blocks alternating padding and delay; empty keeps Xray defaults. **XTLS Vision testseed** takes exactly four whole numbers. **Get new keys** rotates the pair, **Clear** removes encryption. Any change here changes the client link: users must refresh subscriptions, and clients without VLESS-encryption support stop connecting. VLESS encryption is also what makes plain (no TLS/REALITY) VLESS acceptable to current clients, and the XDrive transport requires it.

### VMess

The older Xray protocol, kept for client compatibility. One extra switch: **Disable insecure encryption**, on by default — leave it on; turning it off re-enables legacy VMess encryption modes that exist only for very old clients. No fallbacks, no flow, no REALITY (TLS only).

### Trojan

Password-authenticated, designed to sit behind TLS so unauthenticated traffic can be handed to a real website. Supports **Fallbacks** and REALITY. There are no Trojan-specific fields in Basic settings; each user's password is managed with the user.

### Shadowsocks

- **Password** — the shared server password, auto-generated on create. Every user of this inbound shares it as the server key; per-user keys are derived on top for multi-user methods.
- **Encryption method** — default `chacha20-ietf-poly1305`. Also `aes-128-gcm`, `aes-256-gcm`, `chacha20-poly1305`, `xchacha20-poly1305`, `xchacha20-ietf-poly1305`, and the 2022 family `2022-blake3-aes-128-gcm`, `2022-blake3-aes-256-gcm`, `2022-blake3-chacha20-poly1305`. For 2022 methods the password must be a base64 key of the right length (16 bytes for AES-128, 32 for AES-256/ChaCha). `2022-blake3-chacha20-poly1305` does not support multiple users — pick a 2022 AES-GCM method for a shared inbound.
- **Allowed networks** — `tcp,udp` (default), `tcp`, or `udp`. UDP relay is what carries DNS and QUIC through Shadowsocks; sniffing of QUIC destinations is only offered when UDP is allowed.
- **IV check** — off by default; rejects reused IVs/salts, which hardens replay resistance but can break clients that retry with the same salt.

Shadowsocks can run over the stream transports and TLS, but the common deployment is plain TCP+UDP on its own port.

### Hysteria (Hysteria2)

QUIC-based, built for lossy and high-latency paths; congestion control keeps throughput up where TCP backs off. The dialog states it plainly: "Hysteria2 always uses the Hysteria transport with TLS." The **Certificates** section therefore always applies, ALPN defaults to `h3`, and several comma-separated ports are allowed. UDP must reach the server — check the firewall first when it "does not connect".

- **Hysteria version** — `2`. **UDP idle timeout** — `60` seconds.
- **Enable masquerade** — off by default. When on, unauthenticated HTTP/3 requests get a cover response: **Masquerade type** `default (404 page)`, `proxy (reverse proxy)` (**Proxy URL**, **Rewrite host**, **xForwarded** adds `X-Forwarded-For/Host/Proto`, **Insecure upstream** skips upstream TLS verification), `file (serve directory)` (**File directory**), or `string (fixed body)` (**Response content**), plus **Status code** and **Masquerade headers** name/value rows.
- **UDP Masks** — Salamander obfuscation. A new Hysteria inbound starts with one mask; **Add mask** adds more, deleting all of them emits no mask. Each mask has **Type** `Salamander (Hysteria2)`, **Mode** `Salamander` or `Gecko experimental`, a generated **Password** (required), and **Packet size** (Gecko only, a range such as `512-1200`). Clients must present the same obfuscation password; it travels in the subscription link.
- **QUIC Params** — off by default; enabling exposes **Congestion** (`bbr` default; also `reno`, `cubic`, `brutal`, `force-brutal`), **BBR Profile**, **Brutal Up** / **Brutal Down** bandwidth hints (for example `60 mbps`), **Debug**, **UDP Hop** with **Hop ports** (`20000-50000`) and **Hop interval** (`5-10`) for port hopping, **Max idle timeout** (`30`), **Keep alive period** (`10`), **Max incoming streams** (`1024`), stream/connection receive windows, **Disable path MTU discovery**, and raw toggles for loss compensation, Chrome parroting, GSO, and stateless reset. Leave these alone unless you are tuning a measured problem; brutal modes in particular can crowd out other traffic on the link.
- Sniffing is supported, including QUIC destinations. Hysteria inbounds need a current Xray core on the node; older cores preserve the settings but cannot serve them.

### MASQUE

An IP tunnel over HTTP/3 CONNECT-IP: the client gets addresses from a pool and sends raw IP packets inside HTTP/3. "MASQUE always uses its own transport secured by TLS"; ALPN defaults to `h3,h2`.

- **URL path** — default `/.well-known/masque/ip/*/*/`.
- **MTU** — empty (placeholder `1400`); when set, 1280–65535.
- **Tunnel address pool** — one IPv4 and/or one IPv6 prefix, default `10.14.0.1/24` and `fd14::1/64`.

MASQUE needs a recent Xray core on every target node; on an older core the inbound is left out of that node's runtime configuration with a warning rather than failing the whole config. Client support is much narrower than VLESS/Hysteria — confirm your users' apps speak MASQUE before offering it as the only option.

## Transports (Stream settings)

VMess, VLESS, Trojan, and Shadowsocks choose a transport in **Stream settings**; the fields below it change with the choice. New inbounds offer TCP, WebSocket, gRPC, mKCP, HTTPUpgrade, and XHTTP. Older or imported inbounds may also show QUIC, HTTP (h2), SplitHTTP, or XDrive — those stay editable but are not offered for new inbounds, and current Xray cores have removed the HTTP/H2/H3 and QUIC transports, so migrate them (HTTP to XHTTP `stream-one`) instead of building on them.

| Transport | Shape | Use when | Limits |
| --- | --- | --- | --- |
| TCP (`tcp`, alias `raw`) | Plain stream, optional HTTP header camouflage | Default; REALITY/Vision; lowest overhead | Easiest to fingerprint without TLS/REALITY |
| WebSocket (`ws`) | HTTP upgrade, then frames | Behind CDNs/reverse proxies that speak WS | Deprecated in Xray — the dialog warns to migrate to XHTTP; extra framing overhead |
| gRPC (`grpc`, alias `gun`) | HTTP/2 streams | CDN/proxy paths that allow gRPC; REALITY possible | Needs HTTP/2 end to end; more overhead than TCP |
| mKCP (`kcp`) | UDP with FEC-style retransmission | Very lossy UDP paths | No TLS/REALITY; bandwidth-hungry; legacy header/seed options |
| HTTPUpgrade (`httpupgrade`) | HTTP upgrade to a raw stream | Simple proxy/CDN traversal without WS framing | Fewer client options than XHTTP |
| XHTTP (`xhttp`) | HTTP requests/streams, H2 or H3 | Current recommended HTTP-shaped transport; CDN-friendly | Most options to get wrong; mode must match the path (CDN vs direct) |

### TCP

- **TCP header type** — `none` (default) or `http`. With `http`, **HTTP host list** (default empty) and **HTTP path** (default `/`) shape a fake HTTP request header. Header camouflage is incompatible with the Vision flow.

### WebSocket

The dialog shows a deprecation warning: Xray recommends migrating WS to XHTTP H2/H3; use XHTTP for new inbounds.

- **WebSocket path** — default `/`, must start with `/`. **WebSocket host header** — default empty; set when a CDN routes by Host.
- **Heartbeat period (seconds)** — empty/`0` disables.
- **Accept proxy protocol** — off; enable only when the immediate upstream (HAProxy/nginx) sends PROXY protocol, so the real client IP survives.
- **Custom headers** — name/value rows added to the upgrade request.

### gRPC

- **Service name** — default empty; must not contain `/`. This is the path-like identifier CDNs and proxies route on.
- **Authority** — default empty; the HTTP/2 `:authority` value.
- **Multi mode**, **Permit without stream** — off by default; multi mode multiplexes more aggressively and needs client support.
- **Idle timeout (seconds)**, **Health-check timeout (seconds)**, **Initial window size**, **User-Agent** — empty keeps Xray defaults.

### mKCP

Legacy-flavoured UDP transport. **mKCP header type (legacy)** (default `none`) and **mKCP seed (legacy)** (empty, with a generate button) reproduce old camouflage; current cores translate them to FinalMask form. Numeric tuning — **MTU** (placeholder `1350`), **TTI (ms)** (`50`), **Uplink capacity (MB/s)** (`5`), **Downlink capacity (MB/s)** (`20`), **Congestion window multiplier** (`1`), **Maximum sending window**, **Read buffer (MB, legacy)**, **Write buffer (MB, legacy)**, **Congestion control (legacy)** — defaults to empty/off, which keeps Xray defaults. Capacities are promises about the link; overstating them wastes bandwidth, understating them caps speed.

### HTTPUpgrade

- **HTTP upgrade path** — default `/`, must start with `/`. **HTTP upgrade host** — default empty.
- **Accept proxy protocol** — off by default, same rule as WebSocket.
- **Headers** — name/value rows; the form starts with one blank row.

### XHTTP

{{< panel-shot "inbounds-xhttp" "XHTTP stream settings with obfuscation and separate download path" >}}

- **Host** — empty; **Path** — empty (placeholder `/`), must start with `/` when set. **Custom headers** — name/value rows; pasting several `Name: value` lines fills multiple rows.
- **Mode** — empty/Default, or `auto`, `packet-up`, `stream-up`, `stream-one`. `packet-up` sends uploads as separate requests (CDN-friendly), `stream-up` keeps one upload stream, `stream-one` is a single bidirectional stream (direct connections, replaces the old HTTP transport), `auto` lets the client decide. The mode must match what the path between client and server actually supports.
- **Padding bytes** — empty (placeholder `100-1000`); a number or range controlling response padding.
- **Session and XMUX** — **Session ID table** and **Session ID length** control how session IDs are generated; together they must allow at least 2^31 distinct IDs or saving is rejected. XMUX fields (**Max concurrency**, **Max connections**, **Max reuse times**, **Max request times**, **Max reusable seconds**, **Keep-alive period**) cap connection reuse; empty keeps defaults.
- Upload shaping — **Max buffered upload**, **Max upload size (bytes)**, **Min interval between uploads (ms)**, **Stream-up server seconds**; empty keeps defaults.
- **noGRPCHeader** — off; stops disguising stream uploads with a gRPC content type. **h2Params (JSON)** — raw HTTP/2 parameters. **Disable SSE header** — off.
- **XHTTP Appearance & Obfuscation Options** — **Enable Padding Obfuscation** (off) plus **Padding Key**, **Padding Header**, **Padding Placement** (`queryInHeader`, `query`, `header`, `cookie`), **Padding Method** (`repeat-x`, `tokenish`); **Uplink HTTP Method** (placeholder `POST`; `GET` requires `packet-up`); **Session Placement**/**Session Key**, **Sequence Placement**/**Sequence Key** (`path`, `query`, `header`, `cookie`); **Uplink Data Placement** (`auto`, `body`, `header`, `cookie` — header/cookie require `packet-up`), **Uplink Data Key**, **Uplink Chunk Size**; **Server Max Header Bytes**. These change what the traffic looks like on the wire; client and server must agree, which the subscription link carries — users must refresh after changes.
- **Separate download path** — off by default. Clients upload through this inbound and download through another address that forwards to the same inbound port; the download endpoint is written into subscription links. It cannot combine with `stream-one`. Fields: **Download address** (required), **Download port** (default `443`), **Security** (`TLS` default, `Reality`, `None`), a **Copy padding, session and sequence settings from upload** button, **Headers (one per line)**, and grouped XHTTP, padding/session/sequence, XMUX, TLS/Reality, and sockopt settings for the download side. An empty download path inherits the upload path.

### Legacy transports

- **SplitHTTP** (`splithttp`) — **Split HTTP path** (default `/`) and **Split HTTP host**; the predecessor of XHTTP. Migrate to XHTTP.
- **QUIC** (`quic`) — **QUIC security**, **QUIC key** (generate button), **QUIC header type** (default `none`). Removed from current Xray cores.
- **HTTP** (`http`/`h2`/`h3`) — path/host fields only. Removed from current cores; use XHTTP `stream-one`.
- **XDrive** (`xdrive`) — stores traffic segments in cloud storage (`google-drive`, `s3`, `template`, or `local` service, with folder, secrets, segment/flush/poll tuning, and S3 endpoint/region/bucket options). It works only with VLESS plus VLESS encryption, and Rebecca does not build subscription links for it, so it is a manually-configured client setup, not a user-facing product.

## Security: None, TLS, REALITY

The **Security** selector offers `None`, `TLS`, and `Reality`, subject to protocol and transport: TLS is available to VMess/VLESS/Trojan/Shadowsocks/Hysteria/MASQUE on TCP, WS, gRPC, HTTPUpgrade, XHTTP (and legacy SplitHTTP/Hysteria/MASQUE transports); REALITY only to VLESS and Trojan on TCP, gRPC, and XHTTP. Hysteria and MASQUE always use TLS. Default is `None`, except Hysteria/MASQUE.

- **None** — no transport encryption. Only sensible inside another protected layer (a tunnel, a private network, VLESS encryption) or for protocols that encrypt themselves (Shadowsocks, VMess). Current Xray clients refuse plain VLESS/Trojan links to public addresses; the list shows a warning for such inbounds.
- **TLS** — real certificates, real SNI. Best when you own a domain and can put a CDN or reverse proxy in front.
- **REALITY** — borrows the TLS handshake of a real site; no certificate of your own, no domain required. Best for direct connections where owning a domain is a liability. It does not work through most CDNs.

### TLS options

{{< panel-shot "inbounds-tls-certificates" "TLS settings and the Certificates section" >}}

| Field | Default | Effect |
| --- | --- | --- |
| **Server name (SNI)** | empty | Name clients send and verify. Must be covered by the certificate actually served. |
| **Min version** / **Max version** | `1.2` / `1.3` | TLS version bounds (1.0–1.3 offered; keep 1.2+ unless a legacy client forces lower). |
| **Cipher suites** | empty | Restrict to selected ECDHE suites; empty keeps Xray defaults. |
| **uTLS fingerprint** | `chrome` (empty for Hysteria) | ClientHello shape clients imitate (chrome, firefox, safari, ios, android, edge, and others). |
| **ALPN** | `h2,http/1.1` (`h3` Hysteria, `h3,h2` MASQUE) | Protocols offered in the handshake; must match the transport (XHTTP over H3 needs `h3`). |
| **Allow insecure** | off | Tells clients to skip certificate verification. Leave off; fix the certificate instead. Current cores require pinning or peer-name verification in its place. |
| **Reject unknown SNI** | off | Drops handshakes whose SNI is not configured, instead of serving the default certificate. |
| **Disable system root** | off | Clients do not trust the OS root store for this connection. |
| **Session resumption** | off | Allows TLS session tickets/resumption. |
| **Verify peer cert by name** | empty | Name clients verify the certificate against when it differs from SNI. |
| **TLS curve preferences** | empty, one per line | Key-exchange groups, for example `X25519MLKEM768`, `X25519`. |
| **Certificate fingerprint (SHA-256)** | empty | Pins the server certificate in client links. Fill it from the configured certificate or fetch it from the remote server named by SNI with the buttons beside the field. Rotating the certificate without updating the pin breaks every client. |
| **ECH key** / **ECH config** | empty | Encrypted Client Hello material; **Get new ECH cert** generates a pair for the SNI, **Clear** removes it. Clients need the config half, which travels in the link. |

Raw TLS fields also exist for completeness: `masterKeyLog` (writes TLS session keys to a file for debugging — anyone with that file can decrypt captured traffic, so leave it empty in production), `useSystemCA`, and `echSockopt` (JSON).

#### Certificates

The **Certificates** subsection starts with one certificate; **Add certificate** adds more (for example RSA + ECDSA, or several names), and each can be deleted. Per certificate:

- **Certificate source** — **Path** (default) or **Content**.
- **Existing certificate** — pick from the panel certificate store by domain/path instead of typing; see [SSL certificates](../ssl-certificates/).
- Path mode: **Certificate file** and **Key file** on the server. The paths are checked at save time — a missing or empty file rejects the save instead of crashing the node later — and the contents are inlined when the runtime config is pushed to nodes.
- Content mode: **Certificate** and **Key** PEM text, with a **Generate self-signed certificate** button. Self-signed only works for clients that pin the fingerprint or skip verification; prefer a real certificate.
- **Usage option** — `encipherment` (default, serve TLS), `verify`, or `issue`.
- **OCSP stapling interval (seconds)** — empty/`0` disables stapling refresh.
- **One time loading** — off; load the files once instead of watching them.
- **Build chain** — off; assemble the chain from the provided material.

An expired or mismatched certificate/key pair is reported as a broken inbound in the list and by [Diagnostics](../diagnostics/).

### REALITY options

{{< panel-shot "inbounds-reality" "VLESS with REALITY: target, server names, keys, and short IDs" >}}

| Field | Default | Effect |
| --- | --- | --- |
| **Target** | empty, required | The real site whose handshake is borrowed, as `host:port` (for example `example.com:443`), no scheme or path. The randomize button picks a known-good target with matching server names. Pick a target that is reachable from the node, supports TLS 1.3 + HTTP/2, and is not itself blocked for your users. |
| **Reality server names** | empty, required | Comma-separated SNI values clients may send; must match names the target's certificate covers. No scheme, path, or port. |
| **Reality private key** | empty, required | Server key; **Generate key pair** creates the pair, **Clear** wipes it. The **Reality public key** is what clients receive; it is derived from the private key when left empty. Rotating keys invalidates existing links until refresh. |
| **Reality short IDs** | required | Comma-separated even-length hex strings, 2–16 characters. **Generate short ID** adds one; randomize creates a spread of lengths. Clients present one of these to be recognised. |
| **SpiderX** | `/` | Path clients use when probing; randomize button available. |
| **uTLS fingerprint** | `chrome` | ClientHello shape, as with TLS. |
| **Show** | off | Verbose REALITY debug logging. |
| **Xver** | `0` | PROXY-protocol version expected from a fronting proxy; `0` when clients connect directly. |
| **Max time diff (ms)** | `0` | Allowed client clock skew; `0` disables the check. |
| **Min client ver** / **Max client ver** | empty | Restrict accepted Xray client versions. |
| Fallback rate limits | empty | **Upload/Download after bytes**, **bytes/sec**, and **burst bytes/sec** throttle traffic forwarded to the target after failed authentication. |
| **ML-DSA-65 seed** / **ML-DSA-65 verify** | empty | Post-quantum signature material; **Get new seed** / **Clear**. Clients need the verify half from the link. |

Unauthenticated connections are forwarded to the target, so the port behaves like the borrowed site to a prober. That only holds while the target stays up and reachable from the node.

## Fallbacks

Shown for VLESS and Trojan. A fallback hands connections that fail authentication (or match a path/ALPN) to another local service — classically a real website on the same port, so the port serves a plausible site to anyone without credentials. **Add fallback** creates an entry with **Destination** (`host:port`, a bare port, or a socket path), **Path**, **Type** (for example `none` or `http`), **ALPN**, and **Xver** (PROXY-protocol version to prepend). Order matters: the first matching fallback wins. The destination must actually be listening; Rebecca does not start it for you.

## Sniffing

Shown for VMess, VLESS, Trojan, Shadowsocks, Hysteria, MASQUE, HTTP, Mixed, Tunnel, TUN, and WireGuard-Xray. The section hints "It is recommended to keep the default": **Sniffing** on, with **Protocols to sniff** HTTP and TLS checked. Sniffing peeks at the first bytes to recover the real destination domain/protocol, which [routing rules](../xray-core/) then match on — without it, rules see only IP addresses.

- **Protocols to sniff** — HTTP, TLS, QUIC (only when the protocol carries UDP), FakeDNS.
- **Excluded IP rules** / **Excluded domain rules** — destinations never sniffed, one rule per line (for example `geoip:private`, `geosite:private`).
- **Route only** — use the sniffed domain for routing decisions but still dial the original IP.
- **Metadata only** — sniff only protocol metadata, not the destination.

Turn sniffing off only when it demonstrably breaks a client or when routing must never see domains; most "routing rule does not match" reports are sniffing being off or the protocol not being checked.

## FinalMask

FinalMask layers reshape traffic below the transport: fragmenting TLS handshakes, adding noise, hopping UDP ports, and similar. The editor appears for VMess, VLESS, Trojan, and Shadowsocks (Hysteria has its own UDP masks instead) and offers TCP masks, UDP masks, or both, depending on transport — TCP/WS/gRPC/HTTPUpgrade take TCP masks, mKCP takes UDP masks, XHTTP takes TCP masks, or UDP/QUIC masks when TLS ALPN is exactly `h3`; Shadowsocks adds UDP masks when UDP relay is on. Layers run in list order; **Move up/down** reorders, and order changes the result.

TCP mask types: **Custom header**, **Fragment** (split lengths/delays, packet count, maximum split), **Sudoku** (custom tables, ASCII mode, padding), **Source IP filter** (allowed/blocked source IPs), **XMC (Minecraft)** (hostname/password/profiles). UDP mask types: **Custom header**, **mKCP legacy**, **Noise** (packet type/mode/bytes/chunks, delay), **Salamander**, **Sudoku**, **XDNS** (domains/resolvers), **XICMP**, **Realm** (URL, STUN servers, addresses, TLS settings), **Source IP filter**, **UDP port hopping** (ports, interval, mode, remote IPs, port mapping).

FinalMask needs a current Xray core on the node and a client that supports the same masks; the settings travel in the subscription link. It is separate from [host-level FinalMask and Mux](../hosts/) — set masks in one place, not both, unless you know how they compose. Start with no masks; add one layer at a time and test with a real client.

## Sockopt

Socket-level tuning for stream inbounds. **Enable sockopt** is off by default; the two real-client-IP presets are always visible:

- **Cloudflare** — enables sockopt, trusts the `CF-Connecting-IP` forwarded header, and disables Accept Proxy Protocol. Use when Cloudflare (or a similar CDN) is in front and per-IP limits/logs must see the visitor, not the CDN.
- **PROXY protocol** — enables sockopt and **Accept proxy protocol**, and clears trusted headers. Use behind HAProxy/nginx sending PROXY protocol. Never enable Accept Proxy Protocol on a port clients can reach directly: anyone could then forge their source IP.

Fields (empty/off keeps defaults): **Route mark**, **TCP keep-alive interval**, **TCP keep-alive idle**, **TCP max segment**, **TCP user timeout**, **TCP window clamp**, **Dialer proxy** (tag of an outbound to dial through), **Interface name** (bind egress to an interface), **Trusted forwarded IP headers** (one per line), **Domain strategy** (`AsIs`, `UseIP`, `UseIPv6v4`, `UseIPv6`, `UseIPv4v6`, `UseIPv4`, and `Force…` variants), **TCP congestion** (`bbr`, `cubic`, `reno`), **TProxy** (`off`, `redirect`, `tproxy`), and switches **Accept proxy protocol**, **TCP fast open**, **Multipath TCP**, **Penetrate**, **IPv6 only**. Raw extras include custom sockopt JSON, address/port strategy, and Happy Eyeballs tuning. Wrong values here break connectivity in ways that look like protocol failures — change one at a time.

## Auxiliary protocols: SSH, MTProto, WEB

These three have no Stream settings and no sniffing, and need ASCII tags. Only SSH takes hosts.

### SSH

A forwarding-only SSH proxy: users authenticate with their Rebecca credentials and open forwarded TCP connections. It does not create OS users and rejects shell, command execution, file transfer, reverse forwarding, and private-network destinations. Useful where SSH-shaped traffic passes but proxy protocols do not; throughput and client support are weaker than VLESS/Hysteria.

- **Concurrent sessions per user** — default `0` (no extra cap beyond the user's own limits; range 0–64).
- **Idle timeout (seconds)** — default `300` (`0` or 30–86400).

### MTProto (Telegram MTProxy)

Configured entirely on the inbound; it uses neither hosts nor Rebecca users, so there is no per-user quota or expiry — anyone with the secret can use it until you rotate the secret.

- **Public hostname or IP** — required; what Telegram clients dial.
- **Proxy secret** — generated 32 hex characters, with a generate button. Rotating it disconnects everyone using the old link.
- **Sponsor channel tag (optional)** — empty, or exactly 32 hex characters from Telegram's proxy bot.
- **FakeTLS domain** — default `www.google.com`; the domain the FakeTLS mode imitates.
- **Unique IP limit (0 = unlimited)** — 0–64. **Connections per proxy (0 = unlimited)** — up to 1,000,000.
- **Connection modes** — **Classic**, **Secure (dd)**, **FakeTLS (ee)**, all on by default; at least one must stay on. FakeTLS needs the public hostname to be a real DNS name.

### WEB (Telegram WEB proxy)

A website-shaped Telegram proxy. It needs a clean, dedicated Ubuntu/Debian x86_64 node: Rebecca installs a pinned proxy stack there and the inbound owns TCP 80 and 443 on that node, so do not combine it with other services on those ports. The port field is fixed at 443 and port 80 is reserved alongside it. No hosts, no Rebecca users.

- **Proxy hostname** — required public DNS name; DNS must point at the node so the ACME certificate can be issued.
- **ACME contact email** — required valid email for the certificate account.
- **Proxy secret** — generated 32 hex characters.
- **Fallback website upstream (optional)** — empty serves a generated website to ordinary visitors; or a loopback HTTP URL with port, for example `http://127.0.0.1:3000`, to front your own site.

## DNS tunnel protocols

MasterDNS, CottenDNS, VayDNS, dnstt, Slipstream and Soar carry traffic inside DNS queries, for networks where only DNS still works. They have no Stream settings and no sniffing, need ASCII tags, and always use **port 53** of the node's main address.

- **Inbound only.** They take no hosts, no subscription entry and no Rebecca users, and usage per user is not recorded. The connection details (domain and key or public key) are the same for everyone who uses the inbound, so keep them private.
- **One node only.** Add each inbound to a single node; the default configuration is not allowed. The node must run Rebecca Node 1.11.0 or newer.
- **Several tunnels on one node** are allowed. They share port 53 and the node tells them apart by domain, so each needs its own delegated domain (nested ones such as `t.example.com` and `a.t.example.com` also work; the same domain twice is rejected). Only one tunnel per node can set a fallback.
- **The server resolver keeps working.** DNS queries that are not for a tunnel domain and come from the server itself or a private network go to `systemd-resolved`; queries from the internet for other names are refused. Removing the inbounds restores the previous state.
- **DNS records.** Delegate the domain to the node: an `NS` record for the tunnel domain pointing at a name such as `ns.example.com`, and an `A` record for that name pointing at the node's IP. Port 53 UDP and TCP must be reachable.
- **Client links.** The form shows ready links to copy, built from the values in the form, so save the inbound before sharing them: `masterdns://`, `cottendns://` and `soar://` for WhiteDNS, `slipnet://` for SlipNet (dnstt, NoizDNS, VayDNS, Slipstream) and `unbar://` for Unbar (Soar).

| Protocol | Clients | Behind the tunnel | Notes |
| --- | --- | --- | --- |
| MasterDNS | WhiteDNS, MasterDnsVPN | Built-in SOCKS5, a fixed TCP address, or your own SOCKS5 proxy | Key in hex; encryption method XOR, ChaCha20 or AES-128/192/256-GCM; up to 255 sessions |
| CottenDNS | WhiteDNS, CottenDNS client | Same as MasterDNS | Adds advertised domains, zone nameservers, download error correction and DNS over TCP; up to 65,535 sessions |
| VayDNS | vaydns-client, SlipNet | Built-in SOCKS5 with a login, or a custom `host:port` | Public key; many tuning options; DNS over TCP; fallback address for non-DNS packets |
| dnstt | dnstt-client, SlipNet, NoizDNS, NPV Tunnel, HTTP Injector, AnyBridge | Same as VayDNS | Single domain; public key; MTU |
| Slipstream | SlipNet | Same as VayDNS | Rust, QUIC based, no longer maintained by its author; needs Ubuntu 22.04 or Debian 12 or newer on the node; optional TLS certificate |
| Soar | WhiteDNS, Unbar | The node connects to the destination itself | No login: anyone with the domain and public key can use it. Public addresses only, on the allowed ports |

Every option has its own field with an info icon. Common ones:

- **Tunnel domain** — the delegated domain; several domains separated by commas where the protocol allows it.
- **Proxy behind the tunnel** — the **Method** decides what the tunnel connects to, and the node sets it up for you:
  - **Built-in SOCKS5 with users** (dnstt, VayDNS, Slipstream) — the node runs a SOCKS5 proxy with the users you list. MasterDNS and CottenDNS use the proxy of the core itself, without users.
  - **SSH** — the node creates restricted system users (no shell, forwarding only), adds a `Match Group` block to `sshd_config`, validates it with `sshd -t` and reloads SSH; it reverts the file if SSH rejects it. These users can only sign in from the node itself, so they work through the tunnel and not over the public SSH port. OpenSSH must be installed on the node. Removing the inbound removes the users and the block. Client links use the SlipNet `…_ssh` profiles.
  - **Local Xray inbound** — pick a SOCKS or Mixed inbound on the same node. Tunnel traffic goes into it, so Xray routing and outbounds apply, and users log in with that inbound's accounts.
  - **Custom address** — `host:port` as seen from the node, for example `127.0.0.1:22` or your own proxy. MasterDNS and CottenDNS keep their TCP and external SOCKS5 options here.
  - **Users** — one username and password per line; each user gets their own client link. Usage per user is not recorded.
- **Keys** — a generate button creates a new key pair; old client configs stop working after that. For Soar the key pair is created by the panel.
- **Soar options** — allowed destination ports (`80,443` by default or `any`), maximum sessions, memory limit, DNS over TCP, debug log, and **Who may connect**: everyone, only resolvers in Iran, or Iran plus well-known public resolvers. The node downloads the address lists from RIPEstat, Google and Cloudflare, refreshes them daily, and allows everyone until the first download succeeds.
- **Extra server options** (MasterDNS, CottenDNS, VayDNS) — one `KEY = value` per line for settings that have no field; keys that have their own field are rejected.

## Virtual-tunnel protocols

OpenVPN, WireGuard, AmneziaWG, SSTP, GRE, L2TP, PPTP, IKEv2, and AnyConnect run as real tunnel services on the node and hand each user an address from an IPv4 pool. They have no Stream settings and no sniffing; hosts carry the public address clients dial, and profiles/credentials are generated per user. Common fields:

- **IPv4 pool CIDR** — the client address range; each user keeps a stable address from it. Pools of different inbounds on one node must not overlap.
- **DNS servers** — pushed to clients, default `1.1.1.1` and `8.8.8.8` where the protocol supports it.
- **Route through Xray** — on by default: tunnel traffic enters Xray routing/outbounds (so [routing rules](../xray-core/), chained outbounds, and accounting apply). Off means direct NAT egress from the node — faster and simpler, but routing rules no longer see the traffic. When on, an internal **Tunnel port** (Xray tunnel/TProxy port) is used; it must differ from the public port and be unique on the target.
- **Enable accounting** — on by default; records usage into the Rebecca quota pipeline. Turning it off makes the tunnel free for users.
- **Redirect gateway** — on where offered; sends all client traffic through the tunnel instead of only routed networks.

Device/IP limits from the user record are enforced on the node for these protocols.

### OpenVPN

{{< panel-shot "inbounds-openvpn" "OpenVPN transport, certificates, and profile options" >}}

The compatibility option: clients exist for everything, at the cost of speed.

- **Transport** — `udp` (default) or `tcp`; use TCP only when UDP is blocked.
- **Tunnel port** — internal Xray port, placeholder `41940`; auto-assigned when left to the dialog.
- **IPv4 pool CIDR** — default `10.66.0.0/16`. **DNS servers** — `1.1.1.1`, `8.8.8.8`.
- **Cipher** — default `AES-256-GCM`. **Auth digest** — default `SHA256`.
- **Require DCO** — off; when on, the node must support kernel Data Channel Offload or the inbound is rejected, and data ciphers are forced to `AES-256-GCM:AES-128-GCM:CHACHA20-POLY1305`.
- **Management port** — empty (placeholder `7505`).
- Certificates: **CA certificate**, **Server certificate**, and **Server key** are required; **Generate self-signed certs** creates a set. Optional **DH parameters**, **tls-crypt** static key, and **tls-auth** static HMAC key harden the control channel; clients receive what they need in the profile.
- Profile switches: **Embed CA in profile** (on), **Disable external certificate prompt** (on), **Do not cache password** (on), **Embed user credentials** (on — username/password inside the `.ovpn` file, so the file itself becomes a credential; turn off if profiles are shared through untrusted channels), **Ignore pushed routes** (off), **Block outside DNS** (off; Windows DNS-leak reduction).
- **Extra client config** — extra directives appended to generated profiles. Only put valid OpenVPN client options here; anything else breaks imports, and options that run local commands are the importing user's risk — treat this field as code you ship to every user.

Host remarks for OpenVPN become profile names and may contain letters, numbers, dots, underscores, and hyphens; see [Hosts](../hosts/).

### WireGuard

{{< panel-shot "inbounds-wireguard" "Native WireGuard inbound with generated key pair" >}}

Fast, quiet, and the usual full-tunnel default where UDP passes.

- **Tunnel port** — internal, placeholder `51821`. **IPv4 pool CIDR** — `10.69.0.0/16`. **Server address** — `10.69.0.1/16`, inside the pool.
- **MTU** — `1420` (576–1500); lower it when users sit behind PPPoE or nested tunnels and large packets stall.
- **Persistent keepalive** — `25` seconds (0–3600); keeps NAT mappings open, `0` disables.
- **Generate key pair** fills **Private key** (required, 32-byte base64); **Public key** is shown read-only for reference. Rotating the server key invalidates every downloaded profile.
- DNS is set on the host (Primary/Secondary DNS are required for WireGuard hosts), not on the inbound. Host remarks become profile names: letters, numbers, and underscores, at most 15 characters.

### AmneziaWG

WireGuard with an obfuscated handshake for networks that recognise and block WireGuard. Same fields as WireGuard (public port default `51820`, pool `10.73.0.0/16`, server `10.73.0.1/16`), plus obfuscation parameters that must match on client and server — they travel in the generated profile, and users must re-download profiles after any change. Every target node must run a Rebecca node version that supports the parameter set you use.

- Classic parameters: `Jc=4`, `Jmin=8`, `Jmax=80` (junk packets before the handshake; `Jmax` must be at least `Jmin`), `S1=77`, `S2=90` (handshake padding), `H1`–`H4` header values (a number or low-high range). **Generate AmneziaWG 3.1 parameters** fills a coherent set.
- Extra parameters, empty/off by default: `S3` (cookie-reply padding), `S4` (per-packet padding — lower the MTU if you raise it), `I1`–`I5` signature packets sent before the handshake (tags such as `<r 128>`, `<b 0x..>`, `<t>`), `HeaderProtectionKey` (32-byte base64; needs `S1`–`S4` of at least 12), `ContentPaddingAddition`, `RekeyAfterTime`, `RekeyTimeout`, `RejectAfterTime`, `KeepaliveTimeout`, `MaxHandshakeAttempts`, **RandomTrailers**, **DisableCookies** (harder to fingerprint, but removes handshake flood protection).
- Compatibility: leave the extras empty for classic AmneziaWG clients. `S3`/`S4`/`I1`–`I5` need AmneziaWG 2.0 clients; `HeaderProtectionKey` and later options need 3.x clients.

### SSTP

Microsoft's TLS tunnel; the built-in Windows client speaks it natively, which makes it a good 443-shaped fallback for Windows users. Public port defaults to 443.

- **Client IPv4 pool** — `10.72.0.0/16`. **Xray tunnel port** — `41945` when routing through Xray. **MTU** — `1400` (576–1500). **DNS servers** — `1.1.1.1`, `8.8.8.8`.
- **Server certificate (PEM)** and **Server private key (PEM)** — required. The certificate must match the host name clients dial, or Windows refuses the connection.

### GRE

A bare IP tunnel with no encryption and no authentication of its own: Rebecca identifies users by their assigned inner address and limits distinct public client IPs, but anyone who can send GRE (IP protocol 47) to the node can try to use it. Use firewall allow-lists where possible, and only on controlled networks — never as a public product.

- Port field is fixed at `47` (the IP protocol number). **Inner IPv4 pool** — `10.74.0.0/16`. **Xray tunnel port** — `41946`. **Public local IPv4 (optional)** — empty. **MTU** — `1476`. **TTL** — `64`. No DNS field.

### L2TP/IPsec and PPTP

Both serve built-in clients on older devices. Shared fields: **IPv4 pool CIDR** (default `10.67.0.0/16`; PPTP pools must be /24 or narrower), **DNS servers**, **MTU**/**MRU** (`1410`), **LCP echo interval** (`30`), **LCP echo failure** (`4`), **Redirect gateway**, **Route through Xray**, **Enable accounting**.

- **L2TP** — public port fixed at 1701, with node-wide UDP 500 (IKE) and 4500 (NAT-T); internal tunnel port 1702 when routing through Xray. **IPsec pre-shared key** is generated (`rb-l2tp-…`) and required; every user shares it, so rotating it means updating every device. Only one L2TP inbound can exist.
- **PPTP** — port must be 1723, no IPsec. Its encryption and authentication are obsolete and weak; offer it only for legacy hardware that cannot do anything else, and say so to users.

### IKEv2

Native on iOS, macOS, and Windows, with MOBIKE roaming between networks. Public port fixed at 500 with node-wide UDP 4500; only one IKEv2 inbound can exist.

- **Authentication** — `password` (default), `certificate`, or `password+certificate`.
- **IPv4 pool CIDR** — `10.70.0.0/16`. **Xray tunnel port** — `41943`. **DNS servers**, **Route through Xray**, **Enable accounting**, **Redirect gateway** as usual.
- Certificates: **Certificate names** (domains/IPs for the generated certificate, one per line) plus **Generate self-signed certificates**, or paste **CA certificate**, **Server certificate**, and **Server key** (all required; the server certificate's SAN must match the host address clients dial).
- **Server identity** — required, normally the certificate DNS name, no whitespace.
- **IKE proposals** — default `aes256-sha256-modp2048,aes256-sha384-modp3072,aes256gcm16-prfsha384-ecp384`. **ESP proposals** — default `aes256-sha256,aes256gcm16-ecp384`. Weakening these for old clients weakens everyone on the inbound.
- **Split-tunnel routes** — empty; CIDRs required when **Redirect gateway** is off, otherwise clients get no routes.
- **IKE lifetime** `10800`, **Child lifetime** `3600`, **Rekey time** `3000` (`0` disables CHILD_SA rekey), **DPD delay** `30` — seconds.
- **MOBIKE** (on), **Reauthenticate** (off), **Send certificate** (on), **Fragmentation** (`yes`; also `accept`, `no`).

### AnyConnect

Cisco-compatible TLS/DTLS tunnel (ocserv) with the richest session controls — the choice when users already have AnyConnect/OpenConnect clients or you need per-session policy.

{{< panel-shot "inbounds-anyconnect" "AnyConnect connection, session, and networking options" >}}

- **Authentication** — `password` (default), `certificate`, or `password+certificate`. **CA certificate** is required for certificate modes; **Server certificate** and **Server key** always. **Certificate names** + **Generate self-signed certificates** work as in IKEv2.
- **IPv4 pool CIDR** — `10.71.0.0/16`. **Xray tunnel port** — `41944`. **MTU** — `1400`. **DNS servers**, **Route through Xray**, **Enable accounting**, **Redirect gateway** as usual.
- Connection: **Transport** — TCP+UDP/DTLS (default) or **TCP only**; **UDP/DTLS port** follows the TCP port (443) until changed; **TCP listen host** (empty = all addresses), **UDP listen host** (empty = reuse TCP), **Dynamic listen hostname** (off).
- Sessions and health (seconds unless noted): **Max clients** `1024`, **Max same user** `0` (defer to the user's device limit), **Cookie timeout** `300`, **Idle timeout** `1200`, **Mobile idle timeout** `2400`, **Session timeout** `0` (unlimited), **Keepalive** `300`, **DPD** `60`, **Mobile DPD** `300`, **Auth timeout** `240`, **Minimum reauth time** `300` (delay after failed auth), **Maximum ban score** `80` (`0` disables bans), **Ban reset time** `1200`, **Rekey time** `172800` (`0` disables), **Rekey method** `ssl` (`new-tunnel` is legacy), **UDP fallback timeout** `25`, **Stats report interval** `0`, **Connection rate limit** `100` ms (`0` disables).
- Limits: **Download limit** and **Upload limit** in bytes/sec per user (`0` unlimited), **Output buffer** (`0` = server default), **Network priority** (Linux socket priority 0–6), **Compression threshold** `256` bytes.
- Networking and DNS: **Routes** and **Excluded routes** (CIDRs, one per line; empty routes + Redirect gateway = full tunnel), **NBNS servers** (WINS, IPv4), **Split DNS domains**, **Allowed destination ports** (for example `tcp(80,443), udp(53)`).
- Switches: **Compression** (off — keep off unless a client requires it), **Cisco compatibility** (on), **Deny roaming** (off), **Tunnel all DNS** (on), **Restrict to routes** (off), **Persistent cookies** (off), **MTU discovery** (off), **Ping leases** (off), **DTLS PSK** (on), **Legacy DTLS** (on), **Legacy Cisco SVC** (off; needs a newer ocserv), **Client bypass protocol** (off), **Match TLS/DTLS ciphers** (off).
- TLS and compatibility text: **Banner** and **Pre-login banner** (login messages), **Default domain** (DNS search domain), **Certificate username OID** (`2.5.4.3`, Common Name), **TLS priorities** (default `NORMAL:%SERVER_PRECEDENCE:%COMPAT:-VERS-SSL3.0:-VERS-TLS1.0:-VERS-TLS1.1`, one line).

## Xray service inbounds: HTTP, Mixed, Tunnel, TUN, WireGuard (Xray)

These five run inside Xray, take no hosts, and never reach subscriptions. They are infrastructure tools — a proxy for apps on a LAN, a fixed forwarder, a capture interface — not user products. Sniffing is available on all five. Because they have no per-user credentials or quota, the listen address and firewall decide who can use them; bind them to `127.0.0.1` or a LAN address unless public exposure is the point.

### HTTP

An HTTP proxy with accounts on the inbound. **HTTP accounts** starts with one generated username/password pair; **Add account** adds more, each with **Username** and **Password**. Keep at least one account. **Allow transparent proxy** (off) accepts transparently redirected HTTP traffic.

### Mixed (SOCKS/HTTP)

SOCKS5 and HTTP on one port. **Require authentication** is on by default, with **SOCKS accounts** starting from one generated pair. Turning authentication off on a publicly reachable listen address creates an open proxy that anyone can abuse — do not. **Enable UDP** (off) adds SOCKS UDP relay, with **UDP bind IP** default `127.0.0.1`.

### Tunnel

The dokodemo-door forwarder: everything arriving on the port is sent to a fixed destination. **Target address** and **Target port** set that destination; **Port map** adds per-port mappings, one per line (`8080=10.0.0.5:80`); **Allowed network** is `tcp,udp` (default), `tcp`, or `udp`; **Follow redirect** (off) takes the destination from transparent-proxy redirection instead. At least one of target address, a port-map entry, or follow-redirect is required. Typical uses: forwarding a DNS resolver, exposing one internal service on a chosen port, or feeding a transparent proxy. Pointing it at internal addresses exposes them to whoever can reach the listen port — firewall accordingly.

### TUN

Creates a TUN interface on the server and feeds captured traffic into Xray routing. No port or listen address. **Interface name** `xray0`, **MTU** `1500`, **User level** `0`, **Outbound interface** `auto`, **Adapter type (Windows)** empty, **Gateway addresses**, **DNS servers**, **System routing table**, and **Windows leak protection** (text areas, empty by default), **Send system DNS to gateway** (Default/On/Off). This changes the server's own routing and DNS; a wrong routing table can cut the node's connectivity, including your access to it. Test on a spare node first.

### WireGuard (Xray)

Xray's built-in WireGuard inbound with manually managed peers — unlike native WireGuard, there are no per-user profiles, quotas, or subscription entries. **Server secret key** is generated (32-byte key); **MTU** `1420`; **Client DNS** empty (placeholder `1.1.1.1`); **Disable kernel TUN** off. **Peers** starts empty: **Add peer** per device, **Generate peer keys**, then **Public key** (required), optional **Private key** (stored only so you can hand the client its config — treat the dialog as holding a credential), **Pre-shared key**, **Keep alive** (placeholder `25`), **Allowed IPs** (for example `10.0.0.2/32`), and **Comment**. Peer private keys and comments are stripped before the runtime config is sent to nodes.

## Dependent options elsewhere

An inbound rarely works alone. The settings that decide whether users can actually use it live on neighbouring pages:

- [Hosts](../hosts/) — public address/port, SNI, request host/path, security override, ALPN, fingerprint, allow-insecure, Mux, host FinalMask, remark variables, and host order. The inbound defines the protocol; the host defines what clients receive. A host port may differ from the inbound port when [HAProxy](../haproxy/) or a forwarder sits in front.
- [Services](../services/) — which hosts a plan contains and which admins may sell it. A perfect inbound in no service reaches nobody.
- [Users](../../users/create-user/) — per-user credentials, quota, expiry, and device/IP limits. Virtual tunnels generate per-user addresses and profiles from the user record.
- Subscription settings and [Subscription placeholders](../subscription-placeholders/) — link/profile formats generated from inbound + host + user; expired or limited users may receive a placeholder instead of real configs.
- [Nodes](../nodes/) — target selection, node/core version capability (Hysteria2, MASQUE, FinalMask, and VLESS encryption all need current cores), firewall ports, and the node traffic coefficient that multiplies with the inbound coefficient.
- [Xray core](../xray-core/) — routing rules and outbounds that sniffing feeds, and that virtual tunnels enter when **Route through Xray** is on; also DNS and core version management.
- [SSL certificates](../ssl-certificates/) — the certificate store behind **Existing certificate**, and renewal for domains used by TLS inbounds.
- [HAProxy](../haproxy/) — shared public ports fronting several inbounds; pair with **Accept proxy protocol** or trusted forwarded headers so real client IPs survive.
- [Service inbound auto-assign](../service-auto-inbound/) — services selected by inbound tags; `setservice-<id>` inbounds must stay hostless.
- [MyHosts](../myhosts/) — per-admin rename/reorder/hide of hosts; never changes the inbound.
- [Monitoring](../monitoring/), [Logs](../logs/), [Diagnostics](../diagnostics/), [Live connections](../live-connections/), [Recent actions](../recent-actions/) — traffic and speed per inbound, broken-inbound errors, who is connected, and rollback of inbound changes.

## Troubleshooting

| Symptom | Likely cause | Check |
| --- | --- | --- |
| Save rejected: port conflict | Port (or WEB's 80, or a tunnel port) already used on a selected target | Pick another port, or remove the conflicting target |
| Save rejected: select a target | No target chosen in the **Targets** tab | Select **Default** and/or custom nodes |
| Inbound shows **Broken** | Stored config no longer validates — expired/mismatched certificate, bad key, unsupported combination | Read the badge error; fix the named field; see [Diagnostics](../diagnostics/) |
| Amber warning on VLESS/Trojan | Plain security on a public address; current clients refuse the link | Add TLS/REALITY, VLESS encryption, or a host security override |
| Users see no config | No host, host disabled, host not in their service, or placeholder subscription | Walk inbound → host → service → user; check [Hosts](../hosts/) and [Services](../services/) |
| Connects on master, not on a node | Inbound not targeted at that custom node, node core too old, or firewall | **Targets** tab; node version; UDP/TCP firewall for the protocol |
| Hysteria/WireGuard/AmneziaWG never connects | UDP blocked or not forwarded | Firewall and cloud security group for the UDP port |
| TLS errors after certificate change | SNI not covered, expired cert, stale fingerprint pin | [SSL certificates](../ssl-certificates/); update **Certificate fingerprint (SHA-256)** or clear it |
| REALITY stopped working | Target down/unreachable from the node, or server names no longer match its certificate | Test the target from the node; re-randomize target + names together |
| Works until subscription refresh, then breaks | You changed port/path/keys and clients picked up a mismatch with a host override | Compare host overrides against the new inbound values |
| Routing rules ignore domains | Sniffing off, protocol not checked, or destination excluded | **Sniffing** section; excluded rules |
| Virtual tunnel connects, no traffic | Pool overlap, **Route through Xray** on but routing sends it nowhere, or MTU too high | Pools per node; [Xray core](../xray-core/) routing; lower **MTU** |
| Quota drains too fast/slow | Inbound or node coefficient not 1 | **Inbound usage coefficient** and the node coefficient multiply together |

## Option reference

### Common fields

| Field | Applies to | Default | Notes |
| --- | --- | --- | --- |
| Tag | All | — | Unique, immutable, no comma; ASCII for SSH/MTProto/WEB/virtual tunnels |
| Listen address | All except TUN | empty (all interfaces) | `127.0.0.1` for proxy-fronted setups |
| Tags | All | none | List filtering only |
| Port | All except TUN | random; fixed for L2TP/IKEv2/GRE/WEB | Multi-port: VMess/VLESS/Trojan/Shadowsocks/Hysteria |
| Protocol | All | VLESS | Immutable after creation |
| Inbound usage coefficient | All | `1` | 0.01–100; multiplies with node coefficient |
| Note | All | empty | Admin-only, 4,000 characters |
| Targets | All | Default | At least one; per-target port uniqueness |

### Transport and security availability

| Protocol | Transports | Security |
| --- | --- | --- |
| VLESS, Trojan | TCP, WS, gRPC, mKCP, HTTPUpgrade, XHTTP | None, TLS; REALITY on TCP/gRPC/XHTTP |
| VMess, Shadowsocks | TCP, WS, gRPC, mKCP, HTTPUpgrade, XHTTP | None, TLS |
| Hysteria | Hysteria (fixed) | TLS (fixed) |
| MASQUE | MASQUE (fixed) | TLS (fixed) |
| SSH, MTProto, WEB | — | Built into the protocol |
| Virtual tunnels | — | Built into the protocol |
| HTTP, Mixed, Tunnel, TUN, WireGuard (Xray) | — | None (bind/firewall instead) |

mKCP takes neither TLS nor REALITY. Legacy SplitHTTP/QUIC/HTTP/XDrive transports appear only on existing inbounds.

### Section availability

| Section | Protocols |
| --- | --- |
| Stream settings | VMess, VLESS, Trojan, Shadowsocks, Hysteria, MASQUE |
| TLS / Certificates | Security = TLS |
| REALITY | VLESS, Trojan with Security = Reality |
| VLESS encryption | VLESS |
| Fallbacks | VLESS, Trojan |
| Sniffing | VMess, VLESS, Trojan, Shadowsocks, Hysteria, MASQUE, HTTP, Mixed, Tunnel, TUN, WireGuard-Xray |
| FinalMask | VMess, VLESS, Trojan, Shadowsocks (Hysteria: UDP Masks instead) |
| Sockopt | Stream inbounds |
| Masquerade, UDP Masks, QUIC Params | Hysteria |
| Route through Xray, Enable accounting, pool/DNS | Virtual tunnels |

## Safety checklist

- Prefer VLESS + REALITY or TLS, Hysteria2, or WireGuard/AmneziaWG for new user-facing inbounds; keep PPTP, GRE, and plain VLESS/Trojan out of public offers.
- One inbound per purpose and port plan; write the plan in the **Note** so the next admin knows why it exists.
- Rotate cloned secrets, and treat exported profiles with embedded credentials (OpenVPN) and stored peer private keys (WireGuard-Xray) as credentials.
- Bind service inbounds (HTTP, Mixed, Tunnel) to loopback/LAN or firewall them; never run Mixed with authentication off on a public address.
- After changing keys, ports, paths, or obfuscation parameters, tell users to refresh subscriptions or re-download profiles, and test with a real client from outside the server network before announcing.
- Keep node Xray cores current; several features silently degrade or drop out on old cores, with only a warning in the sync result.
