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

## What the search box matches

Search runs as you type (after a short pause) and the clear button empties it. One query is matched against all of these at once, so pasting what the customer sent you usually finds the account:

| You paste or type | Matched against |
| --- | --- |
| Username, or part of it | Username (substring by default) |
| User ID, or `#` + ID | Numeric account id |
| Note text | The user's **Note** |
| Telegram ID or contact number | **Telegram ID** and **Contact number** from Other info |
| Credential key, subscription token | The user's key and token |
| A whole config link | The UUID/password identifier inside the link, including masked-UUID forms |
| A whole subscription URL | The username/key/token inside the URL |

After a rename, searching the **old username** does not find the account; search the new name or paste the old subscription/config link, which still resolves through the key. Deleted users never appear.

Two toggles beside the box change text matching: **Aa** (**Match case**) makes username/note/contact search case-sensitive, and **ab** (**Match whole word**) requires whole words instead of substrings (punctuation counts as a word separator). Identifier matching from pasted links works the same with either toggle on. The toggles are not part of Advanced filters; **Clear filters** leaves the search text and toggles untouched.

## Sort menu

The list opens newest first. The sort menu reorders by **Username**, **User ID**, **Status**, **Service**, **Admin** (privileged admins), **Traffic** (used), **Remaining traffic** (unlimited sorts as the largest), **Lifetime usage** (used plus resets), **Expiry**, **Online**, or **Last connection** (the last two both follow last-connection time), each ascending or descending. Clicking the **Listed users usage** overview card is a shortcut to used-traffic descending, and back to newest first.

## Advanced filters

The filter button opens **Advanced filters**; its badge counts active advanced, service, admin, group, and tag filters. Conditions combine with AND, except the four status conditions, which combine with OR among themselves.

| Condition | Matches |
| --- | --- |
| **Highest live speed** | Only the user(s) with the highest current live speed. Shown only when your role can view traffic; the list refreshes when the top user changes. |
| **Online right now** | Users with an active connection right now. |
| **Offline for 24h** | Users **not** connected right now. Despite the label, it does not require 24 hours offline, and never-connected users match. For a real offline duration use Bulk actions targeting. |
| **Sub link stale for 24h** | Subscription not fetched for over 24 hours, **including** users who never fetched it. |
| **Sub link never updated** | No subscription fetch ever recorded. |
| **Has data limit** | Finite data limit greater than zero. |
| **Unlimited users** | No data limit, or a limit of zero. |
| **Finished (limited or expired)** | Status Limited or Expired. Combining it with a single-status condition below can match nobody. |
| **Expired users** / **Limited users** / **Disabled users** / **On-hold users** | That status; ticking several matches any of them. |

Below the conditions:

| Filter | Options and notes |
| --- | --- |
| **Service** | **All services**, or one service's users. |
| **Admin** | Privileged admins only: **All admins**, **My users**, or one admin's users. Standard admins always see only their own. |
| **Group** | One group, or no group. |
| **Tags** | Any of the selected tags, or with **Must have all selected tags** every selected tag. |

**Clear filters** removes the conditions and the service/admin/group/tag filters and returns to the first page; it does not clear the search box or the **Aa**/**ab** toggles. The overview band counts always follow the active search and filters, so a small **Total** after filtering is expected, not missing users.

{{< panel-shot "gaps-users-advanced-filters" "Advanced filters popover with conditions and service, admin, group, and tag filters" >}}
