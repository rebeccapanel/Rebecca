---
title: "Xray core settings and logs"
weight: 10
description: "Edit the Xray configuration with care, manage routing, outbounds, DNS, and logs, restart the core, and read live Xray logs."
adminOnly: true
---

The **Core Settings** page controls the configuration the Xray core runs: routing, outbounds, DNS, and logging. The Xray logs page shows live log output from the node you select.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/xray-settings">Open Core Settings</a><a class="rb-panel-button" href="#" data-panel-route="/xray-logs">Open Xray logs</a></p>

{{< callout type="warning" >}}
An invalid Xray configuration stops the core on every node that uses it. Keep a backup of the current configuration, change one section at a time, and restart the core only after the change passes validation.
{{< /callout >}}

## Step 1: Target and tabs

{{< panel-shot "xray-core-basics" "Step 1: Target and tabs" >}}

1. The **Target** selector chooses whose configuration you edit: the default (Master) configuration or a custom node's own configuration.
2. The tabs are the configuration sections: **Basics**, **Routing Rules**, **Outbounds**, **Reverse proxy**, **Balancers**, **DNS**, and **Advanced**.
3. After editing, **Save** your changes, then apply the saved configuration with **Restart Core** and check the logs right after (step 4).

## Step 2: Basics

The **Basics** tab groups the common settings:

1. **General**: the Freedom protocol strategy and the overall routing strategy, plus the **Routing script** — a Lua script that takes over outbound selection; leave it empty to disable it.
2. **Server IPs**: the server IP addresses used in the configuration.
3. **WARP Routing**: routing traffic through WARP.
4. **Statistics**: upload and download counters for inbounds and outbounds.
5. **Log**: the log level and the **Access Log**, **Error Log**, and **DNS Log** paths control what Xray writes; **Auto clear** removes old log content every 1, 3, 6, or 24 hours and can be disabled.

## Step 3: Routing, outbounds, and balancers

- **Routing Rules** match inbound tags, source, network, protocol, domain, IP address, and ports, then send the traffic to an outbound or a balancer. Xray uses the first matching rule, so set the order with the up and down controls.
- **Reverse proxy** connects an internal device to a public server through a VLESS connection; the UUID and flow must match on both sides.
- **Balancers** choose among the selected outbound tags using their type and strategy, with a fallback outbound.
- **DNS** controls the servers, domain and expected-IP rules, cache, fallback, parallel queries, the query strategy, and whether the system hosts file is used; a wrong DNS server can break every connection that depends on it. **Fake DNS** assigns addresses from a pool to matching domains.
- The **Advanced** tab opens the configuration's JSON editor; use it only when the section you need is not in the other tabs.

Manage outbounds on the **Outbounds** tab:

{{< panel-shot "xray-core-outbounds" "Step 3: Routing, outbounds, and balancers" >}}

1. The band at the top counts the **Listed** and **Selected** outbounds.
2. Search for an outbound and test it with **Latency**, **TCP**, or **ICMP**; **Test all** runs the tests for every outbound. TCP and ICMP tests need an outbound address.
3. **Outbound subscriptions** manages outbound subscriptions, so outbounds stay updated from a subscription source.
4. **Add Outbound** adds an outbound by hand. The table shows each outbound's tag, address, inbound traffic, and latency.

Outbounds may also be created by managed integrations on a node, such as Tor, Windscribe, Psiphon, and Mullvad. Check those services with **Check service health**; for grouped outbounds, the observatory monitors their status and latency.

**Test route** asks the selected node which outbound Xray would choose for a synthetic connection; set the destination, port, network, inbound, and user email to match the traffic you care about. **Test routing rule** runs a real request through a temporary Xray instance on that node.

## Step 4: Xray logs

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/xray-logs">Open Xray logs</a></p>

{{< panel-shot "xray-core-logs" "Step 4: Xray logs" >}}

1. The band at the top shows the **Log stream** and socket status, the visible line count, and the error and warning counts.
2. Filter by level — **All**, **Errors**, **Warnings**, **Info**, or **Debug** — to see only lines of that level.
3. Select the node and inbound, or search by UUID, username, email, or inbound tag.
4. **Wrap lines** wraps long lines, **Pause** stops the stream so you can read older lines without the view jumping, **Download** saves the log, and **Clear** empties the view.

You need permission to view Xray logs. With auto-scroll on, new lines are followed as they arrive.
