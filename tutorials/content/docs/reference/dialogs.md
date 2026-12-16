---
title: "User dialog guide"
weight: 1
---

<span id="dialog-guide"></span>

This page explains the fields of the create and edit user dialog. The current form has no status field and no inbound or protocol picker; **Service** is required, and the shared connection settings come from the service.

## Details and limits {#dialog-dialog-basics}

{{< panel-shot "users-create-dialog" "Details and limits {#dialog-dialog-basics}" >}}

1. **Username**: the account username; the button next to it generates a random name.

2. **Data Limit**: the quota cap, with an **MB**, **GB**, or **TB** unit.

3. **IP limit**: the maximum number of unique IPs allowed for the user; empty means unlimited.

4. **Speed limit**: the maximum download and upload speed in Mbps; empty means unlimited.

5. **Expiry Date**: when access ends. The **On Hold** toggle sits next to this field; turning it on changes the field to **Expires in (days)**: the validity after the first connection, not a deadline to connect by.

6. **Service**: the user's service, and it is required. A summary of the selected service (such as its host and user counts) appears under the field so you can confirm the choice before saving.

## Edit dialog fields {#dialog-dialog-edit}

{{< panel-shot "users-edit-details" "Edit dialog fields {#dialog-dialog-edit}" >}}

1. The edit dialog has three tabs: **Details**, **Usage**, and **Links**. If the user is tied to a service, a service notice appears at the top of the form, and shared settings are changed by updating the service itself.

2. The current **Status** is shown, and the switch next to the username enables or disables the user; there is no status dropdown. See the [Status guide](../statuses/) for what each status means. The **Username** itself can be edited to rename the user: it stays the same account, an old token-style subscription link still resolves to it, and a fresh link shows the new name.

3. **Periodic Usage Reset**: resets usage automatically **Daily**, **Weekly**, **Monthly**, or **Annually**; **No** means no periodic reset.

4. **Custom key**: with the matching permission, you can enter the user's credential key yourself; otherwise it is generated.

5. **Reset Usage** zeroes the usage counters, and **Revoke Subscription** invalidates the old links so a fresh link is issued.

## Auto Renew {#dialog-dialog-auto-renew}

The **Auto Renew** collapsible holds the renewal rule that starts a new period automatically when time or quota runs out:

1. **Data limit (GB)**: the quota of the new period after renewal.

2. **Time limit (days)**: the length of the new period in days.

3. **Reset usage**: when on, usage is zeroed at renewal.

4. **Carry over remaining traffic**: unused traffic from the previous period moves into the new one.

5. The **On hold** button in the renewal rule makes the new period on-hold as well, so its timer starts on the first connection after renewal.

## Other info {#dialog-dialog-other}

The **Other info** collapsible is for management and support and does not affect the user's connection:

1. **Group** and **Tags**: categorize the user for filtering and bulk actions.

2. **Note**: a short note about the plan type, account owner, or support history.

3. **Telegram ID** and **Contact number**: contact details for quick follow-up.

## Links {#dialog-dialog-access}

The **Links** tab shows the subscription link in four forms — **Username + Key**, **Key** (**Recommended**), **Key + Username**, and **Token** — plus the list of individual configs and **Copy all configs**; see [Get a single config](../../users/single-config/).
