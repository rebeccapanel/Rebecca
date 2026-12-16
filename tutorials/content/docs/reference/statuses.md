---
title: "Status guide"
weight: 2
---

<span id="statuses"></span>

Every user is in one of five statuses at any moment. The summary at the top of the Users page counts the users in each status, and clicking a count filters the table to that group:

{{< panel-shot "reference-status-summary" "reference-status-summary" >}}

1. **Total** and **Online**: all users, and how many are connected right now.

2. **Users by status**: the counts of active, expired, limited, on-hold, and disabled users.

## On Hold {#status-on_hold}

`on_hold`

The account exists but the user has not connected yet. The dialog notice says: "This user is on hold; the timer starts on first connection." In the table, the expiry column shows **∞** for this user, because there is no end date yet.

- On the first connection the status becomes active and the validity counts from that day; connecting late costs nothing.
- Suited to handing over the account and link in advance.

## Active {#status-active}

`active`

The user is in normal use; usage, expiry, and connections are tracked.

- Add quota or time, or reset usage, whenever needed.
- To pause access without deleting the account, disable the user.

## Limited {#status-limited}

`limited`

The user has reached the data cap and cannot connect. The dialog notice says: "Data limit reached; reset or increase the quota to reconnect."

- Adding quota or resetting usage reconnects the user; flipping the status alone does not fix an exhausted quota.
- If the time has also run out, the user shows as limited: limited takes precedence over expired, so both the quota and the time must be fixed.
- To prevent a repeat, configure **Auto Renew** in the user form.

## Expired {#status-expired}

`expired`

The end date has passed and the user cannot connect. The dialog notice says: "This user's time has expired. Add more time to restore access."

- Adding time or moving the end date forward reconnects the user; resetting usage alone does not fix elapsed time.
- If the account sat unused for a long time, revoke the subscription before handing it over again so old links stop working.

## Disabled {#status-disabled}

`disabled`

An admin disabled the user manually, and the user cannot connect. The dialog notice says: "This user is disabled. Enable the switch next to the username field."

- Turn on the switch next to the username in the edit dialog, or use the enable action in the row menu, to reactivate the user. The switch is on only for an active user; if the quota or time ran out while the user was disabled, enabling lands in limited or expired instead of active.
- Disabling is not deleting: the account, usage, and links remain.
