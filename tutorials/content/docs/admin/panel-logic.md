---
title: "Panel logic"
weight: 25
description: "Decide what the panel does in each situation: user lifecycle, admin quota on created and used traffic, nodes, built-in rules, a dry-run test, and the rule log (premium)."
---

**Panel logic** turns behaviour that used to be fixed in the panel code into rules you can read and change. Every situation — a user reaching the data limit, an admin creating a user, a node reaching its own limit — has a rule for everyone that matches how the panel works today. Add a narrower rule for a role, a service, an admin, or a node, and only they get the new behaviour. There are 27 situations you can change and 14 built-in rules that always apply.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/rules">Open Panel logic</a></p>

{{< callout type="info" >}}
Panel logic is available **only in Rebecca Premium**, and only while a valid license is active. The page is in the sidebar under **System → Panel logic** and is shown to `sudo` and `full_access` admins; without an active license it shows "Panel logic rules need an active premium license." and the rules API answers `402`. If the license lapses, your saved rules are kept but the panel quietly goes back to the default rules until the license is active again; no reload is needed for that.
{{< /callout >}}

## How a rule is chosen

Each rule has four parts:

- **Situation** — the moment the panel must decide something, for example "When a user reaches the data limit".
- **For** — who the rule is for: everyone, an admin role, a specific admin, a specific service, a specific node, or an admin and service together.
- **When** — optional conditions, for example "Hour of day (0-23) >= 8". With no conditions the rule always applies.
- **What happens** — the outcome: a new status, a quota charge or refund, blocked actions, and so on.

When several rules fit, the most specific one is used: admin and service together, then admin, then node, then service, then role, then everyone. If the most specific rule's conditions do not match, the panel falls back to the next level. Every situation must keep at least one enabled rule for everyone; the page warns you and blocks **Save** until that is true again.

The eight tabs group the situations: **Users**, **Admins: created traffic**, **Admins: used traffic**, **Admins: general**, **Nodes**, **Built-in**, **Test**, and **Log**. A number in a tab label, such as `Users (2)`, counts your custom rules in that group.

## Step 1: Users

The **Users** tab decides what happens to a user over time: limits, expiry, on-hold, next plans, resets, and deletion.

{{< panel-shot "panel-logic-users" "Step 1: The Users tab of Panel logic" >}}

1. **Tabs** — switch between the five rule groups, the built-in rules, the test, and the log.
2. **Search** — finds rules in the current tab by situation, admin, service, or note. **Show** next to it filters to custom rules, defaults, rules with conditions, or turned-off rules, and **Add a rule for** starts a new rule for a situation.
3. **A custom rule** — here resellers' users get 2 GB of grace before they become limited, while the **Default** rule above it still applies to everyone else. Click a row to edit it; the switch turns it on or off.

| Situation | Default | What you can change |
|---|---|---|
| When a user reaches the data limit | Status becomes **Limited** | New status (limited, disabled, or expired) and grace: extra GB and extra percent allowed before it applies |
| When a user expires | Status becomes **Expired** | New status and grace days and hours |
| On-hold users | Starts on first connect or timeout; on timeout the user is activated | Start only on connect, only on timeout, or either; on timeout activate, expire, or delete |
| Next plans | Next plans start on their own | Turn automatic next plans off for a role, service, or admin |
| Bringing users back | Limited and expired users come back when they fit again | Stop automatic recovery for limited users, expired users, or both |
| Scheduled usage reset | Reactivates limited users and clears next plans | Keep limited users limited, or keep their next plans, after a periodic reset |
| Automatic deletion of old users | Expired users are deleted after the usual delay | Which statuses (expired, limited, disabled) and after how many days; `0` keeps the default delay |
| What happens to deleted users | Deleted users are kept in the database | **Remove for good** after a number of days instead — this hard-deletes the user rows and cannot be undone |

{{< callout type="warning" >}}
Automatic deletion and "Remove for good" really delete. Start with a long delay, test the rule, and check the **Log** tab after the first run before you shorten it.
{{< /callout >}}

## Step 2: Admins on created traffic

This tab is only for admins, or admin services, whose traffic limit counts the traffic they **hand out** to users. The rules decide what is taken from or given back to that quota.

{{< panel-shot "panel-logic-created" "Step 2: Admins on created traffic" >}}

1. **An admin-and-service rule** — `partner` is charged only half the user limit when creating users on the Germany service. Admin and service together is the most specific scope, so it wins over a rule for the admin alone or the service alone.
2. **A rule with conditions** — resellers pay half of what the user used when they reset usage by hand, but only between 08:00 and 22:00. Outside those hours the default rule (all of what the user used is taken) applies again.

| Situation | Default |
|---|---|
| Creating a user | The full user limit is taken from the quota |
| Changing a user's data limit | The change is taken; shrinking a limit gives quota back |
| Resetting a user's usage by hand | What the user used is taken again from the owner admin's quota; the reset is refused when it does not fit |
| Scheduled usage reset | The full user limit is taken again |
| Deleting a user | What the user used is given back, only when the delete usage cap is on |
| Moving a user to another service | The old service gets its limit back and the new service is charged |
| A next plan starts | Nothing is taken |
| When the created traffic quota is full | Create, edit, delete, reset usage, revoke, next plan, and bulk actions are blocked |

For every charge and refund you choose the amount: nothing, the full user limit, what the user used, what is left, the change, or a fixed amount in GB — then a percent of it, an optional cap, and an optional "only if usage is at least" floor. A full created-traffic quota never disables the admin or their users; it only blocks the actions you keep blocked.

## Step 3: Admins on used traffic, general, and nodes

The **Admins: used traffic** tab is for admins whose limit counts what their users **actually use**. These rules decide how user traffic is counted and what happens when the limit is reached.

{{< panel-shot "panel-logic-used" "Step 3: Admins on used traffic" >}}

1. **Tabs** — created-traffic and used-traffic rules are separate on purpose: an admin follows the group that matches their traffic mode, so a charge rule in one group never surprises an admin in the other.
2. **A counting rule** — traffic on the Finland service counts at 80 percent toward the admin limit. Counting can also be turned off, and the service usage coefficient can be applied or ignored. The user's own usage, the service's raw usage, and wallet billing are not changed by this rule.

| Situation | Default |
|---|---|
| Counting user traffic | Counted in full, with the service coefficient |
| Resetting usage by hand, scheduled reset, deleting a user | Nothing is given back; the usage stays counted |
| When the admin uses up the traffic limit | The admin and their users are disabled and come back on their own |
| When a service of the admin uses up its limit | That service's users are disabled and come back on their own |
| Actions blocked while a service is out of traffic | All seven actions are blocked in that service |

**Admins: general** applies to every admin, whatever the traffic mode: which user statuses count toward the users limit (active and on-hold by default), what happens when the admin account expires, and whether resetting an admin's usage zeroes the used traffic, the created traffic, or both.

**Nodes** has one situation: when a node reaches its own data limit it becomes limited. Scope the rule to one node to keep that node up instead.

## Step 4: Editing a rule

Click any row, or pick a situation in **Add a rule for** and press **Add rule**. The dialog title is the situation and the line under it, starting with "Today:", tells you the current behaviour before you change anything.

{{< panel-shot "panel-logic-editor" "Step 4: The rule editor" >}}

1. **Name or note** — optional, up to 120 characters. A clear name such as "Resellers pay for resets" makes the table and the log readable later.
2. **Who this rule is for** — admin role, specific admin, and specific service can be combined; node rules pick a specific node instead. Leave everything on **Any** for a rule for everyone.
3. **Only when** — optional conditions. Each row is a field, an operator (`is`, `is not`, `>`, `>=`, `<`, `<=`, `is one of`, `is none of`, `is empty`, `is not empty`), and a value. With more than one condition you choose **All conditions** or **Any condition**. Fields include the admin's role and traffic mode, the service, the user's status, limit, usage, usage percent, and days left, plus the hour of day and day of week — so "charge resets only at night" is a real rule. Clock conditions use the **server's** local time.
4. **What happens** — the outcome for this situation. Quota rules show the amount, percent, cap, and floor; status rules show the new status and grace; block rules show the actions as switches you can turn off one by one.
5. **Summary** — one line that reads the whole rule back to you: who, if what, then what happens. Read it before you apply.
6. **Apply** — puts the change into the page draft only. Nothing is saved, and nothing changes in the panel, until you press **Save** on the page and reload the panel.

The **Enabled** switch keeps a rule in the list but ignored, which is handy for a seasonal rule you turn on a few times a year. Row actions also offer **Duplicate**, **Turn on/off**, **Restore this situation** (back to the catalog default for that one situation), and **Delete**.

## Step 5: Search, bulk actions, import, and export

{{< panel-shot "panel-logic-search-bulk" "Step 5: Search and bulk actions" >}}

1. **Search** — here `grace` leaves only the two custom rules with grace in their note, in the current tab.
2. **Bulk bar** — tick rows to turn several rules on or off, or delete them together. Like every edit on this page, bulk changes are draft-only until **Save**.

In the toolbar, **Export** downloads all rules, including unsaved draft changes, as `rebecca-rules-YYYY-MM-DD.json`. **Import** loads such a file and replaces the whole draft — check the result tab by tab, then save. Export before a big change and you always have a way back. **Restore defaults** is different: it asks for confirmation and immediately replaces every saved rule with the built-in defaults; the panel still needs a reload before they apply.

## Step 6: Test a scenario

The **Test** tab is a dry run: nothing is applied, and it includes the changes you have not saved yet, so you can check a draft before saving it.

{{< panel-shot "panel-logic-test" "Step 6: Test a scenario" >}}

1. **Situation and who** — pick the situation, the admin role, and optionally a specific admin and service, plus the user's status, limit, usage, days left, and the hour of day.
2. **Run test** — sends the scenario with your current draft rules.
3. **Result** — the quota change or new status, and the rules that were used. Here a reseller resetting a user who used 4 GB is charged 2.00 GB: half of the usage, exactly as the rule in Step 2 says. "No rule matched" means the built-in behaviour applies.

Two limits to know: the test hour is your browser's local hour while real rules use server time, and node-scoped rules cannot be picked in the test form. Every test is written to the log with a **Test** badge.

## Step 7: Save, then reload the panel

Editing, applying, importing, and bulk actions only change the draft on the page. A bar at the bottom offers **Discard changes** and **Save** while the draft differs from the saved rules, and the browser warns you if you try to leave with unsaved changes.

{{< panel-shot "panel-logic-pending" "Step 7: Saved rules waiting for a reload" >}}

1. **Pending banner** — after saving, the saved rules are not active yet. Press **Reload the panel** to apply them; the banner clears once the panel is back with the new rules.
2. **Save** — stores the draft. It stays disabled while nothing changed, or while a situation has no enabled rule for everyone; the page names the missing situations so you can fix them first.

Plan rule changes like a small deployment: export first, edit, test the scenarios that matter, save, reload, then watch the log.

## Step 8: The rule log

{{< panel-shot "panel-logic-log" "Step 8: The rule log" >}}

1. **Refresh** — loads the latest decisions again.
2. **Test badge** — marks dry runs from the Test tab, so they are never mistaken for real charges.
3. **Result** — the quota change in GB, the new status, or "Removed for good" for a purged deleted user.

The log records quota charges and refunds, dry-run tests, and purged users, newest first. Status and policy decisions, such as a user becoming limited or an admin being disabled at the limit, are not written here; check the user's or admin's own history for those.

## Step 9: Built-in rules

{{< panel-shot "panel-logic-builtin" "Step 9: Built-in rules" >}}

1. **The note** — these always apply and cannot be changed or removed. There is no switch and no edit button on this tab.
2. **Each rule** — a lock, a short title, and one sentence of description.

The 14 built-in rules cover the guard rails around your rules: a reseller tree shares one users limit; full-access admins have no quota; created traffic needs a finite user limit and a limit cannot go below the usage; an empty reseller pool blocks new users; the wallet must cover the charge and bills real usage whatever the counting rule says; deleting is checked against the delete cap; quota changes are logged; created traffic is still recorded in used mode; services count raw traffic; bringing an admin back respects the users limit; a next plan is applied before the status changes; and nodes follow the status.

## Recipes

- **Grace for one service** — Users tab, add a rule for "When a user reaches the data limit", scope it to the service, set extra GB or percent. Everyone else keeps the default.
- **Resellers pay for resets** — Admins: created traffic, add a rule for "Resetting a user's usage by hand", scope role `reseller`, amount "What the user used", percent `50`. Add hour conditions if it should only apply in working hours.
- **Keep a node up** — Nodes tab, add a rule for "When a node reaches its data limit", pick the node, set the outcome to keep it running. Watch that node's traffic yourself; the panel will no longer stop it.

## Troubleshooting

| Symptom | Check |
|---|---|
| The page says a premium license is needed | The license is missing or expired; enter or renew it in **Settings**, then reload the panel |
| My rule does nothing | Is it enabled, saved, **and** applied with **Reload the panel**? Does its scope match this admin's traffic mode — created rules never apply to used-traffic admins |
| A narrower rule is ignored | A more specific rule may be winning, or its conditions may not match and the panel fell back; run the same scenario in **Test** |
| Save is disabled | Nothing changed yet, or a situation has no enabled rule for everyone; the banner names it |
| The test result differs from real behaviour | The test uses your draft and your browser's hour; real rules use the saved rules and server time |
| Rules stopped applying | Check the license first; without an active license the defaults run and your rules wait |

## For API users

The same data is available to `sudo` (Settings scope) and `full_access` admins with an active premium license: `GET /api/settings/rules` returns the situations, rules, defaults, built-in rules, and save state; `PUT /api/settings/rules` replaces all rules; `POST /api/settings/rules/reset` restores the defaults; `POST /api/settings/rules/dry-run` runs a test scenario; `GET /api/settings/rules/audit` returns the log. Saving through the API also needs a panel reload before the new rules apply. See [API Docs](../api-docs/) for the full reference.
