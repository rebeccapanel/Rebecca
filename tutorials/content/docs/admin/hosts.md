---
title: "Hosts"
weight: 8
description: "Create host entries that turn an inbound into the address, port, SNI, and transport options that clients receive."
adminOnly: true
---

A host decides what each client receives for an inbound. The inbound defines the protocol and transport, and the host defines the public address and port plus optional overrides. One inbound can have several hosts, for example for different domains or CDN addresses.

The **Inbounds & Hosts** page has two tabs and opens on the **Inbounds** tab:

- **Inbounds**: manages the inbounds themselves, with their transport and security options. Inbound management is a large topic, and this guide focuses on hosts.
- **Hosts**: controls the host overrides and routing for each inbound. The order users receive hosts in is set per service and per admin, not here (see "Host order" below).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/hosts">Open Inbounds &amp; Hosts</a></p>

## Step 1: The host list

Open the **Hosts** tab. The top of the page summarizes the total host count, enabled and disabled hosts, their **Security Layer** distribution, and how many have an **SNI**. Use the search box (with **Aa** / **ab** match toggles), the sort menu, and the tag filter to find a host, tick **Show inactive hosts** to also show disabled hosts, and use the refresh button to reload the list. Click **Add host** to create a new host; it is disabled when no inbound exists yet.

{{< panel-shot "hosts-list" "Step 1: The host list" >}}

1. The **Inbounds** and **Hosts** tabs are at the top of the page. **Inbounds** is the default tab; switch to **Hosts** to work with hosts.
2. **Add host** opens the create-host dialog (step 2).
3. Each row shows the host name, its **Active** or **Inactive** status, **Address**, **Port**, **Inbound**, **Tags**, **SNI**, **Request Host**, and **Security Layer**. A host whose inbound no longer exists is marked **Broken**.
4. The row Actions menu holds **Edit**, **Enable** or **Disable**, and **Delete** (with confirmation). Selecting one or more hosts enables the bulk **Enable**, **Disable**, and **Delete** actions in the bottom bar; bulk delete asks for confirmation with the selected count.

## Step 2: Add a host

In the **Add new host** dialog, start with the **Basic information** section; optional overrides are grouped below in **Routing & TLS**, **Advanced**, and **Per-host client settings**. The **Form / JSON** tabs switch between the form view and the JSON view of the same host. **Remark** and **Address** are required — **Create host** stays disabled until both are filled in.

{{< panel-shot "hosts-add-dialog" "Step 2: Add a host" >}}

1. **Inbound**: choose the host's inbound. The host inherits its protocol and transport from it, and only the fields this inbound supports are shown.
2. **Remark**: the name users see in their client. You can use remark variables in it (see "Remark variables"). For WireGuard and OpenVPN inbounds the remark is a profile name instead: WireGuard allows only English letters, numbers, and underscores, at most 15 characters; OpenVPN also allows dots and hyphens. Variables are not offered there.
3. **Tags**: pick existing tags or type a new one and press Enter.
4. **Address**: enter one or more addresses, or select from node IPs. When several values exist, a **Selection mode** appears under the field (step 3). Remark variables also work in the address.
5. **Port**: leave it empty to use the inbound's port (shown as the placeholder), or set a port when this host forwards from a different port. The field is hidden for OpenVPN, L2TP, PPTP, IKEv2, and AnyConnect inbounds.
6. For a WireGuard inbound, **Primary DNS** and **Secondary DNS** appear in this section and both are required.
7. Click **Create host**. New hosts start active; disable one later from its row menu or the bulk bar.

To copy a host, open it with **Edit** and click **Clone** in the dialog footer: the **Clone host** dialog opens with the copied settings, and **Add host** saves it as a new host. The edit dialog footer also holds **Delete**, **Reset** (discard unsaved changes), and **Save**, which stays disabled until something changes.

## Step 3: Routing and TLS

The **Routing & TLS** section appears only for VMess, VLESS, Trojan, Shadowsocks, and Hysteria inbounds, and inside it only the fields the selected inbound supports are shown. An empty field inherits the inbound value.

- **Security Layer**: **Inbound's default** inherits the inbound value; **TLS** or **None** overrides it. Change it only when this host uses a different layer than the inbound. The fields below follow the effective layer: **SNI** and **Fingerprint** appear for TLS and REALITY, while **ALPN**, **Verify peer certificate by name**, and **Certificate fingerprint (SHA-256)** appear for TLS only.
- **SNI** is the server name. Set it when the host's server presents a different certificate name. You can enter several SNI values.
- **Request Host** is the HTTP host, shown for WebSocket, HTTP, gRPC, HTTPUpgrade, XHTTP, mKCP, and QUIC transports (and raw TCP with an HTTP header). On gRPC it is labelled **Authority** and on QUIC **QUIC security**. Enter several values as separate entries; use `*` to generate a random string for wildcard domains. Remark variables also work here.
- **Path** is shown with the same transports and should stay `/` unless a reverse proxy expects a different path. On gRPC it is the **Service name**, on mKCP the **mKCP seed**, and on QUIC the **QUIC key**.
- **Selection mode**: **Address**, **SNI**, and **Request Host** each get their own **Selection mode** under the field, shown only when that field has several values. **Random** picks a value at random each time a subscription is generated; **TTL** keeps one value for the **TTL seconds** you set before switching.
- **ALPN** and **Fingerprint** are client TLS settings.
- **Verify peer certificate by name** and **Certificate fingerprint (SHA-256)** pin the expected certificate. **Generate automatically** fetches the fingerprint from the host address and port.

## Step 4: Advanced options

The **Advanced** section holds the host's optional settings. It is hidden entirely for OpenVPN, L2TP, PPTP, IKEv2, and AnyConnect inbounds, and each option inside appears only when the inbound supports it:

{{< panel-shot "hosts-add-advanced" "Step 4: Advanced options" >}}

1. **FinalMask**: configure Xray FinalMask with guided fields; there is no need to write raw JSON or fragment and noise patterns. Every option requires Xray 26.6.22 or newer, and Mux remains separate. In **TCP connection masks**, add only what you need; layer 1 runs closest to the original traffic. Choose a mask type, such as **Custom header**, and select **Add** so safe starter values are filled in automatically.
2. **Encryption (client)** sets client-side encryption written into links, for the protocols that support it: VLESS encryption, VMess security (such as `chacha20-poly1305`), or the Shadowsocks method, which must match the server. Leave it empty to inherit the inbound value.
3. **Allow Insecure** (TLS hosts) skips certificate checks. Use it only when the destination certificate cannot be verified.
4. **Enable MUX** asks supported clients to multiplex connections.
5. **Use random user agent** generates a common User-Agent for exported configurations; it appears when the transport has a request host.
6. **Use sni as host** reuses the SNI as the HTTP request host when the request host is empty; it appears when both fields are shown.

Below Advanced, the **Per-host client settings** section changes client behavior for this host only, never the server inbound.

Client support for advanced options varies, so check your client before you rely on any of them.

## Remark variables

The remark can include variables that are filled in for each user when the subscription is generated; the same variables work in **Address** and **Request Host**, and the info button beside those fields lists them. Fifteen variables are available:

| Variable | Meaning |
| --- | --- |
| `{DATA_LEFT}` | The user's remaining data |
| `{DATA_LIMIT}` | The user's data limit |
| `{DATA_USAGE}` | The user's used data |
| `{DAYS_LEFT}` | Days left until expiry |
| `{EXPIRE_DATE}` | Expiry date |
| `{JALALI_EXPIRE_DATE}` | Expiry date in the Jalali calendar |
| `{PROTOCOL}` | The inbound protocol |
| `{SERVER_IP}` | The host server IP |
| `{SERVER_IPV6}` | The host server IPv6 |
| `{STATUS_EMOJI}` | The user's status emoji |
| `{STATUS_TEXT}` | The user's status text |
| `{TIME_LEFT}` | Time left until expiry |
| `{TRANSPORT}` | The inbound transport |
| `{USERNAME}` | The user's username |
| `{user_id}` | The user's numeric ID |

For example, a remark such as `Germany — {DATA_LEFT} left` is shown to each user with their own remaining data.

## Host order

Hosts are not reordered on this page. The order a user receives is the order of the hosts inside their service: in the service editor, the **Selected Hosts** list can be rearranged by dragging the handle (Drag to reorder) or with **Move up** and **Move down**, then saved with the service. A standard or reseller admin with the MyHosts permission can further rename, reorder, or hide hosts for their own users only — see [MyHosts](../myhosts/). Disabled hosts are never sent, whichever order is set.

## Changes affect every subscription

A host change applies to every subscription that uses the host. Disable a host instead of deleting it when you may need it again. Bulk actions can enable, disable, or delete several hosts at once.

{{< callout type="info" >}}
If the Errors page reports that a host's inbound does not exist in the saved Xray configuration, either restore the inbound or change the host to an existing inbound.
{{< /callout >}}
