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
