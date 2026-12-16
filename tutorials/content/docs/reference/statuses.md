---
title: "Status guide"
weight: 2
description: "Every user, admin, node, service, and host status: what it means, its color, and how it changes."
---

<span id="statuses"></span>

Statuses are not all the same kind of thing. A **user** and a **node** have a stored status that the panel moves between states; an **admin** has a stored status plus derived expired/limited labels; a **host** is simply enabled or disabled; and a **service** has no status at all, only a **Broken** warning. This page covers all five so a label in one list is never read with another list's meaning.

| Entity | Statuses you can see | Where |
| --- | --- | --- |
| User | Active, On Hold, Limited, Expired, Disabled | [Users](../../users/), status summary and row badge |
| Admin | Active, Expired, Limited, Disabled | [Admins](../../admin/admins/), overview band and filters |
| Node | Connected, Connecting, Error, Limited, Disabled | [Nodes](../../admin/nodes/), node list and node page |
| Service | No status; **Broken** badge when it has no enabled host | [Services](../../admin/services/) |
| Host | Active, Inactive | [Hosts](../../admin/hosts/), host list |

Deleted users, admins, and nodes also exist in the database with a `deleted` status, but they are hidden from every list and count; deleting is a soft delete, not an erasure of the record.

## User statuses {#user-statuses}

Every user is in one of five statuses at any moment. The summary at the top of the Users page counts the users in each status, and clicking a count filters the table to that group:

{{< panel-shot "reference-status-summary" "reference-status-summary" >}}

1. **Total** and **Online**: all users, and how many are connected right now. Online is presence, not a sixth status: it means activity was seen in the last few seconds, and an online user is still counted under their real status (usually Active).
2. **Users by status**: the counts of active, expired, limited, on-hold, and disabled users.

| Status | Value | Color | Can connect? | How it is entered | How it leaves |
| --- | --- | --- | --- | --- | --- |
| Active | `active` | Green | Yes | Created active, first connection of an on-hold user, quota/time fixed, re-enabled | Quota reached, date passed, disabled, deleted |
| On Hold | `on_hold` | Purple | Yes — the first connection activates it | Created or renewed with **On Hold** | First connection (or an API-set on-hold timeout), disabled, deleted |
| Limited | `limited` | Red | No | Used traffic reaches the data limit | Quota added, usage reset, periodic reset, auto-renew/next plan |
| Expired | `expired` | Orange | No | Expiry date passes | Time added, auto-renew/next plan |
| Disabled | `disabled` | Gray | No | Disabled by an admin, or automatically by an admin/service limit | Enabled again, or the limit that disabled it is lifted |
| Deleted | `deleted` | Gray, hidden | No | Deleted by an admin, bulk delete, or auto-delete | Never shown again; the username can be reused |

When both the quota and the date have run out, the user shows as **Limited**: limited takes precedence over expired, so fixing only one of the two does not reconnect them.

### On Hold {#status-on_hold}

`on_hold`

The account exists but the user has not connected yet. The dialog notice says: "This user is on hold; the timer starts on first connection." In the table, the expiry column shows **∞** for this user, because there is no end date yet.

- On the first connection the status becomes active and the validity counts from that day; connecting late costs nothing. The **Expires in (days)** value is the validity *after* that connection, not a deadline to connect by.
- An on-hold timeout can also be set through the API (`on_hold_timeout`); when it passes, the user activates even without connecting. The panel form does not expose this field.
- Suited to handing over the account and link in advance. See [On-hold user](../../users/on-hold/).

### Active {#status-active}

`active`

The user is in normal use; usage, expiry, and connections are tracked.

- Add quota or time, or reset usage, whenever needed; see [Renew user](../../users/renew-user/).
- To pause access without deleting the account, disable the user.
- If an **Auto Renew** rule or next plan is configured, reaching the quota or the date starts the new period instead of landing in Limited or Expired.

### Limited {#status-limited}

`limited`

The user has reached the data cap and cannot connect. The dialog notice says: "Data limit reached; reset or increase the quota to reconnect."

- Adding quota or resetting usage reconnects the user; flipping the status alone does not fix an exhausted quota.
- A **Periodic Usage Reset** (daily, weekly, monthly, annually) also returns a limited user to active when the reset comes due.
- If the time has also run out, the user shows as limited: limited takes precedence over expired, so both the quota and the time must be fixed.
- To prevent a repeat, configure **Auto Renew** in the user form.
- With [subscription placeholders](../../admin/subscription-placeholders/) enabled, the client receives one dummy config carrying your limited message instead of the real configs.

### Expired {#status-expired}

`expired`

The end date has passed and the user cannot connect. The dialog notice says: "This user's time has expired. Add more time to restore access."

- Adding time or moving the end date forward reconnects the user; resetting usage alone does not fix elapsed time.
- If the account sat unused for a long time, revoke the subscription before handing it over again so old links stop working.
- Expired users can be removed automatically after a grace period when auto-delete is configured; see [Bulk actions](../../users/bulk-actions/).
- With placeholders enabled, the client receives the expired dummy config instead of real configs.

### Disabled {#status-disabled}

`disabled`

The user cannot connect. The dialog notice says: "This user is disabled. Enable the switch next to the username field." A user becomes disabled in three ways, and the way matters for how they come back:

- **Manually**, by an admin: turn on the switch next to the username in the edit dialog, or use the enable action in the row menu, to reactivate. The switch is on only for an active user; if the quota or time ran out while the user was disabled, enabling lands in limited or expired instead of active.
- **By an admin limit**: when the owning admin's own expiry or used-traffic limit is exhausted, that admin is disabled and their active and on-hold users are disabled with them. Raising the limit or resetting usage re-enables the admin and exactly those users automatically — users who were already disabled manually stay disabled.
- **By a per-service limit**: when an admin's used-traffic limit for one service is exhausted, only that admin's active and on-hold users *in that service* are disabled; the admin and their users in other services keep working. Raising that limit, or resetting the service usage, enables those users again.

Disabling is not deleting: the account, usage, and links remain. With placeholders enabled, a disabled user receives the disabled dummy config.

## Admin statuses {#admin-statuses}

An admin's stored status is only **active**, **disabled**, or **deleted** (hidden). The **Expired** and **Limited** labels in the Admins overview and filters are derived from the admin's expiry date and data limit, so an admin can be stored as disabled *because* they expired or ran out of traffic. Full-access admins are exempt from expiry and data-limit disabling.

| Label | Color | Meaning | What happens |
| --- | --- | --- | --- |
| Active | Green | Within expiry and limits | Normal sign-in and user management |
| Expired | Orange | Expiry date passed (or disabled for that reason) | Admin is auto-disabled; their active/on-hold users are disabled with them |
| Limited | Red | Data limit reached (or disabled for that reason) | Same as expired, for traffic instead of time |
| Disabled | Gray | Disabled manually, or by one of the limits above | Cannot sign in or manage users until re-enabled |

- The panel re-checks admin limits continuously. When an expired/limited admin's limit is raised or usage is reset, the admin and the users disabled by that limit are re-enabled automatically; a manually disabled admin stays disabled until an admin with permission enables them.
- In **created-traffic** mode the data limit behaves differently: reaching it disables nobody — instead, creating users and increasing a user's data are blocked until the limit is raised. The auto-disable described above is the **used-traffic** mode.
- With **per-service limits** on, exhausting one service's used-traffic limit disables only the users in that service; the admin's own label does not become Limited and they keep working in other services.
- A disabled or expired admin's users keep their own statuses except for the active/on-hold users disabled alongside the admin, as described under [Disabled](#status-disabled).

See [Admins](../../admin/admins/) and [Admin roles](../../admin/roles/) for who may disable or re-enable whom. An admin cannot raise their own role, permissions, or limits: self-editing is limited to password, Telegram ID, and the 2FA requirement.

## Node statuses {#node-statuses}

A node reports a main status plus two sub-statuses on its page: the **agent** status (the node service) and the **Xray** status (the core on that node).

| Status | Value | Color | Meaning | Typical next step |
| --- | --- | --- | --- | --- |
| Connected | `connected` | Green | Agent reachable and config applied | None |
| Connecting | `connecting` | Orange | New node, reconnect requested, or connection settings changed | Wait; check the install command and ports if it stays |
| Error | `error` | Red | The agent could not be reached or a sync failed; the message says why | Read the message, check the node service, then reconnect |
| Limited | `limited` | Red | Node uplink + downlink reached the node's data limit ("Data limit reached") | Raise or remove the data limit, or reset node usage |
| Disabled | `disabled` | Gray | Disabled by an admin; config is not pushed | Enable it again when needed |
| Deleted | `deleted` | Hidden | Node deleted | — |

- A new node starts as **Connecting** and becomes Connected after the first successful sync. Editing connection settings (address, ports, proxy, custom Xray config) also returns a node to Connecting while it re-syncs; a disabled or limited node is not reconnected by such edits.
- **Limited** is entered automatically when recorded usage reaches the node's data limit. Raising the limit above current usage (or clearing it) returns the node to Connecting and it re-syncs; resetting node usage does the same.
- **Disabled** and **Limited** nodes receive no new config and serve no users until they leave that state; existing host entries pointing at their inbounds stay in place.
- Agent sub-status: `connected`, `degraded` (reachable but reporting a problem, with a message), `error`, or `unknown` (never reported). Xray sub-status: `running`, `stopped`, or `unknown`. A node can be Connected with Xray stopped — for example when it has no inbounds to run yet.
- Asking to reconnect an error/connecting node sets it back to Connecting; there is no way to set Connected by hand.

See [Nodes](../../admin/nodes/) for install directions (master-to-node and reverse node-to-master) and recovery.

## Service state: Broken {#service-broken}

A service has no status field and cannot be enabled or disabled. The one state it shows is the red **Broken** badge, which means the service currently has **zero enabled hosts** — either no hosts were assigned, or every assigned host is disabled or was deleted. Users in a broken service receive no configs from it, whatever their own status is.

- The **Hosts** count in the service list counts enabled hosts only, so a service can show `0` hosts while disabled hosts are still assigned to it; those assignments are kept and count again when the host is re-enabled.
- Fix it by assigning an enabled host or re-enabling one of its hosts; see [Services](../../admin/services/) and [Hosts](../../admin/hosts/).
- Deleting a service is separate: its users are either moved to another service or deleted with it, and admins must be unlinked first when the panel asks.

## Host states {#host-states}

A host is **Active** (green) or **Inactive** (red, `is_disabled`). There is no other host status.

- An inactive host keeps its service assignments and order but is never sent to users, does not count in a service's host count, and cannot be added to a service until it is enabled again. Editing a service does not drop its disabled hosts.
- Disabled hosts are hidden in the host list until **Show inactive hosts** is ticked; the overview counts always include them.
- MyHosts cannot resurrect a disabled host: it disappears from a standard/reseller admin's MyHosts list until a sudo or full-access admin enables it again. See [MyHosts](../../admin/myhosts/).
- Prefer disabling over deleting when a host may return: deleting removes it from every service and every MyHosts customization at once.
