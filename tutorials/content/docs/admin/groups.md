---
title: "Groups and tags"
weight: 5
description: "Organise users and admins into groups, tag users, admins, hosts, inbounds and nodes, then filter or run bulk actions on them."
adminOnly: true
---

Rebecca has two labelling tools that work together: **groups** and **tags**. A group is a single named bucket — a user or admin belongs to at most one group — while tags are free-form labels, and one item can carry many of them. Groups exist only for **users** and **admins**; there are no service, host, inbound or node groups, and groups have no colour, description or manual ordering. Tags cover five kinds of item: users, admins, hosts, inbounds and nodes.

| | Group | Tags |
| --- | --- | --- |
| Available for | Users, admins | Users, admins, hosts, inbounds, nodes |
| Per item | At most one (or **No group**) | Up to 20 |
| Created where | **Groups** page first, then assigned | Typed directly in the item's form |
| Name rules | 1–64 characters, unique per kind | Up to 32 characters each, stored lower-case |

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/groups">Open Groups</a></p>

## Who can do what

| Action | Who |
| --- | --- |
| See **User groups** | Every admin |
| Create, rename or delete a **user** group | Sudo and full-access admins only |
| See the **Admin groups** tab | Full-access admins, or admins with the admin-management **view** permission |
| Create, rename or delete an **admin** group | Full-access admins, or admins with the admin-management **edit** permission |
| Put a user in a group / tag a user | Any admin who can edit that user (their own users, unless sudo/full-access) |
| Put an admin in a group / tag an admin | Full-access, or admin-management **edit** |
| Tag a host, inbound or node | Sudo and full-access admins only |

If you cannot manage groups, the **Add group** button and the rename/delete actions are hidden and the empty state reads **An administrator has not created any group yet.**

## Step 1: Browse the groups

Two tabs sit at the top of the page: **User groups** and **Admin groups** (the second only when you may see it). The tab is kept in the address as `#users` or `#admins`, so you can bookmark either one.

{{< panel-shot "gaps-groups-list" "User groups list" >}}

{{< panel-shot "gaps-groups-admin-list" "Admin groups list" >}}

| Column / action | Meaning |
| --- | --- |
| **Name** | Group name. Clicking the row opens its members. |
| **Members** | How many users (or admins) are in the group. Deleted accounts are not counted. |
| **Show users** / **Show admins** (pinned icon) | Opens the Users or Admins page already filtered to this group. |
| **Bulk actions** (user groups only, in the **···** menu) | Opens Bulk actions with this group preselected as the target filter. |
| **Rename group** (**···** menu) | Renames the group; members stay in it. |
| **Delete** (**···** menu) | Deletes the group after confirmation (see below). |
| **Add group** | Creates a group in the tab you are on. |

Both columns are sortable from their headers. When there are no groups yet, the page shows **No groups yet** with a hint to create one and then put users into it from the user form or from bulk actions.

## Step 2: Create or rename a group

Click **Add group** (or **Rename group** in a row's **···** menu), enter the name, and save. Pressing **Enter** in the field also saves.

{{< panel-shot "gaps-groups-add-dialog" "Add group dialog" >}}

| Field / button | Rules |
| --- | --- |
| **Name** | Required; **Save** stays disabled while it is empty. 1–64 characters. Extra spaces are collapsed, so `VIP  users` is stored as `VIP users`. |
| Uniqueness | Names must be unique within the same tab, ignoring case: `VIP` and `vip` cannot both be user groups. The same name may exist once as a user group and once as an admin group. A duplicate is rejected with “A group with this name already exists”. |
| **Save** | Creates the group in the current tab (empty — nobody is added automatically), or applies the new name. |
| **Cancel** | Closes the dialog without saving. |

Renaming changes only the label: membership, filters saved by group ID, and bulk-action targets keep working.

## Step 3: Assign groups and tags

A new group starts empty; membership is set where the item itself is edited:

| Where | What you can set |
| --- | --- |
| Create / edit **user** form | **Group** (one user group or **No group**) and **Tags** |
| Create / edit **admin** form | **Group** (one admin group or **No group**) and **Tags** |
| **Bulk actions → Group and tags** | **Move to group**, **Remove from group**, **Add tags** and **Remove tags** for every user matching the bulk filter. A group must be chosen before **Move to group**, and at least one tag before the tag actions. |
| Settings → **Defaults** (new users) | A default **Group** that new users start in |
| Create / edit **host**, **node** and **inbound** forms | **Tags** only — these items have no group |

Choosing a different group moves the item; it never belongs to two groups at once. **No group** removes it from its group without deleting anything.

### Tag rules

- Type a tag and press **Enter** (**Type a tag and press Enter**). Existing tags for that kind of item are offered as suggestions; **No tags yet** means none exist so far.
- Tags are normalised: trimmed, inner spaces collapsed, and stored lower-case, so `VIP`, ` vip ` and `Vip` are the same tag. Duplicates are dropped.
- Each tag is at most 32 characters and an item can carry at most 20 tags.
- There is no separate tag management page: a tag exists while at least one item carries it, and removing it from the last item removes it everywhere, including filter lists.
- In the Users, Admins, Hosts, Inbounds and Nodes tables, the **Group** column (users/admins) and **Tags** column show the assignment; long tag lists are shortened to the first chips.

## Step 4: Filter by group and tags

| Page | Filter |
| --- | --- |
| **Users** and **Admins** | **Group** and **Tags** together. **Any group** / **Any tag** means no restriction. **No group** matches items in no group at all. Selecting several groups matches members of any of them. |
| **Hosts**, **Inbounds**, **Nodes** | **Tags** only. |
| **Bulk actions** | The same group/tag filter selects the target users; opening bulk actions from a group row preselects that group. |

For tags, the default is “has at least one of the selected tags”. Turn on **Must have all selected tags** to require every selected tag. Group and tag conditions combine: an item must satisfy both.

## Delete a group

**Delete** in the row's **···** menu asks for confirmation: *Delete the group “…”? Its members stay, they just lose the group.*

- Members are **not** deleted, disabled or otherwise changed; they simply become **No group**.
- Their tags are untouched.
- The name becomes free again and can be reused immediately.
- There is no undo, but recreating the group and moving members back with bulk actions restores the same result.

## API

The same operations are available over the API for admins with the permissions above:

| Endpoint | Purpose |
| --- | --- |
| `GET /api/groups?type=user\|admin` | List groups with member counts |
| `POST /api/groups` `{type, name}` | Create a group |
| `PUT /api/groups/{id}` `{name}` | Rename a group |
| `DELETE /api/groups/{id}` | Delete a group (members keep existing) |
| `GET /api/tags?type=user\|admin\|host\|inbound\|node` | List tags with counts |
| `PUT /api/labels/{type}/{key}` | Set `group_id` (or `null`), replace `tags`, or use `add_tags` / `remove_tags`. The key is the username for users, the ID or username for admins, the ID for hosts/nodes, and the tag name for inbounds. |
| `GET /api/users?group_id=…&tag=…&tag_match=all` | Filter users; repeat `group_id`/`tag` for several values, use `group_id=none` for no group |

Creating or editing a user or admin also accepts `group_id`, `tags`, `add_tags` and `remove_tags` in the same request body.

## Troubleshooting

- **No Add group button**: you are not sudo/full-access (user groups) or you lack admin-management edit permission (admin groups).
- **No Admin groups tab**: you lack admin-management view permission.
- **“A group with this name already exists”**: the name is taken in that tab, possibly with different capitalisation.
- **A host/node/inbound has no Group field**: correct — only users and admins have groups; use tags for the rest.
- **Filter shows nobody**: check for **No group** or **Must have all selected tags** left on, and remember group and tag conditions must both match.
