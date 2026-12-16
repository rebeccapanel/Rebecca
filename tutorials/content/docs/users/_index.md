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
