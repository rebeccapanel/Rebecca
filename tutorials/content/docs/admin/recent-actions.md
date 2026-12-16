---
title: "Recent Actions"
weight: 22
description: "Audit recent administrator changes — who changed what and when — inspect the before/after preview, and roll a change back while it is still possible."
adminOnly: true
---

The **Recent Actions** page, under **Monitoring & Logs** in the sidebar, is the panel's audit trail of administrator changes: who changed what, and when. Changes that were recorded with a snapshot can also be rolled back from here, as long as nothing newer touched the same resources.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/recent-actions">Open Recent Actions</a></p>

## What is recorded

Only actions performed by a signed-in admin (in the panel, or through an API key) are recorded. The recorded actions are:

| Area | Recorded actions | Rollback |
| --- | --- | --- |
| Xray configuration | Configuration updates and configuration mode changes. The **Change** preview and **Resource** badge name the part that changed, such as an outbound, a routing rule, or a DNS server. | Yes |
| Inbounds | Created, updated, and deleted inbounds. | Yes |
| Hosts | Host list updates for an inbound, and enabling or disabling a host. | Yes |
| Nodes | Node created, updated, enabled, disabled, or deleted; node usage reset; node certificate regenerated; and the runtime actions **Reconnected node**, **Restarted node core**, **Synced node configuration**, **Started node core update**, **Updated node geo files**, **Restarted node service**, **Updated node service**, and **Rebooted node host**. | No — history only |
| Admins | Admin created, updated, enabled, disabled, or deleted; admin usage reset; admin API key created or deleted. These rows are visible to full-access admins only. | No — history only |

User, service, group, and panel-settings changes are not recorded here, and neither are logins. A change that ends up identical to the previous state is not recorded either. Rolling an action back does not add a new row; the original row's status becomes **Rolled back**.

Repeated node runtime actions by the same admin — for example updating the service on several nodes at once — are merged into one row whose resource reads like `6 nodes`; **Details** lists them under **Affected nodes**.

## Step 1: Read the overview band

{{< panel-shot "monitoring-recent-actions" "Step 1: Recent Actions overview and table" >}}

1. **Recent Actions** is the total number of actions matching the current search and filters.
2. **Rollback available** and **Conflict** count those statuses among the rows on the current page.
3. The **Status filter** distribution breaks the current page down by all five statuses.
4. **Filtered** is the number of rows on the current page.

Because the status counts cover only the current page, they change as you page through the list; the total on the left is the filtered total across all pages.

## Step 2: Search and filter

1. Type in **Search actions, resources, or admins** to search the action, resource, resource name, and actor username. The search runs as you type.
2. The **Aa** button (**Match case**) makes the search case-sensitive, and the underlined **ab** button (**Match whole word**) matches whole words only. Both are off by default.
3. **All actions** filters by action type, **All resources** by resource type, and **All statuses** by rollback status. Each accepts several values at once; the action and resource lists contain only values that exist in the recorded history.
4. The date field limits the list to actions recorded on that one day. Clear it to see all days again.
5. The sort button opens **Sort by**: pick **Action**, **Resource**, **Change**, **Status**, **Actor**, or **Time**, then a direction. Choosing the same direction again, or **Clear sort**, removes the sorting.
6. **Refresh** reloads the list. The page does not refresh itself automatically, so use **Refresh** after another admin makes a change.

Changing the search, a filter, or the day returns you to the first page and closes any open **Details**.

## Step 3: Read the table

Rows are newest first. Each row shows:

| Column | What it shows |
| --- | --- |
| **Action** | What happened, such as **Created inbound**, **Updated host**, **Disabled node**, or **Restarted node core**, with an icon for the kind of operation. |
| **Resource** | A badge with the resource type — **host**, **node**, **inbound**, **Xray configuration**, **admin**, and so on — and the resource name or key under it, such as an inbound tag, a node name, or an admin username. |
| **Change** | A one-line preview of the first changed value: the old value struck through, an arrow, and the new value, with the difference in parentheses when there is one. `—` means there is no single value to preview; open **Details**. |
| **Status** | The rollback status (see the status table below). |
| **Actor** | The username of the admin who made the change, with how they were authenticated under it: `session` for the panel, `jwt` for a token, or `api_key` for an API key. |
| **Time** | When the action was recorded, as `YYYY-MM-DD HH:mm`. This column is hidden on narrower screens. |

**Details** is always available. **Rollback** appears only on rows whose status is **Rollback available**.

At the bottom, **Items per page** chooses 10, 20 (the default), 30, 50, or 100 rows per page; the choice is remembered in your browser. Page numbers move between pages.

## Step 4: Inspect a change

Click **Details**, or click the row itself, to expand the **Change preview** under it. Click again to collapse it. Depending on the action, the preview contains:

{{< panel-shot "recent-actions-change-preview" "Change preview with before and after values" >}}

1. **Changed values**: each changed field with its old value struck through, an arrow, the new value, and the difference when there is one — for example an admin's **Data limit** or a node's **Name**.
2. **Affected nodes**: badges naming every node a grouped node action touched.
3. **Changed paths**: badges naming the configuration parts that changed, such as **Servers**, **Rules**, or **SNI**.
4. **Before** and **After**: read-only copies of the affected configuration before and after the change, with the changed lines highlighted. Secret values such as passwords, private keys, and tokens are shown as `[redacted]`.

Two kinds of rows have no preview to expand:

- **History only** rows show **This activity is recorded for history and cannot be rolled back.**
- **Expired** rows show **The rollback snapshot has expired; only the action metadata remains.**

If the preview cannot be loaded, the expanded area shows **Recent actions could not be loaded.**

## Step 5: Roll a change back

1. Find the row and open **Details** first; check the **Changed values**, **Changed paths**, and the **Before**/**After** preview so you know exactly what will be restored.
2. Click **Rollback**. It is offered only while the status is **Rollback available**.
3. Confirm **Restore the state from before this action? Rollback is stopped if a newer change touched the same resources.**
4. The panel restores the earlier state and the row's status becomes **Rolled back**.

If a newer change touched the same resources, the rollback is stopped instead of overwriting that change, and an error under the preview lists the conflicting paths. In that case, undo the newer change first, or re-apply the wanted state manually. A failed rollback can also report that the restored configuration would be invalid; the error message says why.

{{< callout type="warning" >}}
Rollback restores the whole recorded state of the affected resources, not a single field. Review the preview before confirming, especially for Xray configuration and host changes that affect many users at once.
{{< /callout >}}

## Statuses

| Status | Meaning |
| --- | --- |
| **Rollback available** | The snapshot is present and the earlier state can be restored now. |
| **Rolled back** | The action was already undone from this page. |
| **Expired** | The rollback snapshot is older than its lifetime and was deleted; only the row's metadata remains. |
| **Conflict** | A newer change touched the same resources, so restoring would overwrite it. In practice you meet this as the error shown when a rollback attempt is stopped. |
| **History only** | The action was recorded for the audit trail and has no snapshot, so it cannot be rolled back. Node and admin actions are always in this group. |

## How long actions are kept

A rollback snapshot is kept for 30 days; after that it is deleted and the row becomes **Expired**. The history rows themselves are kept for 90 days and at most the newest 1000 rows, whichever limit is reached first — except admin actions, which are exempt from both limits and are kept indefinitely. Cleanup runs when a new action is recorded, so an old row can remain visible until the next recorded change.

## Who can see this page

The page is available to full-access admins, and to sudo admins who hold the **Xray** sudo scope. Everyone else does not see the sidebar entry, and opening the page directly shows **You don't have permission to view recent actions.** Sudo admins see all rows except admin actions: rows about admins — including their creation, limits, and API keys — are shown to full-access admins only, in the list, the filters, and the details. If no actions are recorded yet, the table shows **No recent actions are available.**
