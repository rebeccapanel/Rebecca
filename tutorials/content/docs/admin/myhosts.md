---
title: "MyHosts"
weight: 15
description: "Rename, reorder, or hide servers for your own users only; the main hosts are not changed."
---

The **MyHosts** page lets a standard or reseller admin personalise server names, order, and visibility for their own users only. The panel's main hosts are not changed, and other admins' users keep seeing the original names and order. Sudo and full-access admins do not have this page; their users follow the service order.

MyHosts is an overlay on the existing main hosts, not a way to create personal hosts: there is no **Add host** here, and you cannot change an address, port, inbound, SNI, path, or any other connection setting. The only three things you can change per host are its display name, its position, and whether your users see it at all. Creating and editing the main hosts themselves is covered in [Hosts](../hosts/), and assigning hosts to services in [Services](../services/).

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/myhosts">Open MyHosts</a></p>

## Who can use MyHosts

{{< panel-shot "myhosts-permission" "Customize own hosts (MyHosts) permission" >}}

Two conditions must both hold: the admin's role is not global, and the **Customize own hosts (MyHosts)** self-permission (`self_myhosts`) is on.

| Role | `self_myhosts` by default | MyHosts page |
| --- | --- | --- |
| **Standard** | On | Available while the permission stays on |
| **Reseller** | On | Available while the permission stays on; the same page and rules as standard |
| **Sudo** | On, but ineffective | Not available: the menu item is hidden and the API refuses the request |
| **Full access** | On (permissions are complete and read-only), but ineffective | Not available, as for sudo |

The permission is granted or revoked by an admin who can edit admins (a full-access admin, or an admin with **Create or edit admins** — `can_edit`, which sudo has by default): open **Admins**, create or edit the admin, and on the **Permissions** tab, under **Self permissions**, switch **Customize own hosts (MyHosts)** on or off. See [Admins](../admins/) and [Admin roles](../roles/).

What happens when access changes:

- **Permission turned off:** the **MyHosts** menu item disappears and saved names, order, and hiding stop applying to that admin's users, who fall back to the main host names and the service order. The saved choices are not deleted: turning the permission back on restores them exactly as they were.
- **Promoted to sudo or full access:** the same — the page is gone and the saved choices stop applying, but they are kept. If the admin later returns to a standard or reseller role with the permission on, the choices apply again.
- **No service assigned, or no hosts in the assigned services:** the page opens but shows **No hosts are available in your services** and there is nothing to customise. A service containing hosts must be assigned to the admin first.

MyHosts has no separate Premium or wallet check and costs nothing from any balance: a reseller uses it exactly like a standard admin, and a reseller's sub-admins each have their own MyHosts for their own users — the reseller's choices are not inherited by sub-admins, and a sub-admin's choices do not affect the reseller's own users.

## Which hosts are listed

{{< panel-shot "myhosts-empty" "No hosts available" >}}

Open **System → MyHosts**. The page subtitle sums it up: *Rename, reorder or hide servers for your own users only. The main hosts are not changed.*

The list contains every host that meets all of these conditions:

- it belongs to at least one service assigned to you;
- it is enabled — a host a sudo or full-access admin has disabled on the main **Hosts** page is not listed, and MyHosts cannot bring it back for your users;
- it is not an `info` host.

A host that is in several of your services appears once, and the one name, position, and visibility you set applies wherever your users meet that host. A host with several alternating addresses (`address_options`) also appears once — MyHosts never creates a row per address.

Before you customise anything, the list is in service order: by the host's position in its service (the lowest position if it is in several of your services), then by host ID. After you save a custom order, the list follows your saved order, and any host added to your services later appears at the end, with its main name and visible, until you save again. Deleted hosts are removed automatically, and a host removed from all your services disappears from the list; its saved choice is kept and returns if the host comes back into one of your services.

## Step 1: Rename, reorder, and hide

{{< panel-shot "myhosts-hidden-row" "A hidden host row" >}}

{{< panel-shot "myhosts-list" "Step 1: Rename, reorder, and hide" >}}

Each row is one host, with a drag handle, **Move up** and **Move down** buttons, a **Server name** field with the main host's name under it, and a **Visible** switch.

1. **Server name**: type your own name for the server, for example `My Germany server`. The main host's name is shown under the field and as its placeholder. Leading and trailing spaces are trimmed when you save.

   - Leave the name empty — or type exactly the main host's name — to keep following the main host: if a sudo later renames the main host, your users see the new name. As soon as you save a different name, it is fixed and no longer follows main-host renames.
   - Names can be up to 256 characters. There is no uniqueness rule: several hosts may share the same name, and emoji and any script are allowed.
   - Braces must be balanced. An unclosed `{`, a nested `{{…}}`, or a lone `}` makes saving fail with **Invalid formatting variables**; a name over the limit fails with **Host name is too long**.
   - The same remark variables as a main host remark work here and are filled in per user when their configs are generated, for example `Germany — {DATA_LEFT} left`:

     | Variable | Replaced with |
     | --- | --- |
     | `{USERNAME}` | The user's username |
     | `{user_id}` | The user's numeric ID |
     | `{DATA_LEFT}` or `{REMAINING_DATA}` | The user's remaining data |
     | `{DATA_LIMIT}` | The user's data limit |
     | `{DATA_USAGE}` | The user's used data |
     | `{DAYS_LEFT}` | Days left until expiry |
     | `{TIME_LEFT}` | Time left until expiry |
     | `{EXPIRE_DATE}` | Expiry date |
     | `{JALALI_EXPIRE_DATE}` | Expiry date in the Jalali calendar |
     | `{STATUS_TEXT}` | The user's status as text |
     | `{STATUS_EMOJI}` | The user's status emoji |
     | `{PROTOCOL}` | The inbound protocol |
     | `{TRANSPORT}` | The inbound transport |
     | `{SERVER_IP}` | The panel server IP |

     Unlimited data or expiry shows as `∞`. An unknown variable such as `{FOO}` is not rejected; it is left in the name as-is, so check the spelling against the table.

2. **Order**: drag the handle (**Drag to reorder**) or use **Move up** and **Move down**; the first row's **Move up** and the last row's **Move down** are disabled. Your saved order overrides the service's host order for your users' config links. Hosts you have not saved yet (newly added ones) come after all saved hosts, in service order among themselves. If the subscription is configured to reverse config order, the final list your users receive is reversed as a whole, MyHosts order included.

3. **Visible**: the switch shows or hides that server for your users. A hidden row stays in this list, dimmed, so you can show it again; hiding removes the host from your users' config links without deleting or disabling the main host for anyone else. You may hide every host, but then your users receive no config links at all — hide with care.

4. **Save** stores the whole list at once and stays disabled until you change something; while saving, the rows and buttons are disabled. On success you see **MyHosts saved**. Saving a list that is back to exactly the main names, service order, and everything visible clears your customisations entirely, the same as resetting.

5. **Reset to defaults** returns every name, order, and visibility choice to the main host settings. It applies immediately, without a confirmation, and is disabled when you have no saved customisations. On success you see **Hosts reset to the main settings**. There is no undo and no cancel button: to discard unsaved edits instead, reload the page before saving.

At the bottom of the page, the hint repeats the essentials: *Leave a name empty to follow the main host name. New hosts appear at the end with their main name; deleted hosts are removed automatically.*

If loading fails, the page shows **Could not load your hosts**. If saving or resetting fails, it shows **Could not save MyHosts** with the server's reason — most often *Hosts have changed, reload the page and try again*, which means the eligible host set changed while the page was open (a host was added, removed, disabled, or your services changed). Reload the page and make the change again; a failed save changes nothing, because the list is stored atomically.

## How it reaches your users

- The choices apply to users whose owner admin is you, at the moment their config links are generated — in the subscription output and wherever the panel lists a user's links. Already-imported configs in a client app do not change until the client updates its subscription.
- Only the label, position, and presence of the host change. The address (including the main host's alternating-address selection, which keeps rotating exactly as configured on the main host), port, and all connection settings remain those of the main host, so renaming never breaks a working config.
- If a user is moved to another admin, your choices stop applying to them and the new owner's choices (or the defaults) take over. If a user is moved to another service, they get that service's hosts, with your choices applied to any host you have customised.
- Other admins are fully isolated: each admin's choices are stored per admin and per host, nobody sees or edits another admin's MyHosts, and the main hosts and the service order are never modified by saving here. A sudo viewing your users sees them with your names and order applied, because the choices belong to the user's owner, not to the viewer.

## Options at a glance

| Control | Default | Effect |
| --- | --- | --- |
| **Server name** | The main host's name (shown as placeholder and under the field) | Empty or exactly the main name follows future main-host renames; anything else is a fixed label for your users, up to 256 characters, remark variables allowed |
| **Drag to reorder** / **Move up** / **Move down** | Service order | Your order wins over the service host order for your users; unsaved new hosts go last |
| **Visible** | On | Off removes the host from your users' config links only; the row stays here, dimmed |
| **Save** | Disabled until something changes | Stores the whole list atomically; back-to-defaults clears all customisations |
| **Reset to defaults** | Disabled with no saved customisations | Immediately, without confirmation, deletes all your choices |

There is no limit on how many hosts you customise beyond the hosts in your assigned services, and no per-user or per-service variant: one choice per host covers all of your users.

## API

The same operations are available to an authenticated standard or reseller admin with the permission on; sudo, full-access, and permission-less admins get `403`.

| Request | Effect |
| --- | --- |
| `GET /api/myhosts` | Returns `hosts` (each with `id`, `remark`, `default_remark`, `enabled`, `customized`) in display order, plus a top-level `customized` flag |
| `PUT /api/myhosts` | Body `{"hosts":[{"id":2,"enabled":true,"remark":"custom"},{"id":1,"enabled":false}]}` — the full eligible list in the wanted order; `remark` may be omitted or `null` to follow the main name. A missing, duplicated, or ineligible host ID returns `409` and changes nothing |
| `DELETE /api/myhosts` | Deletes all your choices (the **Reset to defaults** action) |

## Notes

- Renaming changes only the display label; if the main host's address or settings change, your users get the new settings under your name automatically.
- A main host that is disabled or deleted disappears from your list and from your users' configs regardless of your choices; re-enabling it brings it back with your saved name, position, and visibility.
- If you cannot see the **MyHosts** menu item at all, either your role is sudo/full access or **Customize own hosts (MyHosts)** is off for your account — ask an admin who can edit admins to check your **Self permissions**.
