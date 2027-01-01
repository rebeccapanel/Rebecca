---
title: "Frequently asked questions"
weight: 4
description: "Quick answers to recurring operational questions: defaults, hosts, routing, resellers, MyHosts, limits, and permissions."
---

<span id="faq"></span>

## Users

{{< details title="When should I use on hold?" closed="true" >}}

<span id="faq-when-onhold"></span>

When you hand over the account and link in advance but do not want its validity spent before use begins. The timer starts on the user's first connection, and **Expires in (days)** is the validity after that connection, not a deadline to connect by; connecting late costs nothing.

- Trial accounts that might never connect.
- Customers who receive the link early but start using it later.
- Bulk-created accounts that should each activate on their own first connection.

See [On-hold user](../../users/on-hold/) for details.

{{< /details >}}

{{< details title="What is the fastest way to renew?" closed="true" >}}

<span id="faq-fast-renew"></span>

Use **Add 30 days** or **Add traffic** in the user's row Actions menu; for a custom amount, open the edit dialog, change the **Expiry Date** or **Data Limit**, and save. The user's existing link keeps working. Renaming the user in the edit dialog also keeps the same account, and an old token-style link still resolves to it.

- A **Limited** user reconnects when you add quota or **Reset usage**, and an **Expired** user when you add time; flipping the status alone fixes neither.
- For automatic renewal at the end of each period, configure **Auto Renew** in the user form.

See [Renew user](../../users/renew-user/) for details.

{{< /details >}}

{{< details title="What do the user statuses mean?" closed="true" >}}

<span id="faq-status-differences"></span>

- **Active** (green): the user is in normal use.
- **On Hold** (purple): the account exists and its timer starts on the first connection; the table shows **∞** for its expiry.
- **Limited** (red): the data cap is reached; fixed by adding quota or resetting usage.
- **Expired** (orange): the end date has passed; fixed by adding time.
- **Disabled** (gray): the user was disabled manually, or automatically by an admin or per-service limit; only the manual kind needs a manual re-enable.

See the [Status guide](../statuses/) for admin, node, service, and host states too.

{{< /details >}}

{{< details title="A user says they cannot connect. Where do I start?" closed="true" >}}

<span id="faq-troubleshoot"></span>

First check the user's status in the table: active, with quota and time remaining, and not disabled. Then check the link.

- If the status is **Limited**, add quota or reset usage; if **Expired**, add time. If both ran out, the user shows as Limited and both must be fixed.
- If the user is **Disabled** but nobody disabled them, check the owning admin's limits and the per-service limit for their service — exhausting either disables users automatically, and lifting the limit re-enables them.
- Check the user's service: a **Broken** service (no enabled host) delivers no configs to anyone in it.
- Take a fresh subscription link or QR code from the row icons and make sure the user is using that one.
- If old links must stop working, revoke the subscription first, then share a fresh link.
- Find the user by pasting their own config or subscription link into the search box, so you know you are checking the right account.

{{< /details >}}

{{< details title="What is a subscription and where do I create it?" closed="true" >}}

<span id="faq-subscription-basics"></span>

A subscription is the user account plus its connection link. On the Users page, click **Create User**; in the dialog, **Service** is required and there is no status field or inbound picker.

- **Data Limit**: the user's quota cap in MB, GB, or TB.
- **Expiry Date**: when validity ends; or, with the **On Hold** toggle, the validity after the first connection.
- **Service**: the shared connection settings come from the service, and its summary appears under the service field.
- After saving, the link and QR code are available from the row icons or the **Links** tab of the edit dialog.

See [Create user](../../users/create-user/) for details.

{{< /details >}}

{{< details title="What do the common user-form terms mean?" closed="true" >}}

<span id="faq-subscription-advanced"></span>

- **Auto Renew**: a new period starts automatically when time or quota runs out; the new period's quota and length are set in the same section.
- **Carry over remaining traffic**: in Auto Renew, unused traffic from the previous period moves into the new one.
- **Reset usage** in the renewal rule: usage is zeroed at renewal.
- **Periodic Usage Reset**: the user's usage is zeroed automatically daily, weekly, monthly, or annually; a limited user returns to active at the reset.
- **Revoke subscription**: old links are invalidated and a fresh link is issued.
- **Reset Usage**: the user's usage counters are zeroed.
- **Custom key**: you set the user's credential key yourself instead of using the generated one.
- **Other info**: group, tags, note, Telegram ID, and contact number; it does not affect the user's connection.

{{< /details >}}

{{< details title="Why does an expired or limited user still get a subscription?" closed="true" >}}

<span id="faq-placeholders"></span>

Because of [subscription placeholders](../../admin/subscription-placeholders/): when enabled for the user's service/admin, an expired, limited, or disabled user receives one dummy config named with your message (for example "Your traffic is finished") instead of the real configs. The client still refreshes successfully and the user reads the reason instead of seeing an unexplained connection error. Active and on-hold users are unaffected and keep receiving real configs. If you do not want this, turn placeholders off for that service; the subscription then simply contains no usable configs for those states.

{{< /details >}}

{{< details title="How do I test a config safely without affecting real users?" closed="true" >}}

<span id="faq-test-user"></span>

Create a dedicated test user in the same service, with a small data limit, a short expiry (or on hold), and a recognizable name and tag, then connect with its link and delete it afterwards. A test user is a real user: it counts toward user and traffic limits while it exists, and its traffic is recorded like anyone else's. The full recipe, including placeholder and on-hold examples and cleanup, is in [Sample and test users](../sample-users/).

{{< /details >}}

## Defaults

{{< details title="What does the Defaults tab in Settings do?" closed="true" >}}

<span id="faq-defaults"></span>

**Settings → Defaults** holds suggestions for *new* items only: new users, admins, nodes, hosts, and services. Existing records are never changed, and any value entered explicitly always wins over the default.

- **New users**: default services by priority (the first service the admin can access is pre-selected), data limit, expiry days or on-hold status and duration, usage-reset strategy, IP/speed limits, flow, group, tags, note, and automatic username generation.
- **New admins**: role (standard, reseller, or sudo — never full access), traffic limit mode, per-service limits, show-user-traffic, users/data/expiry limits, assigned services, require-2FA, group/tags, and default permissions per role.
- **New nodes**: port, API port, usage coefficient, data limit, note.
- **New hosts**: port, security, ALPN, fingerprint, SNI, host, path, allow-insecure, mux. Host defaults only pre-fill the host form; hosts are saved as a whole list, so the API does not fill them.
- **New services**: usage coefficient, hosts, and admins.

Only a full-access admin, or a sudo admin with the Settings permission, can view and change defaults. Values an admin is not allowed to set (for example an on-hold default for an admin without the create-on-hold permission, or a data limit outside their allowed range) are skipped for that admin instead of blocking creation. The same defaults are applied by the API when a create request omits the field, so bots and integrations get them too — except hosts, as noted above.

{{< /details >}}

{{< details title="I changed a default but existing users did not change. Why?" closed="true" >}}

<span id="faq-defaults-existing"></span>

Defaults are creation-time suggestions, not a policy that is re-applied. Changing a default affects only items created afterwards. To change existing users, edit them individually or use [Bulk actions](../../users/bulk-actions/); to change what every user in a service receives (hosts, order), edit the [service](../../admin/services/) or the [hosts](../../admin/hosts/) themselves.

{{< /details >}}

## Services, hosts, and MyHosts

{{< details title="Why does a service show Broken, and why do its users get no configs?" closed="true" >}}

<span id="faq-service-broken"></span>

**Broken** means the service has zero *enabled* hosts: none assigned, or every assigned host disabled or deleted. The host count in the service list counts enabled hosts only, so it can show `0` while disabled hosts are still assigned — those assignments are kept, and editing the service does not drop them. Enable one of its hosts or assign an enabled one and the badge clears. A service itself has no on/off status; see the [Status guide](../statuses/#service-broken) and [Services](../../admin/services/).

{{< /details >}}

{{< details title="I disabled a host. Who is affected?" closed="true" >}}

<span id="faq-host-disabled"></span>

Everyone whose subscription included that host: it stops being sent to users immediately, disappears from MyHosts lists, and no longer counts toward its services' host counts (which can make a service Broken if it was the only enabled host). Its service assignments and order are kept, so re-enabling restores it exactly. Disabled hosts are hidden in the host list until **Show inactive hosts** is ticked. Deleting is stronger: the host is removed from every service and MyHosts customization at once. See [Hosts](../../admin/hosts/).

{{< /details >}}

{{< details title="Can I create my own hosts in MyHosts?" closed="true" >}}

<span id="faq-myhosts"></span>

No. MyHosts is an overlay on the main hosts, not personal host creation: a standard or reseller admin with the **Customize own hosts (MyHosts)** permission can only rename, reorder, and hide existing hosts *for their own users*. Address, port, inbound, SNI, and every other connection setting stay as the main host defines them, other admins' users are unaffected, and a disabled main host cannot be brought back through MyHosts. Sudo and full-access admins do not have the page. See [MyHosts](../../admin/myhosts/).

{{< /details >}}

{{< details title="Why don't I see a host or inbound I know exists?" closed="true" >}}

<span id="faq-missing-host-inbound"></span>

Common causes, in order:

- The host is disabled and **Show inactive hosts** is off.
- Your role's section access does not include Hosts. The Hosts section is off by default for standard and reseller admins; a sudo or full-access admin must grant it in your permissions.
- The inbound is MTProto, Web or a DNS tunnel (MasterDNS, CottenDNS, VayDNS, dnstt, Slipstream, Soar): those never take hosts and do not appear in the host form's inbound selector.
- Inbound secrets are redacted for you: private keys, passwords, and PSKs are only returned to full-access admins and sudo admins with the Xray permission. The inbound itself still works and can still carry hosts.
- The host belongs to a service that is not assigned to you (MyHosts and service views only show your services).

See [Hosts](../../admin/hosts/), [Inbounds](../../admin/inbounds/), and [Admin roles](../../admin/roles/).

{{< /details >}}

## Routing and Xray

{{< details title="Which routing rule wins when several match?" closed="true" >}}

<span id="faq-routing-first-match"></span>

Rules are checked **in list order** and the **first matching rule wins**; later rules are not evaluated. The `#` number on each row is that real order, so put specific rules above general ones. Within one rule, every filled field must hold at the same time (AND), while several values in one field are alternatives (OR); an empty field matches anything, so a rule with every field empty at the top makes every later rule dead. If no rule matches, traffic uses the **default outbound**, which is the first outbound in the Outbounds list. One internal rule sending the `API_INBOUND` inbound to the `API` outbound is always injected at the front of the runtime config; it is not shown and does not affect user traffic. See [Xray core settings](../../admin/xray-core/).

{{< /details >}}

{{< details title="How do I disable a routing rule without deleting it?" closed="true" >}}

<span id="faq-routing-disabled-rule"></span>

Set `"enabled": false` on the rule in the rule dialog's JSON tab (or in the Routing Rules JSON) and save. The rule stays in the list with its fields intact but is skipped at runtime, and later rules can match instead. Editing a disabled rule in the form keeps the disabled flag; remove the flag (or set it to `true`) to enable it again. Remember the page-level **Save** is what applies changes to the target configuration.

{{< /details >}}

{{< details title="I edited Xray settings but nothing changed on the node. Why?" closed="true" >}}

<span id="faq-xray-save-apply"></span>

Dialogs and tabs on the Core Settings page only change the form. Nothing takes effect until you press the page-level **Save**, which validates and applies the configuration to the chosen target — the default configuration or one node's custom config. Check that the target selector points at the config you meant to edit, that the node is **Connected** (disabled and limited nodes receive no new config), and that invalid advanced JSON is fixed: the panel now refuses to save it instead of silently dropping it. See [Xray core settings](../../admin/xray-core/) and the [Status guide](../statuses/#node-statuses).

{{< /details >}}

## Admins, resellers, and permissions

{{< details title="Why is the Reseller role disabled or showing a lock screen?" closed="true" >}}

<span id="faq-reseller-premium"></span>

Resellers are a **Rebecca Premium** feature. In the free build the role is disabled in the admin dialog and marked "Coming soon", and there are no reseller pages. In Premium, resellers also need an active license key (**Settings → Panel → License**, then **Save and check**); without one, reseller pages show the premium lock screen and the reseller API answers `402`. Sub-admins keep working under their own limits in the meantime, but the reseller cannot create or manage admins and the shared pool is not enforced until the license is active again. See [Resellers](../../admin/resellers/) and [Admin roles](../../admin/roles/).

{{< /details >}}

{{< details title="Why can't I edit my own role, permissions, or limits?" closed="true" >}}

<span id="faq-self-edit"></span>

By design: self-editing is limited to your password, Telegram ID, and 2FA requirement. Role, permissions, services, and limits must be changed by another admin who is allowed to manage you. The same boundary applies when creating or editing others: granting the sudo role or the sudo-management permission requires already holding it (or being full access), and a sudo admin cannot manage another sudo admin's API keys by default, nor the keys of a 2FA-protected admin without the 2FA-management permission. See [Admins](../../admin/admins/).

{{< /details >}}

{{< details title="What can an API key do, and how many can I have?" closed="true" >}}

<span id="faq-api-keys"></span>

An API key (`rk_…`) authenticates as its admin, with exactly that admin's role, permissions, services, and limits — no more. Keys cannot create new keys, creating a key requires a normal signed-in session (not another key), and each admin can hold at most 20 keys; delete an unused one when you hit the cap. Treat a key like a password: anyone holding it can do everything the admin can do through the API. See [My account](../../admin/my-account/) and [API Docs](../../admin/api-docs/).

{{< /details >}}

{{< details title="An admin ran out of traffic or time. What happens to their users?" closed="true" >}}

<span id="faq-admin-limit-users"></span>

In **used-traffic** mode, the admin is auto-disabled (shown as Limited or Expired) and their active and on-hold users are disabled with them; users who were already disabled, limited, or expired keep their status. Raising the limit, extending the expiry, or resetting usage re-enables the admin and exactly the users that limit disabled. In **created-traffic** mode nobody is disabled; creating users and increasing a user's data are blocked instead. With **per-service limits**, exhausting one service disables only that admin's users in that service. Full-access admins are exempt from these limits. See the [Status guide](../statuses/#admin-statuses), [Admins](../../admin/admins/), and [Services](../../admin/services/).

{{< /details >}}

{{< details title="What is the difference between used-traffic and created-traffic limits?" closed="true" >}}

<span id="faq-traffic-modes"></span>

- **Used traffic**: the limit counts what the admin's users actually consume. Reaching it disables the admin (or, per-service, that service's users) until the limit is raised or usage reset.
- **Created traffic**: the limit counts the volume handed out when users are created or topped up, whether or not it is consumed. Reaching it blocks creating users and increasing data, but disables nobody. Deleting a user can credit volume back, subject to the delete-usage cap if one is set.

The mode is chosen per admin, or per service when per-service limits are on. See [Admins](../../admin/admins/) and [Services](../../admin/services/).

{{< /details >}}

## Nodes

{{< details title="A node is stuck on Connecting or Error. What do I check?" closed="true" >}}

<span id="faq-node-connecting"></span>

Read the node's message first — it names the failure. Then check, in order: the node service is installed and running (re-run the install command from the node dialog if unsure), the address and control/API ports are reachable in the chosen direction (master-to-node needs inbound reachability to the node; reverse node-to-master needs the Settings → Nodes listener reachable from the node), and the node is not **Disabled** or **Limited**, which receive no config. Editing connection settings puts the node back to Connecting while it re-syncs, so give it a moment after a change. The agent and Xray sub-statuses on the node page tell you whether the agent, the core, or both are down. See [Nodes](../../admin/nodes/) and the [Status guide](../statuses/#node-statuses).

{{< /details >}}

{{< details title="What does a Limited node mean, and how do I clear it?" closed="true" >}}

<span id="faq-node-limited"></span>

The node's recorded uplink + downlink reached its data limit, so it stopped receiving config and serving users. Raise the limit above current usage or clear it in the node dialog, or reset the node's usage; the node returns to Connecting and re-syncs. A node data limit is a safety cap on the server itself — it is separate from user quotas and admin limits, which keep counting normally. See [Nodes](../../admin/nodes/).

{{< /details >}}
