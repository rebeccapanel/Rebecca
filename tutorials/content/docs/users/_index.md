---
title: "Users"
weight: 2
description: "Create, find, renew, and troubleshoot users from one place."
---

The Users page is the daily workspace for creating accounts, checking access, and sharing subscription links. Each row shows online state, username, status, service, group, tags, traffic, live speed, remaining traffic, lifetime usage, and expiry (columns can be shown or hidden from the column menu). The summary band above the table counts **Total**, **Online**, and **Users by status**; clicking a count filters the table to it.

<p class="rb-panel-actions"><a class="rb-panel-button" href="#" data-panel-route="/users">Open users</a><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/users" data-session-key="openCreateUser" data-session-value="true">Create user</a></p>

## Choose a task

- [Search users by links or IDs](search-users/) — find an account by username, key, token, UUID, config link, or subscription URL.
- [Get a single config](single-config/) — take the subscription link, QR code, or individual configs from the row icons or the Links tab.
- [Create a user](create-user/) — set the required service, data limit, expiry, and limits; there is no status field or inbound picker.
- [Renew a user](renew-user/) — add time or traffic, rename the user, reset usage, or revoke the subscription while keeping the existing account.
- [On-hold user](on-hold/) — create the account now and start its validity timer on the first connection.
- [Bulk actions](bulk-actions/) — create, edit, or delete many users, and change standard admin permissions.
- [Subscription page](subscription-page/) — what users see when they open their subscription link in a browser.

## A reliable daily flow

1. Search before creating to avoid duplicate accounts.
2. Check the user row: status, expiry, data limit, and service.
3. Save the change, then copy a fresh subscription link or QR code.
4. If access still fails, check the status first; a limited user is fixed with quota and an expired user with time.

{{< callout type="info" >}}
Use a short internal note for plan type, owner, or support context. It makes later searches and renewals much easier.
{{< /callout >}}

## Act on several selected users

Tick the checkbox on each row (or the header checkbox for the visible page) and a bulk bar appears at the bottom with the selected count:

1. **Disable user** / **Enable user** apply only to the selected users who are not already in that state.
2. **Reset usage** asks for confirmation first.
3. **Revoke subscription** runs immediately with no confirmation — every selected user's old links and configs stop working, so check the selection before clicking.
4. **Delete** asks for confirmation and cannot be undone.

For larger, condition-based runs use [Bulk actions](bulk-actions/) instead.

## Overview band

Above the table, four cards summarize the **current filtered list**, not necessarily every user you own: searching or filtering changes these numbers too.

| Card | What it shows | Click behavior |
| --- | --- | --- |
| **Total** | Users matching the current search/filters. If your account has a users limit, it shows `count / limit` with a progress bar and percent. | Clears the status and online/offline presence filters, keeping search and other filters. |
| **Online** | Users connected right now within the filtered list, with their share of it. | Toggles the **Online right now** advanced filter. |
| **Active** | Active users within the filtered list, with their share. | Toggles the **Active** status filter. |
| **Users by status** | A distribution bar plus one row per status (Active, Expired, Limited, On Hold, Disabled) with counts; zero-count statuses still list, without a bar segment. | Clicking a status row toggles that status filter. |
| **Listed users usage** / **Filtered usage** | Summed usage of the filtered users, including usage recorded at past resets, with the average per user under it. The label becomes **Filtered usage** while search, status, advanced, owner, or service filters are active. Shows `—` when your role cannot view traffic. | Toggles sorting by used traffic (descending) and back to newest first. |

{{< panel-shot "gaps-users-overview" "Users overview band and filter toolbar" >}}

## Table columns

Use the column-visibility menu to show or hide columns; the choice is remembered for your account. On narrow screens the table becomes cards with the same fields in the expanded details.

| Column | Meaning |
| --- | --- |
| Online | Presence dot/badge: connected now, or last connection time. |
| **Username** | The account name, with the owning admin and status as subtext. Clicking a desktop row expands its details and actions. |
| **User ID** | Numeric account id; searchable as the number or `#number`. |
| **Status** | Active, On Hold, Limited, Expired, or Disabled (lifecycle table below). |
| **Service** | The service whose hosts/inbounds generate this user's configs; a default-service label when none is named. |
| **Group** | The user's single group, or `–`. |
| **Tags** | Tag chips (first two in the cell). |
| **Traffic** | Used traffic against the data limit, as a bar. Hidden when your role cannot view traffic. |
| **Speed** | Live upload/download speed; blank when both are zero. |
| **Remaining traffic** | Data limit minus used traffic, floored at zero; `∞` for unlimited. |
| **Lifetime usage** | Current used traffic plus every recorded reset amount. |
| **Expiry** | Countdown/date: a live `HH:MM:SS` countdown inside the last 24 hours, a relative label farther out, warning colors inside 3 days and 1 day, and an infinity state for no expiry or On Hold. |
| **Admin** | Owning admin (privileged admins only; in expanded/mobile details). |
| **Last connection** | Online now, or when the user last connected (expanded/mobile details). |

## Row actions

Inline buttons appear on wide lists; with more than 20 rows per page, or on narrow screens, the same actions collapse into the row menu. An action is missing when your role lacks its permission or the account is management-locked (below).

| Action | Effect |
| --- | --- |
| **Copy Subscription Link** | Copies the primary subscription URL. Disabled when the user has no subscription URL. |
| **Copy Configs** | Copies all generated config links, one per line. For non-active users the row copy can be empty; the edit dialog's **Links** tab still lists their configs. |
| **QR Code** | Opens the QR dialog (subscription link and configs). See [Single config and subscription links](single-config/). |
| **View IP addresses** | Lists IPs the user is connected from now: operator, IP, connection count, protocols, inbound tags, node names, last seen, and assigned IPs when different, with **Copy all**. |
| **Edit user** | Opens the edit dialog ([Create and edit a user](create-user/)). |
| **Usage history** | Opens the edit dialog on its **Usage** tab; needs traffic-view permission. |
| **Disable user** / **Enable user** | Switches the account off or back on. Enabling a user whose quota or time ran out lands in Limited or Expired after the lifecycle check. |
| **Reset usage** | Confirmation dialog, then used traffic returns to zero (see [Reset usage, revoke, and delete](#reset-usage-revoke-and-delete)). |
| **Revoke subscription** | Immediately issues a new credential key with **no confirmation** from the row menu; old links and configs stop working. |
| **Add traffic** | Adds a preset or custom amount to a finite data limit ([Renew a user](renew-user/)). |
| **Update data limit** | Quick-edit the limit in GB; `0` or empty means unlimited. |
| **Add 30 days** | Adds exactly 30 days to a finite expiry. |
| **Update expiry** | Quick-edit the expiry date/time; empty clears it to no expiry. |
| **Delete User** | Confirmation dialog, then the account is deleted (no restore). |

## Selecting several users

Tick row checkboxes (the header checkbox selects the visible page) to open the selection bar with the selected count and **Disable user**, **Enable user**, **Reset usage**, **Revoke subscription**, and **Delete**. Selection only covers the visible page: changing page or filters drops off-page selections. Disable applies to selected users who are not disabled, Enable only to disabled ones, and Delete only to users your traffic-cap rules allow deleting. Reset and Delete ask for confirmation with the count; Revoke runs immediately. Actions run per user, so a partial failure is possible: the bar reports a generic error and keeps the selection, while full success clears it and refreshes the list. For filtered, larger, or scheduled-style operations use [Bulk actions](bulk-actions/) instead.

{{< panel-shot "gaps-users-selection" "Selection bar with bulk actions for ticked users" >}}

## Refresh and pagination

The split refresh button refetches the list and the online/speed snapshot now; its menu sets **Auto refresh** to **Off**, 3, 5 (default), 10, or 30 seconds. Auto-refresh only updates online presence and live speeds for the visible users (and the top-speed filter), not the whole list, and it pauses while the tab is hidden or the browser is offline. Page sizes are 10, 20, 30, 50, and 100 rows, remembered for your account; changing search, filters, or sort returns to the first page.

## Statuses and lifecycle

A background check runs about every 30 seconds and moves accounts between statuses; you do not need to refresh the page for the change itself, only to see it.

| Status | How a user gets there | How they leave it |
| --- | --- | --- |
| **Active** | Created active, enabled, renewed, reset while Limited, or an On Hold user connects for the first time. | Reaches the data limit (Limited), passes expiry (Expired), is disabled, or is deleted. If both limit and expiry pass, Limited is shown. |
| **On Hold** | Created or edited with **On Hold**, or bulk-created with initial status On hold. Validity has not started. | First connection (or an API-set timeout) activates the account and starts the validity countdown; editing can also move it to a fixed expiry, Active, or Disabled. See [On Hold users](on-hold/). |
| **Limited** | Used traffic reaches a finite data limit. An Auto Renew rule, if set, applies instead. | Add traffic, raise the limit, reset usage, wait for the periodic reset, or apply the next plan. The status switch alone does not fix it; the check limits the account again. |
| **Expired** | Expiry date passes. An Auto Renew rule, if set, applies instead. | Add days or move the expiry forward, or apply the next plan. Resetting usage alone does not fix expiry. Limited **and** expired needs both quota and time fixed. |
| **Disabled** | An admin disables the account (row, dialog switch, selection, or bulk action). | An admin enables it. The lifecycle check does not auto-enable disabled users. |
| Deleted | An admin deletes the account, bulk cleanup/delete removes it, or auto-delete fires. | No restore in the panel: the user disappears from lists and counts and is removed from nodes. The username can be created again as a new account. |

## Reset usage, revoke, and delete

- **Reset usage** zeroes current used traffic and records the reset amount, so **Lifetime usage** keeps the full history. A Limited user becomes Active again (unless also expired or disabled); the expiry date does not move. Periodic resets do the same automatically on the user's reset strategy; see [Create and edit a user](create-user/#periodic-usage-reset-and-auto-renew).
- **Revoke subscription** issues a new credential key and clears the legacy token: every old subscription form (Username + Key, Key, Key + Username, Token) and every old config stops working, and the retired key cannot be reused. Share fresh links after revoking. Changing the custom credential key in the edit dialog has the same effect.
- **Delete User** soft-deletes the account: it leaves lists and counts, is removed from nodes, and cannot be restored from the panel. Delete needs the delete permission, and traffic-cap rules can block deleting users whose usage accounting is not settled.

## New-user defaults and dependent options

Settings → **Defaults** → **New users** pre-fills the create dialog for every admin who may create users; existing users never change, and anything typed in the dialog wins over the default.

| Default | Effect on a new user |
| --- | --- |
| **Default services by priority** | Ordered list; the first service the creating admin can access is preselected. If none is accessible, no service is preselected. |
| **Data limit (GB)** | Prefilled data limit; empty leaves the dialog's empty/unlimited value. |
| **Expires after (days)** | Prefills an end-of-day expiry that many days from creation (ignored when the initial status is On hold). |
| **Initial status** | **Active** or **On hold**; On hold uses **On-hold duration (days)** as validity after first connection. |
| **Usage reset strategy** | Preselects the periodic reset strategy. |
| **IP limit** / **Speed limit (Mbps)** | Prefilled limits, applied only for admins allowed to set them. |
| **Group**, **Note**, **Tags** | Prefilled group, note, and comma-separated tags. |
| **Generate a username automatically** | Prefills a generated 6-character username the admin can overwrite. |

Values an admin is not allowed to set are skipped for that admin instead of blocking creation. A standard admin with exactly one accessible service always creates in that service, whatever the defaults say.

What a user can connect to is decided outside the user dialog: the **service** selects the hosts and inbounds that generate configs, so changing a service's hosts changes every member's configs and subscription content; a service with no hosts (or a broken one) cannot be selected for a user. **Groups** and **tags** only organize, filter, and target users; they never change connections. [Subscription placeholders](../admin/subscription-placeholders/) decide what an expired, limited, or disabled user's subscription returns (a dummy config named with your message) instead of real configs.


## Locked user management

When your created-traffic limit is reached, user management locks: creating and most edits and actions stop, the create dialog and Bulk Actions create/edit/delete tabs show the lock notice, and only **Enable**/**Disable** remain available until capacity frees up or a privileged admin raises the limit. A disabled standard or reseller admin sees a locked Users page with the disable reason instead of the list.
