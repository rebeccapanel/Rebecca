---
title: "Sample user rows"
weight: 3
---

<span id="samples"></span>

The table below is the real Users page with sample data; the common states appear in the rows and in the summary above the table:

{{< panel-shot "users-table" "users-table" >}}

- The summary above the table shows **Total** users, **Online** users, **Active** users, the **Users by status** breakdown (expired, limited, on hold, and disabled), and the listed users' usage; clicking a count filters the table to that group.
- Each row shows the online indicator, username, status, **service**, **Group**, **Tags**, usage against the cap (**Traffic**), live speed, **Remaining traffic**, **Lifetime** usage, and **Expiry**. **User ID**, the creating admin, and the last connection are further columns that can be shown or hidden from the column menu; the creating admin is visible only to sudo and full-access admins.
- An on-hold user shows **∞** in the expiry column, because their validity starts on the first connection and there is no end date yet.
- A user whose usage reached the cap (100%) is limited with zero remaining traffic; adding quota or resetting usage reconnects them.
- A user with unlimited data shows **∞** in the traffic column, and a user with no expiry — or an on-hold user — shows **∞** in the expiry column too.
- Row icons reach copy subscription link, copy configs, QR code, edit, and delete, and the row Actions menu holds the renewal and management shortcuts; see [Renew user](../../users/renew-user/) and [Get a single config](../../users/single-config/).
