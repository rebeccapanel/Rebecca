---
title: "Services"
weight: 4
description: "Group hosts into a service, assign admins and per-service limits, order hosts, and manage users per service."
adminOnly: true
---

A **service** is a shared plan: an ordered set of hosts, assigned to specific admins, that users are placed into. A user belongs to exactly one service, and the service decides which hosts — and therefore which inbounds and protocols — the user's subscription contains. There is no manual inbound selection per user any more: to change what a user receives, move the user to another service or change the hosts of their service. For example, you can create one service per country, per protocol mix, or per sales plan, and reuse the same host in several services.

Creating, editing, and deleting services, resetting their usage, editing per-admin limits, and creating or deleting a service inbound all require the **Sudo** or **Full access** role. The **Services** section permission (`sections.services`) only controls whether the page opens in the panel: a standard or reseller admin who has it sees the services assigned to them and can open **View**, but saving changes is rejected. Sudo and full-access admins see every service; other admins see only the services assigned to them.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/services">Open Services</a></p>

## Step 1: The service list

The band at the top summarises all services you can see: how many services there are and their total host count, how many services have hosts and how many are **Broken** (no enabled host), the user distribution over the largest services, and the total **Usage** with the **Lifetime** usage under it. A broken service produces no configs for its users, so fix it by adding or re-enabling a host (Step 4).

{{< panel-shot "services-list" "Step 1: The service list" >}}

1. **Search services** filters by service name. The refresh button reloads the list, and the pager under the table controls how many services are shown per page.

2. Each row shows the service **ID**, **Name** and description, the **Hosts** count (enabled hosts only), the **Users** count (deleted users are not counted), **Usage**, and on wide screens the **Lifetime** usage. A **Broken** badge marks a service with no enabled host. Clicking a row expands it with the description, the default usage coefficient, the user and host counts, and both usage figures.

3. **New Service** opens the create dialog (Step 2).

4. The row actions are **Edit** (Step 5), **View** (Step 6), **Reset usage**, and **Delete** (Step 8). **Reset usage** asks for confirmation, then zeroes the service's usage counter and every assigned admin's usage counter for this service, and re-checks their limits — users who were disabled only because that admin's limit for this service was exhausted are enabled again. Lifetime usage and the users' own usage are not touched.

## Step 2: Create a service — Details

The **Create Service** dialog has three tabs: **Details**, **Admins**, and **Hosts**. Fill in all three, then click **Create**; nothing is saved before that.

{{< panel-shot "services-create-dialog" "Step 2: Create a service — Details" >}}

1. **Name** is required, must be unique, and can be up to 128 characters. Emoji shortcodes are supported. **Description** is optional, up to 256 characters, and is shown under the name in the list.

2. **Default admin usage coefficient** (default `1`, allowed `0.01`–`100`) scales how much of this service's traffic is charged to its admins. The charge for an admin is the user's usage × the node coefficient × the inbound coefficient × this coefficient; the user's own usage and the service usage are not scaled by it. You can override it per admin (Step 7); leaving the per-admin value on **Default** uses this service value.

3. {{< edition "premium" >}} **Wallet price per GB (Credit)** appears when editing an existing service in Rebecca Premium: the wallet price of one gigabyte on this service, empty means free. It is the same value as on the [Wallet](../wallet/) page.

4. **Service inbound** shows **Not created** while creating, because its tag contains the service ID, which does not exist yet. Save the service first, then create the inbound from the edit dialog (Step 5).

## Step 3: Assign admins

On the **Admins** tab, tick the admins who may work with this service. **Select all admins** ticks or clears everyone, the badge shows how many of all admins are selected, and the search box filters by username.

{{< panel-shot "services-admins-tab" "Step 3: Assign admins" >}}

Assignment is what gives a standard or reseller admin access to a service: they can create and manage their users in it, it appears in their service list, its hosts appear in their [MyHosts](../myhosts/), and it becomes a scope they can configure in [Subscription placeholders](../subscription-placeholders/) if they have that permission. Sudo and full-access admins already see all services, so assigning them is only needed if you want a per-admin limit row for them (Step 7); full access always bypasses those limits.

This is the same assignment as the **Services** selector in the admin dialog (see [Admins](../admins/)); changing it in either place changes the same link. A newly assigned admin starts with a fresh limit row: used-traffic mode, no data or users limit, user traffic visible, delete cap off, and the service's default usage coefficient.

{{< callout type="warning" >}}
Unticking an admin and saving deletes their link to the service, including their per-service usage counter and limits for it. Their existing users stay in the service and keep working, but the admin can no longer manage users in this service. Re-assigning the admin later starts again from the fresh defaults above — the old limits and counter do not come back.
{{< /callout >}}

## Step 4: Assign and order hosts

On the **Hosts** tab, click a host under **Available Hosts** to add it to **Selected Hosts**, and use the trash button on a selected host to remove it. The search box filters the available hosts by remark, inbound tag, and protocol. A service must contain at least one host; saving with none selected is rejected.

{{< panel-shot "services-hosts-tab" "Step 4: Assign and order hosts" >}}

1. Only enabled hosts can be added; a disabled host does not appear under **Available Hosts**. If a host already in the service is disabled later, it stops counting in the **Hosts** column, is not delivered to users, and the service is **Broken** if it was the only enabled host.

2. The selected order is the order users receive the hosts in their subscription. Drag a host by its handle, or use the move-to-top, move-up, and move-down buttons. Two exceptions can change the final order for a specific admin's users: the admin's own [MyHosts](../myhosts/) order wins over the service order, and a subscription setting that reverses config order reverses the whole list.

3. The inbounds a user gets are derived from these hosts: every distinct inbound tag among the service's enabled hosts becomes one of the user's inbounds, grouped by protocol. Adding the first host of a new inbound gives every user of the service a client on that inbound; removing the last host of an inbound removes it from their configs. Editing a host itself (address, port, SNI, and so on) is done on the [Hosts](../hosts/) page and applies to every service containing it.

4. The same host can be in several services at once, with a different position in each. Removing a host from this service does not delete the host and does not affect the other services.

## Step 5: Edit a service and its service inbound

**Edit** opens the same three-tab dialog with the service's current values; **Save changes** stores them. Renaming a service is safe — users, admins, and hosts stay linked by ID — but the new name must still be unique. Changing hosts or their order affects the subscription of every user in the service on their next fetch, and changing the admin selection has the effects described in Step 3.

{{< panel-shot "services-edit-dialog" "Step 5: Edit a service and its service inbound" >}}

The **Service inbound** card manages the service's dedicated inbound, tagged `setservice-<service_id>` (for example `setservice-1`), with the status **Created** or **Not created**:

1. **Create inbound** creates it with Shadowsocks defaults on a free port. **Delete inbound** removes it again; deletion is refused while any host uses the tag.

2. Its only job is auto-assignment: when a user is created or edited through the API or a legacy client with only this tag selected as the inbound and no service chosen, the panel assigns this service automatically. The exact rules are in [Service inbound auto-assign](../service-auto-inbound/).

3. Keep it without hosts: do not create hosts for the `setservice-*` tag and do not add such a host to a service. It is not a way to give users an extra config.

## Step 6: View a service — admins and hosts

**View** opens the service detail under the list, with the user count and two tabs. The **Hosts** tab lists the service's enabled hosts in saved order, with remark, protocol and inbound tag, address, port, and position. The **Admins** tab lists every assigned admin with their usage against their limit for this service.

{{< panel-shot "services-detail-admins" "Step 6: View a service — admins and hosts" >}}

On wide screens the admin rows can be edited inline: traffic mode, data limit, users limit, delete cap, usage coefficient (Default or Custom), and the two checkboxes save as soon as you change them. Each row also has **Edit limits**, which opens the same fields as a dialog, and **Reset deleted-user usage**, which zeroes that admin's deleted-user counter for this service (it is disabled while the counter is already zero).

## Step 7: Per-service traffic limits

Each assigned admin has a limit row for the service. The row always tracks the admin's usage in the service and carries the usage-coefficient override, but its data and users limits are only enforced when **Use per-service traffic limits** is switched on for that admin in the admin dialog (see [Admins](../admins/)). With that switch off, the admin's global data and users limits apply instead, across all their services together. Full access always bypasses these limits.

| Field | Meaning |
| --- | --- |
| **Traffic mode** | **Used traffic** counts what the admin's users in this service actually consumed (charged with the coefficient from Step 2); **Created traffic** counts the total volume the admin has given to those users |
| **Admin usage coefficient** | Empty, or **Default** in the table, uses the service default; a custom value (`0.01`–`100`) replaces it for this admin only |
| **Data limit (GB)** | The limit for the chosen mode; empty means unlimited |
| **Users limit** | The most active and on-hold users the admin may have in this service; empty means unlimited |
| **Admin can view user traffic** | In created-traffic mode, whether the admin sees their users' usage figures for this service |
| **Limit delete by user usage** + **Max deletable user usage (MB)** | The delete cap for this service: with it on, the admin cannot delete a user of this service whose usage exceeds the cap, which prevents freeing created-traffic quota by deleting heavy users |

What happens when a limit is reached, with per-service limits on:

- **Used-traffic data limit:** only that admin's active and on-hold users **in this service** are disabled; their users in other services keep working, and the admin is not disabled. Raising the limit, or resetting the service usage (Step 1), enables those users again automatically.
- **Created-traffic data limit:** nothing is disabled; instead, creating users and increasing a user's data in this service are blocked until the limit is raised. The admin must also always create users inside an assigned service in this mode.
- **Users limit:** creating another user in this service is blocked while the count of active and on-hold users is at the limit.

The same fields can also be set from the admin dialog, where each assigned service gets its own limit card; both places edit the same row. Note that switching on **Limit delete by user usage** for an admin who does not have the **Delete user** permission grants them that permission, so check the admin's permissions afterwards.

## Step 8: Users in a service, and deleting a service

Every user must be assigned to a service when created; an admin can only place users in services assigned to them (sudo and full-access admins can use any service). Moving a user to another service — in the edit-user dialog, or in bulk with the change-service action — immediately changes their hosts and inbounds to the new service's, and their future usage is recorded under the new service and the owner's limit row there. Their data limit, expiry, and usage so far do not change.

**Delete** opens a dialog that cannot be undone:

{{< panel-shot "services-delete-dialog" "Step 8: Users in a service, and deleting a service" >}}

1. **Unlink all admins automatically** is pre-ticked when admins are assigned. If you untick it, deletion is refused until the admins are unlinked first. Unlinking deletes each admin's limit row and usage counter for this service.

2. If the service has users, choose **Delete linked users with the service** or **Transfer users to another service** and pick the **Target service**. Transfer is the default. Transferred users keep their owner, limits, and usage, but receive the target service's hosts and inbounds — check that the target is the plan you intend, and that the users' owners are assigned to it if they still need to manage those users. Deleted users are removed from the nodes and cannot be restored from the panel.

3. The service's host assignments are removed; the hosts themselves, and their place in other services, are untouched.

{{< callout type="warning" >}}
Deleting a service also tries to delete its `setservice-<service_id>` service inbound automatically. If that cleanup fails it is only logged and the service deletion still succeeds, so check Xray inbounds afterwards and remove any leftover marker tag manually.
{{< /callout >}}

## How services affect other features

| Feature | Effect of the service assignment |
| --- | --- |
| **Users** | The service decides the user's hosts, inbounds, and protocols; usage is recorded under the service and the owner's limit row in it |
| **Hosts** | A host reaches users only through the services containing it; its position in each service is independent |
| **Admins** | Assignment grants a standard/reseller admin access to the service and creates their limit row; see [Admins](../admins/) |
| **MyHosts** | A non-global admin can rename, reorder, and hide the enabled hosts of their assigned services for their own users; see [MyHosts](../myhosts/) |
| **Subscription placeholders** | Placeholder messages are scoped per service: a service default plus optional per-admin overrides for admins assigned to it; see [Subscription placeholders](../subscription-placeholders/) |
| **Wallet** | In Premium, each service has its own price per GB; see [Wallet](../wallet/) |

## Freeze time

**Freeze time** on the Services page (full access only) stops the expiry clock for the **whole panel** or for **one service**. When the freeze ends, the time it lasted is added back to everyone who still had time left when it started, so they continue with the same remaining days. A banner shows that a freeze is running.

| Mode | Expiry | Connection |
| --- | --- | --- |
| **Time only** | Does not count down | Users stay active and can connect |
| **Full freeze** | Does not count down | Users are removed from the nodes until the freeze ends |

- A panel freeze also covers admin expiry. A service freeze covers only the users of that service.
- Admins can still sign in and manage users during either mode. A user created or renewed during the freeze gets back only the time from that moment on.
- End a freeze with **End and give time back**, or set **Automatic end** when starting it.
- A panel freeze cannot run together with service freezes; each service can have one running freeze.
- Users who had already expired when the freeze started are not changed. Traffic limits still apply while frozen.
- A service freeze is settled by the service a user is in when it ends. Avoid moving users between services while one is running.

## Checklist

1. The service has at least one enabled host and is not marked **Broken**, and the host order is the order users should see.

2. Only the admins who need the service are assigned, and any admin you unassigned no longer needs to manage their users in it.

3. For admins with per-service limits on, each assigned service has the intended data limit, users limit, traffic mode, and coefficient.

4. If you use the service inbound for auto-assignment, it is **Created** and has no hosts; if you do not use it, it can stay **Not created**.

5. Before deleting a service, decide where its users go and delete its service inbound first.
