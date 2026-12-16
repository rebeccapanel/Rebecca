---
title: "Groups"
weight: 5
description: "Organise users and admins into groups, then filter or run bulk actions on a whole group."
adminOnly: true
---

The **Groups** page organises users and admins into groups. Once a group exists, you can filter the user list by group or run bulk actions on every member of a group, without selecting users one by one.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/groups">Open Groups</a></p>

## Step 1: Browse the groups

Two tabs sit at the top of the page: **User groups** and **Admin groups**. Each row shows the group name and its member count (**Members**).

{{< panel-shot "groups-list" "Step 1: Browse the groups" >}}

1. **Add group** opens the dialog for creating a new group.

2. **User groups / Admin groups** switch between user groups and admin groups.

3. The **Show users** icon next to a group lists the users in that group.

4. The **More actions** menu (···) on each row renames (**Rename group**) or deletes the group.

## Step 2: Create a group

Click **Add group**, enter a name, and save:

{{< panel-shot "groups-add-dialog" "Step 2: Create a group" >}}

1. **Name**: the group name, for example `VIP`.

2. **Save** creates the group in the current tab. **Cancel** closes the dialog without saving.

## Step 3: Add members to a group

A new group starts empty; you add members from elsewhere:

- **Users**: pick the group in the create or edit user form, or use bulk actions to **Move to group** every user matching your filter (and **Remove from group** to take them out).
- **Admins**: pick the admin group in the create or edit admin form; see [Admins](../admins/).

After that, the **Group** filter on the user list shows only one group's members, and bulk actions can target exactly those users.

{{< callout type="info" >}}
Deleting a group does not delete its members; users and admins stay and simply lose the group. Check the group name in the confirmation dialog before deleting.
{{< /callout >}}
