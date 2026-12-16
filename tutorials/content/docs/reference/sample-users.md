---
title: "Sample and test users"
weight: 3
description: "Read the sample rows in the users table, and create test users safely with cleanup."
---

<span id="samples"></span>

## Reading the sample rows

The table below is the real Users page with sample data; the common states appear in the rows and in the summary above the table:

{{< panel-shot "users-table" "users-table" >}}

- The summary above the table shows **Total** users, **Online** users, **Active** users, the **Users by status** breakdown (expired, limited, on hold, and disabled), and the listed users' usage; clicking a count filters the table to that group. **Online** is presence (activity in the last few seconds), not a status of its own.
- Each row shows the online indicator, username, status, **service**, **Group**, **Tags**, usage against the cap (**Traffic**), live speed, **Remaining traffic**, **Lifetime** usage, and **Expiry**. **User ID**, the creating admin, and the last connection are further columns that can be shown or hidden from the column menu; the creating admin is visible only to sudo and full-access admins.
- Status colors: Active green, On Hold purple, Limited red, Expired orange, Disabled gray. See the [Status guide](../statuses/) for what each state means and how it changes.
- An on-hold user shows **∞** in the expiry column, because their validity starts on the first connection and there is no end date yet.
- A user whose usage reached the cap (100%) is limited with zero remaining traffic; adding quota or resetting usage reconnects them.
- A user with unlimited data shows **∞** in the traffic column, and a user with no expiry — or an on-hold user — shows **∞** in the expiry column too.
- Row icons reach copy subscription link, copy configs, QR code, edit, and delete, and the row Actions menu holds the renewal and management shortcuts; see [Renew user](../../users/renew-user/) and [Get a single config](../../users/single-config/).

## Creating a test user safely {#test-users}

There is no separate "test" account type: a test user is a real user in a real service. It counts toward the creating admin's users limit and traffic limits, its traffic is recorded and billed like any other user's, and anyone holding its link can connect. Create it so it is easy to recognize, cheap to run, and impossible to forget:

1. **Name it obviously** and tag it: for example username `test-<yourname>-<date>` with the tag `test` and a **Note** saying what it is for. The tag lets you find every test user later with the tag filter or search.
2. **Use the service you are testing**, so the hosts, order, MyHosts overlay, and placeholders it receives are the ones real users get. To test another admin's view (their MyHosts names, their placeholder messages), the test user must belong to that admin.
3. **Cap it small**: a data limit just above what the test needs (for example 100 MB–1 GB) and a short expiry (1–7 days), or **On Hold** with a short validity if the test starts later. Avoid unlimited data/expiry on test users.
4. **Do not share the link** beyond the test, and never reuse a customer's account for testing — connecting as them consumes their quota, starts their on-hold timer, and mixes your traffic into their usage.
5. **Mind the defaults**: if Settings → Defaults pre-fills a service, quota, or on-hold status, check the dialog before saving so the test user does not silently get production-sized limits. See [Defaults in the FAQ](../faq/#faq-defaults).

### Example recipes

| Goal | Settings | What to verify |
| --- | --- | --- |
| Check a service's hosts work | Small limit (1 GB), 1 day, the target service | Subscription contains the expected hosts in order; each config connects |
| Check on-hold activation | **On Hold** on, **Expires in (days)** = 1, small limit | Before connecting: status On Hold, expiry **∞**. After first connection: Active with expiry about a day out |
| Check the limited placeholder | Tiny limit (for example 1 MB), placeholders enabled for the service | After using the quota: status Limited, and a refreshed subscription contains only the dummy config with your message |
| Check the expired placeholder | Create with a short expiry, then move the expiry into the past in the edit dialog (or set a past `expire` through the API) | Status Expired, subscription carries the expired dummy config |
| Check the disabled placeholder | Any small user, then disable it with the switch in the edit dialog | Status Disabled, subscription carries the disabled dummy config; re-enable to restore real configs |
| Check MyHosts | Test user owned by the standard/reseller admin whose MyHosts you set | Renamed/reordered/hidden hosts appear as that admin's users see them; a disabled main host never appears |
| Check a broken service | Test user in a service with no enabled hosts | Subscription contains no real configs and the service shows **Broken**; enable a host and refresh to see configs return |

Placeholder details and message variables are in [Subscription placeholders](../../admin/subscription-placeholders/); status transitions are in the [Status guide](../statuses/).

### Cleanup

- **Delete the test user** from the row Actions menu when the test is done. Deleting removes the user from every list and count, stops its configs on the nodes, and frees the username for reuse. The record is soft-deleted, so usage history and reports stay consistent.
- Deleting does not refund consumed traffic in used-traffic mode. In created-traffic mode, deleting can credit the user's used volume back to the admin, subject to the delete-usage cap when one is set.
- If several test users accumulated, filter by the `test` tag and remove them with [Bulk actions](../../users/bulk-actions/). Bulk delete asks for confirmation and shows how many users are affected — read that count before confirming.
- A short expiry is a safety net, not cleanup: an expired test user still occupies a row and counts in the Expired total until deleted (or auto-deleted, if auto-delete is configured).
- After cleanup, revoke nothing and share nothing: the deleted user's link stops working on its own. If a test link was shared wider than intended while the user existed, delete the user rather than only disabling it.
