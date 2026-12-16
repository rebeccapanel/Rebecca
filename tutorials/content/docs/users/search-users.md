---
title: "Search users by links or IDs"
weight: 1
description: "Find a user by username, key, token, UUID, config link, or subscription URL."
---

<span id="section-user-search"></span>

The search box on the Users page takes more than a username: paste almost any identifier you have for a user and it finds that account.

{{< panel-shot "users-search-filters" "users-search-filters" >}}

1. **Search**: enter a username, credential key, token, UUID, a full config link, or a subscription URL. The note, **Telegram ID**, and **Contact number** are searched too, and a plain number (or `#` plus the number) finds the user with that **User ID**. For troubleshooting, the user's exact config or subscription link is the fastest way to reach their account.

2. **Aa** (**Match case**): makes the search sensitive to upper- and lowercase letters.

3. **ab** (**Match whole word**): returns only whole-word matches.

4. The sort menu next to the search box orders the table by username, **User ID**, status, service, admin, traffic, remaining traffic, lifetime usage, expiry, online, or last connection.

## Step 2: Narrow with Advanced filters

Click the filter button to open **Advanced filters**; a badge on the button counts the active filters.

1. Tick any condition checkboxes: **Highest live speed**, **Online right now**, **Offline for 24h**, **Sub link stale for 24h**, **Sub link never updated**, **Has data limit**, **Unlimited users**, **Finished (limited or expired)**, or a single status (**Expired users**, **Limited users**, **Disabled users**, **On-hold users**).

2. **Service filter**: limit the list to one service, or keep **All services**.

3. **Admin filter** (sudo and full-access admins only): **All admins**, **My users**, or one specific admin.

4. **Group** and **Tags** narrow by label; with **Must have all selected tags**, a user must carry every selected tag instead of any one of them.

5. **Clear filters** removes all of the above at once. The search text and the **Aa** / **ab** toggles are separate and stay as they are.

{{< callout type="warning" >}}
If a search returns nothing, turn **Aa** and **ab** off and clear the filters before concluding the account does not exist; leaving them on can hide correct matches. A renamed user's old username is not searched — search the new name, or paste their old subscription link, which still finds the account through its key.
{{< /callout >}}
