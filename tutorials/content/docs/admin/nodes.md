---
title: "Nodes"
weight: 3
description: "Create the node in Rebecca first, then install the node host with its dedicated certificate bundle."
adminOnly: true
---

<span id="section-nodes-admin"></span>

Every node has its own panel record and its own certificate identity. Create the record in Rebecca first, then install the node server so it connects to the panel. The control connection between the panel (master) and the node has two directions:

- **Master to node**: the default direction. The master connects to the node's address and control port, so the node server must be reachable from the master.
- **Node to master** (reverse connection): the node itself initiates an authenticated TLS tunnel to the master's management endpoint, and you do not enter an address or control port for the node. This direction needs the Node-to-Master listener on the master (step 2).

Each direction keeps its own **Proxy settings** profile (steps 3 and 4), so switching direction does not overwrite the other direction's proxy. User traffic is unaffected by this choice: it keeps using the node's configured Xray and VPN endpoints.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/node-settings">Open Node settings</a><a class="rb-panel-button" href="https://github.com/rebeccapanel/Rebecca#rebecca-node" target="_blank" rel="noopener noreferrer">View node documentation</a></p>

## Step 1: The node list {#section-nodes-admin-intro}

The Nodes page summarizes the node count, usage, and connection state. Each node appears in a row with its status, address, Xray version, traffic against its limit, upload and download speed, and CPU and RAM usage. Use the search box and the status and mode filters to narrow the list. Click **Add Node** to create a new node.

{{< panel-shot "nodes-list" "Step 1: The node list {#section-nodes-admin-intro}" >}}

1. The summary cards show the total node count, overall usage, and how many nodes are connected or in error.
2. The **All status** and **All modes** filters narrow the list by connection status and mode.
3. **Add Node** opens the create-node dialog (steps 3 and 4).
4. The table columns show each node's connection status, address, Xray version, traffic against its limit, current speed, and CPU and RAM usage.
5. Selecting one or more nodes enables the bulk actions at the bottom: enable and disable, reset usage, restart or update the node service, update core and geo, reboot the server, and delete.

{{< callout type="info" >}}
In Docker mode, core, geo, restart, and update actions are disabled. Migrate the panel and nodes to binary mode to use host-level controls from the web UI.
{{< /callout >}}

Before you create a node, prepare the following:

- Keep both servers synchronized with NTP. Certificate validation and usage timestamps depend on correct time.
- Decide the **Usage Ratio** in advance. A ratio of `1` records real usage; `2` counts the node's user traffic twice.
- For the **Master to node** direction, choose the node address and control port. The default control port is `62050`, and the master must be able to reach it. Restrict firewall access to the panel server IP whenever possible.

## Step 2: Prepare the reverse listener (Node to master only)

If the node should connect to the master itself, the listener on the master must be enabled first. This setting is available to **full_access** admins only.

1. Open **Settings** and go to the **Nodes** tab.
2. Find the **Node-to-Master listener** card. By default Rebecca uses the panel hostname, its TLS certificate, and TCP port `62443`.

{{< panel-shot "nodes-listener-card" "Step 2: Prepare the reverse listener (Node to master only)" >}}

3. Check the listener status: **Listening locally** means the listener is bound on the master. The other states are **Disabled**, **Not configured**, and **Configuration error**.
4. **Advertised endpoint** is the address and port announced to nodes. **Local TCP port**, **TLS certificate**, **Certificate expires**, and **Certificate renewal** show the local port and the certificate in use, when it expires, and whether Certificate Manager renews it automatically. **Refresh** reloads the status, and **Manage certificates** opens certificate management on the [SSL certificates](../ssl-certificates/) page.
5. Open **Listener options** to change the settings:
   - **Enable Node-to-Master** turns the reverse listener on or off.
   - **Configuration mode**: **Automatic (recommended)** uses the primary panel domain and is the right choice for most installations. **Primary panel domain** can stay blank to use the detected panel hostname; enter it explicitly when detection is ambiguous, for example with a wildcard or multi-name certificate or TLS termination in an external reverse proxy.
   - **Custom** lets you set **Master hostname or IP address**, the **TLS certificate** (a Certificate Manager certificate or the **Panel gateway certificate**), **Public TCP port** (the port in the advertised endpoint), **Local TCP port** (the port Rebecca binds, which may differ behind NAT or a TCP load balancer), and **Local bind address** (blank means all interfaces). An IP endpoint requires that IP in the certificate's SAN.
   - Click **Apply listener settings** after changing anything. Valid settings apply live; if the local address and port cannot be bound, the previous configuration stays active and the card shows the problem. **Cancel** discards the pending edits.
   - If nodes already depend on this route, the card says how many, and disabling or changing the route is blocked until those nodes are moved to a verified **Master to node** connection.
   - If the card says the listener is managed by environment variables (`REBECCA_CONTROL_*`), the options are not editable here; change the panel environment instead. Environment configuration takes precedence over these dashboard settings.
6. The master must accept the advertised port from outside: open it in the firewall, and if the master is behind NAT or Docker, set up the port mapping so inbound connections reach the listener. **Listening locally** only proves the local bind. If nodes cannot connect, check the advertised TCP port in your firewall, NAT, or Docker port mapping from the node's network.

{{< callout type="warning" >}}
While the listener is unavailable, a node with the **Node to master** direction cannot be submitted. Enable the listener and check its status first, then create the reverse node.
{{< /callout >}}

## Step 3: Create a node with Master to node {#section-nodes-admin-guide}

1. Click **Add Node** on the Nodes page.
2. In the **Connection direction** field, choose **Master to node**. This is the default, and the master connects to the address and control port below.

{{< panel-shot "nodes-add-direct" "Step 3: Create a node with Master to node {#section-nodes-admin-guide}" >}}

3. **Name**: enter a clear internal name for the node.
4. **Address**: enter the IP address or hostname the master can reach. This field and **Control port** are required in this direction.
5. **Control port**: enter the node's control port. The default is `62050`, and it must match the port configured during installation on the node server.
6. **Usage Ratio**: enter the usage multiplier. Leave it at `1` unless you intentionally account for this node at a different ratio.
7. **Data Limit (GB)**: optionally set a usage cap for the whole node and choose its unit: MB, GB, or TB. An empty value means unlimited.
8. **Tags**: enter the node's tags; type each tag and press Enter.
9. **Note**: add an internal note.
10. {{< edition "premium" >}} **Install the node automatically over SSH**: with this premium option on, the panel logs in to the server over SSH, installs the node, and connects to it. The SSH details are used once and never stored.
11. **Proxy settings**: if the master needs a proxy to reach the node, turn the section's switch on. The proxy is specific to this direction, and the master uses it to connect to the node:
    - **Proxy type**: **HTTP CONNECT** or **SOCKS5**.
    - **Proxy host** and **Proxy port**: enter the proxy hostname or IPv4/IPv6 address and its TCP port separately. The proxy must be reachable from the master and must allow TCP connections to the node's control port.
    - **Proxy username** and **Proxy password**: optional proxy credentials. The password is write-only: leave it empty to keep the saved password, or tick **Remove saved proxy password** to clear it. The proxy authentication exchange happens before the mutual-TLS session, so use a protected network path to the proxy when sending a password.
    - An explicitly configured proxy must work for this path to activate; if it does not, the previous route stays active.
12. Click **Add Node** to create the node record.

## Step 4: Create a node with Node to master (reverse)

The listener from step 2 must be enabled and reachable before this step.

1. Click **Add Node** on the Nodes page.
2. In the **Connection direction** field, choose **Node to master**. The address and control port fields are hidden in this direction, because the node initiates the connection to the master's management endpoint.

{{< panel-shot "nodes-add-reverse" "Step 4: Create a node with Node to master (reverse)" >}}

3. Complete **Name**, **Usage Ratio**, **Data Limit (GB)** with its MB, GB, or TB unit, **Tags**, and **Note** as in step 3.
4. **Proxy settings**: if the node needs a proxy to reach the master, turn the section's switch on and set **Proxy type** (**HTTP CONNECT** or **SOCKS5**), **Proxy host**, **Proxy port**, and the optional **Proxy username** and **Proxy password** as in step 3. In this direction the node uses the proxy to connect to the master, so the proxy must be reachable from the node and must allow TCP connections to the advertised endpoint. This profile is stored separately from the **Master to node** proxy.
5. Click **Add Node**. If the reverse listener is unavailable, the node cannot be submitted; complete step 2 first.

{{< callout type="info" >}}
Because the connection starts from the node in the reverse direction, no inbound connection to the node server is needed for the master to reach it. That also makes this direction usable for nodes behind NAT or without a public IP.
{{< /callout >}}

## Step 5: Install the node with one command

The primary installation method in both directions is the one-command quick install. After creating the node, the **Set up your new node** dialog opens; you can also reopen the node dialog later. Click **Create install command** in the **Install with one command** section. The section is shown only while the node has not enrolled yet and the dialog has no unsaved changes, so save any edits first.

{{< panel-shot "nodes-install-setup" "Step 5: Install the node with one command" >}}

1. The panel must be open over HTTPS to create an install command. If you opened the panel over HTTP, reopen it over HTTPS first.
2. A matching Rebecca-node binary must be staged on the panel once per panel release, in `/var/lib/rebecca/node-install/` (or the directory set by `REBECCA_NODE_INSTALL_ARTIFACT_DIR`), named for the node CPU, for example `rebecca-node-linux-amd64` or `rebecca-node-linux-arm64`. Without it, creating the command fails with a message asking you to install that binary on the panel first.
3. Copy the generated command with **Copy install command**. The command is a single-node credential that expires after 15 minutes, and anyone holding it can enroll this node before it expires, so treat the clipboard and shell history as sensitive and do not share it. **Replace command** generates a fresh one and invalidates the previous command.
4. Run the command as root on the node server, on a fresh Linux system with systemd. It installs a dedicated service named `rebecca-node-<id>`; its logs are in `journalctl -u rebecca-node-<id>`.
5. The node server needs HTTPS access to this panel, its package repositories, and the Xray release. In the **Master to node** direction the installer listens on the saved control port, which must be reachable from the master or its proxy. In the reverse direction the node also needs access to the master's control endpoint (the listener from step 2), directly or through its proxy; the node's inbound management listener stays closed, and no inbound connection to the node is needed.
6. If the final enrollment request is interrupted, check the panel first. If the node is still pending, generate a replacement command and run it on the same server with the same saved settings.
7. After installation finishes, check the node status in the list (step 6).

<details>
<summary>Fallback: install with the certificate bundle</summary>

If you do not use the one-command install, you can install the node with its dedicated certificate bundle. In the **Set up your new node** dialog, open **Node install bundle** and copy it or use **Download install bundle** right away; it contains the node's certificate and private key. Do not share it, paste only part of it, or reuse it for another node.

Run the binary installer on the node host:

```bash
curl -sL https://raw.githubusercontent.com/rebeccapanel/Rebecca/master/scripts/rebecca/rebecca-node-binary.sh | sudo bash -s -- install
```

1. When the installer asks for the **Node install bundle**, paste the full block copied from the panel. The installer separates the certificate and private key automatically.
2. When the installer asks for `SERVICE_PORT`, enter the same control port as in the panel record (default `62050`). `XRAY_API_PORT` is installer-only, defaults to `62051`, and must be different from `SERVICE_PORT`; it is not stored in the panel record.
3. Finish the installer and let it start the `rebecca-node` service.
4. Do not install the same bundle on a second server. Create another panel node for every additional host.

</details>

## Step 6: Verify status and connection

Return to the node list and wait for the status to become **Connected**. In the reverse direction you see **Waiting for node to connect** until the node connects. The node edit dialog also shows the active direction, such as **Active direction: Node to master · Connected**, so you can tell which direction the current connection uses. While a direction change is being prepared you also see **Preparing: …**, and while activation awaits confirmation, restore the requested connection path before changing the settings again.

To check the saved connection, click **Test saved connection** in the node dialog and read the connection diagnostics. The read-only test checks the saved active direction, including while a requested direction is still awaiting activation: for **Master to node** the panel opens a temporary authenticated connection through the saved route, and for **Node to master** it sends the health request through the active reverse session. The result names the cause or the next check, the active direction, and how long it took.

If the status stays on Connecting or Error, check these in order:

| Check | What to verify |
| --- | --- |
| Connection direction | The direction in the node record matches the installation method, and **Active direction** shows the expected direction. |
| Address and port (Master to node) | The panel values match the installation on the node server, and the master can reach the node's control port. |
| Listener (Node to master) | The step 2 listener is enabled and **Listening locally**, and the advertised port is open in the master's firewall, NAT, or Docker port mapping. |
| Node outbound access (Node to master) | The node can reach the panel over HTTPS and the master's control endpoint. |
| Install command | The command has not expired; create a fresh one with **Replace command** if needed. |
| Service | `rebecca-node` is running on the node server; inspect its service logs for the first connection error. |
| Time | Both servers have correct system time and NTP is active. |

## Step 7: Reverse node advanced settings {#node-to-master}

In the node edit dialog, the **Advanced settings** section holds the node identity options:

{{< panel-shot "nodes-edit-reverse-advanced" "Step 7: Reverse node advanced settings {#node-to-master}" >}}

1. **Connection direction** and the **Active direction** status show the configured direction and the current connection direction. **Test saved connection** tests the saved connection (step 6).
2. **Reinstall the node on a server** installs this node again, for example on a new server. Only the address and ports at the top of the dialog are saved; the rest of the node stays as it is.
3. **Install with one command**: while the node has not enrolled yet, create a fresh install command with **Create install command**. The panel must be open over HTTPS for this (step 5).
4. **Certificate**: the node's regular gRPC certificate bundle, with copy, **Download certificate**, and show/hide buttons. It contains the private key, so treat it like one and do not share it with another node. This certificate is separate from the reverse identity below.
5. **Public reverse identity certificate**: reverse direction only. Leave it empty for automatic enrollment over an existing connection. For offline setup, paste the public certificate from `rebecca-node --control-certificate` on the node server, save, then use the bootstrap below.
6. **Download node bootstrap**: downloads `rebecca-control-bootstrap.json` for the offline setup. Place it on the node with mode `0600`, point `REBECCA_CONTROL_BOOTSTRAP` at it, and set `REBECCA_CONTROL_REVERSE_ONLY=true` to keep the incoming management listener closed. Keep the file private; it can contain the proxy credential.
7. **Revoke reverse identity** revokes the node's reverse identity after a confirmation; active reverse management disconnects. A revoked identity cannot enroll again: to recover, run `rebecca-node --rotate-control-certificate` on the node, register the new public certificate in step 5 above, and install the new bootstrap.

The listener's status and advanced settings are under **System → Settings → Nodes** (step 2). The full guide covers proxies, certificates, backups, and recovery: [Per-node management connection](https://github.com/rebeccapanel/Rebecca/blob/dev/docs/node-control-transport.md) (English) and [اتصال مدیریتی هر نود](https://github.com/rebeccapanel/Rebecca/blob/dev/docs/node-control-transport.fa.md) (Persian).

## Switching an existing node's direction

1. Open the node's edit dialog and change **Connection direction**. The **Proxy settings** section switches to that direction's stored profile.
2. When switching to **Master to node**, enter the node's **Address** and **Control port**, make sure the master (or its proxy) can reach that port, then save with **Update Node**. If the node was installed reverse-only, first enable its inbound management listener on the node and allow the incoming connection, as described in the full guide above.
3. When switching to **Node to master**, make sure the step 2 listener is available first. An upgraded, reachable node enrolls its public reverse identity automatically; the dialog reports the requested and active directions while Rebecca verifies and activates the new path.
4. If preparation fails, for example because the configured proxy does not work, the previous route stays active. Fix the path, then save again, and verify with **Test saved connection**.

## Blocking abuse IP ranges {#section-nodes-abuse-blocker}

Hosting providers send abuse reports when a server contacts certain ranges. **Block abuse ranges** on the Nodes page stops users from reaching them on every node.

1. Open **Block abuse ranges**, review the list and remove any line your users need.
2. Turn on **Block these destinations on all nodes** and save. Rebecca syncs every node, which may briefly drop connections.
3. To undo it, turn the switch off and save.

The default list comes from [Kiya6955/Abuse-Defender](https://github.com/Kiya6955/Abuse-Defender) and includes private networks, all of `102.0.0.0/8` (much of Africa) and `195.137.167.0/24` (an Iranian payment gateway).

Rebecca applies the list as Xray routing rules placed before your own rules. It does not change the server firewall, so it does not filter other programs on the node or VPN inbounds that do not route through Xray. IP ranges match connections made to an IP address; a domain that resolves into a listed range is matched only if your routing domain strategy resolves domains. You need full access or the Xray permission to change the list.

## Reinstalling or replacing a node

Use the existing node record when the host identity should stay the same, and reinstall with **Reinstall the node on a server** or a fresh install command. Generate a new certificate or identity only when you are ready to reinstall the node; the old identity will no longer match the panel. A node that still uses the default certificate shows **Generate private certificate** in its row menu; using it generates a private certificate for that node, which must then be installed on the node host. Create a separate node record when adding another server, and never install the same bundle or identity on two servers.

{{< callout type="info" >}}
The node overview is the quickest place to distinguish a connectivity problem from an Xray or resource problem: check the connection status, active direction, and error message before the runtime metrics such as CPU and RAM.
{{< /callout >}}
