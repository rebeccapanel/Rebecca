---
title: "Bulk actions"
weight: 6
description: "Create many users at once, edit or delete a group of users, and change standard admin permissions in one place."
---

**Bulk Actions** applies one change to many users. The page has four tabs: **Create**, **Edit**, **Delete**, and **Admin permissions**. You see only the tabs your account permissions allow.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/bulk-actions">Open Bulk Actions</a></p>

## Step 1: Create users in bulk

{{< panel-shot "users-bulk-create" "Step 1: Create users in bulk" >}}

1. **Usernames**: choose how names are made. **Numbered sequence** builds them from a **Prefix**, **Suffix**, **Starts at**, **Count**, and **Number width**; for example, `user001` to `user010`. **Username list** takes exact names, and duplicates are removed before submission.

2. **Shared user settings**: these values apply to every user in the run. **Service** is required; **Initial status** can be **active** or **On hold**, and the **Data limit** (GB; 0 means unlimited), **Validity** (days from now, or days after first connection for on-hold users; 0 means unlimited), **IP limit** (0 means unlimited), **Traffic reset**, and **Auto-delete after** (days after expiry or limitation; 0 disables it) are set here too.

3. **Note template**: the shared note for all created users; `{username}` in it is replaced with each user's name.

4. **Preview** shows the generated names, and the **Settings** summary shows what every new user will receive. Names that are invalid or already exist are flagged in the preview and will fail; fix or remove them first. After checking, click **Create {{count}} users**. One run creates at most 500 users.

5. After the run, the **Operation results** dialog reports how many succeeded and failed, with **Copy all subscription links** and **Copy all configs** to hand over right away, plus copy and QR buttons per user. If the run was a mistake, **Delete created users** deletes only the users this run created, after confirmation.

## Step 2: Edit users in bulk

{{< panel-shot "users-bulk-edit" "Step 2: Edit users in bulk" >}}

1. **Who**: first choose who the change applies to. An empty field adds no filter: **Scope** (**My users**, **All users**, or one admin — sudo and full-access only; other admins always act on their own users), **Service scope**, **Group**, **Tags**, **Exact usernames** (one per line or comma-separated, up to 500), **No connection for (days)**, **Status age (days)**, **Created at least (days) ago**, and **Status scope** with Active, On hold, Limited, Expired, and Disabled chips. Only **Active** is selected by default, so widen it when the targets include other statuses. The **Scope** summary card restates the exact selection, and every action below asks you to confirm with that scope before it runs.

2. **Expiration dates**: **Add days** and **Subtract days** add or remove a fixed number of days from every target's expiry; **Multiply Days** and **Divide Days** multiply or divide the remaining time by the factor you enter.

3. **Usage and traffic**: **Add traffic** and **Subtract traffic** add or remove a fixed amount in **Gigabytes** from the data limit; **Multiply Traffic** and **Divide Traffic** multiply or divide the data limit by the factor you enter.

4. **Change users' service**: pick the target service and click **Move to service** to move every target to it.

5. **Status**: **Enable users** or **Disable users** enables or disables every target at once.

6. **Group and tags**: pick a **Move to group** target and click **Move to group**, or click **Remove from group** to clear the group; update tags with **Add tags** and **Remove tags** (at least one tag must be entered first).

7. **Cleanup expired or limited**: deletes users who have stayed expired or limited for the entered **Days since status change**; choose **Expired users**, **Limited users**, or both.

8. **Recent runs** shows the results of the actions you have run in this session.

{{< callout type="warning" >}}
Changes on this tab apply to every targeted user and cannot be undone. Recheck the **Who** targeting and the values before each action; an empty targeting field means that filter does not apply, so the scope can be wider than you intended.
{{< /callout >}}

## Step 3: Delete users in bulk

Deleted users cannot be restored. Choose targets either by exact names or by conditions:

{{< panel-shot "users-bulk-delete-conditions" "Step 3: Delete users in bulk" >}}

1. **Exact usernames**: only the usernames you enter are deleted.

2. **Conditions**: every selected condition must match at the same time. Conditions include **Status age** (minimum days in the current status), **Statuses**, **Last connection**, and **Account age**.

3. Click **Preview matching users** first and check the count of targets; if more than 500 users match, the delete is blocked and you must narrow the conditions.

4. The delete button shows the exact count, as **Delete {{count}} users**. Tick the confirmation checkbox for deleting that many users, then run the delete.

## Step 4: Standard admin permissions

{{< panel-shot "users-bulk-admin-permissions" "Step 4: Standard admin permissions" >}}

1. **Standard admin permissions**: twelve permission switches select what to change for every standard admin: **Create users**, **Delete users**, **Reset usage**, **Periodic usage reset**, **Revoke subscriptions**, **Create on hold**, **Unlimited data**, **Unlimited expire**, **Next plan**, **Advanced actions**, **Set flow**, and **Custom key**. The first five are selected by default. Flipping a switch only changes the selection — nothing is applied yet.

2. **Disable selected** turns the selected permissions off for all standard admins, and **Restore defaults** returns the selected permissions to their default values. Both buttons stay disabled until at least one permission is selected, and the result reports how many standard admins were updated.

Only standard admins are changed from this tab; sudo, full-access, and reseller admins keep their own permissions.

## Tabs and who sees them

The page has four tabs; a tab is hidden without its permission, and locked user management replaces Create/Edit/Delete with the lock notice while **Admin permissions** stays usable.

| Tab | Permission | Purpose |
| --- | --- | --- |
| **Create** | Create users | Create up to 500 users with shared settings. |
| **Edit** | Advanced actions | Filtered expiry/traffic/status/service/group/tag changes and cleanup. |
| **Delete** | Delete users | Delete by exact usernames or by conditions, with preview. |
| **Admin permissions** | Admin-management edit | Switch standard-admin permissions on/off in bulk. |

## Bulk Create fields

| Field | Rules |
| --- | --- |
| **Numbered sequence** / **Username list** | Sequence: **Prefix** (default `user`), **Suffix**, **Starts at** (1), **Count** (10, max 500), **Number width** (3, max 8) — for example `user001`…`user010`. List: exact usernames, one per line or comma-separated, duplicates removed, max 500. |
| **Service** | Required; only services with hosts and not broken are listed. |
| **Initial status** | **Active** or **On hold**. |
| **Data limit** | MB/GB/TB amount; empty/`0` = unlimited. |
| **Validity** | Days: from creation for Active (`0` = unlimited), after first connection for On hold (must be > 0). Active expiry is creation moment + days, not end of day. |
| **IP limit** | `0` = unlimited. No speed limit, group, tags, Telegram/contact, Auto Renew, or custom key in bulk create. |
| **Traffic reset** | Periodic reset strategy; disabled without a data limit or the periodic-reset permission. |
| **Auto-delete after** | Days after the user becomes Expired or Limited; `0` disables. |
| **Note template** | Note for every created user; `{username}` is replaced per user. |

The preview lists the first 40 usernames, marks invalid names, and warns about names that already exist; invalid names block **Create {{count}} users**, existing names do not — those creations fail individually and the rest still run, one by one in order. The results card reports success/failure per user with copy-subscription, copy-configs, and QR for successes, **Copy all subscription links** / **Copy all configs** for the created users, and (with delete permission) deleting this run's created users after a confirmation listing the first names.

## Bulk Edit: who is targeted

The **Who** card builds the target set; empty fields mean no filter, filled conditions combine with AND, and every action first opens a confirmation restating the action and scope. **Recent runs** lists this session's completed runs with success/failure.

| Targeting field | Rules |
| --- | --- |
| **Scope** (owner) | Privileged admins: **My users** (default), **All users**, or one other admin. Standard admins always target only their own users. |
| **Service scope** | Privileged admins: **All services** or one service. |
| **Group** / **Tags** | Label filter, with **Must have all selected tags** when ticked. |
| **Exact usernames** | One per line or comma-separated, up to 500. |
| **No connection for (days)** | Last connection at least that many days ago; never-connected users are **excluded**. |
| **Status age (days)** | Status last changed at least that many days ago, within the status scope. |
| **Created at least (days) ago** | Account age at least that many days. |
| **Status scope** | Active by default; add On hold, Limited, Expired, Disabled as needed. It applies to expiry and traffic changes. It does **not** narrow **Enable/Disable**, group/tag actions, or normally **Change service** (only via Status age) — check the confirmation scope before running those. |

## Bulk Edit: every action

| Action card | Buttons | Exact effect |
| --- | --- | --- |
| **Expiration dates** | **Add days**, **Subtract days**, **Multiply Days**, **Divide Days** | Add/subtract shifts finite expiry dates; selected On Hold users get their duration shifted instead (floored at 0). Multiply/divide scales the **remaining** time from now and skips already-past expiries. Subtracting into the past expires users (Disabled/Limited keep their status); adding to Expired users can reactivate them. |
| **Usage and traffic** | **Add traffic**, **Subtract traffic**, **Multiply Traffic**, **Divide Traffic** | Only finite data limits change; unlimited users are skipped. Warning: subtracting/dividing a limit down to `0` makes it **unlimited** and can reactivate Limited users. Lowering a limit to/below usage limits Active users. |
| **Change users' service** | **Move to service** | Privileged admins only. Moves targeted users not already on the target service. **All users** scope is rejected — pick one owner admin. Unavailable when service transfer is disabled or for created-traffic/per-service-limit target admins. |
| **Status** | **Enable users**, **Disable users** | Enable sets every targeted non-Active user Active — including On Hold, Limited, and Expired — subject to capacity/traffic checks. Disable sets every targeted non-Disabled user Disabled. Status scope does not narrow these. |
| **Group and tags** | **Move to group**, **Remove from group**, **Add tags**, **Remove tags** | Needs a target group, or at least one tag, respectively. Status scope does not narrow these. |
| **Cleanup expired or limited** | **Delete users** | Deletes users in the chosen statuses (Expired/Limited, both by default) whose status changed at least the entered days ago. Uses its own status choice, not the Who status scope. Irreversible. |

Bulk actions need the Advanced actions permission (Delete/cleanup need Delete users); the server re-checks ownership, per-service traffic scope, and management lock per action, and reports how many users were actually changed.

## Bulk Delete

| Mode | Rules |
| --- | --- |
| **Exact usernames** | Names one per line or comma-separated, duplicates removed, max 500; invalid names block the run. **Preview** dry-runs the match, the delete button shows the count, and a confirmation checkbox must be ticked. |
| **Conditions** | Add/remove condition cards — **Last connection** (days; never-connected excluded), **Status age** (days + statuses, default Expired), **Account age** (created before, days). All selected conditions must match (AND). Statuses only filter while the Status age condition is present. Preview first; a preview over 500 blocks deletion until you narrow the conditions. Any change resets preview and confirmation. |

Deletion is the same soft-delete as single delete: users leave lists/counts, are removed from nodes, and cannot be restored. If any matched user fails your delete-permission or traffic-cap check, the run can fail as a whole instead of deleting the rest.

## Admin permissions tab

**Standard admin permissions** shows twelve switches — **Create users**, **Delete users**, **Reset usage**, **Periodic usage reset**, **Revoke subscriptions**, **Create on hold**, **Unlimited data**, **Unlimited expire**, **Next plan**, **Advanced actions**, **Set flow**, **Custom key** — with the first five on by default. Flipping switches only selects permissions; nothing changes until you press **Disable selected** (turn the selected permissions off for every standard admin) or **Restore defaults** (return the selected permissions to their default values). Both buttons need at least one selected permission, there is no confirmation dialog, and the result reports how many standard admins were updated. Sudo, full-access, and reseller admins keep their own permissions.
