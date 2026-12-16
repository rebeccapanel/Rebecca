---
title: "API recipes"
weight: 18
description: "Copy-and-run curl examples for everyday jobs: read usage, renew, disable, reset, revoke a subscription, run bulk actions, and handle errors."
adminOnly: true
---

This page is a cookbook of small `curl` commands for the jobs you do most. It builds on the [API documentation](../api-docs/), which explains authentication, the route families and error codes. All data below is sample data: replace the domain, key and names with your own.

## Setup

Create an API key for the admin the script should act as (see [Admins](../admins/#step-6-admin-api-keys) or [My Account](../my-account/)), then keep it in an environment variable and never in the command history or source control.

```bash
export PANEL="https://panel.example.com"
export REBECCA_API_KEY="rk_replace_with_your_own_key"
```

Every request sends the key in the header:

```bash
curl -s "$PANEL/api/admin" -H "Authorization: Bearer $REBECCA_API_KEY"
```

The panel answers as that admin, with that admin's role, permissions and limits. A call outside those returns `403`.

## Read

One user, by username or by stable ID:

```bash
curl -s "$PANEL/api/user/sample_user" -H "Authorization: Bearer $REBECCA_API_KEY"
curl -s "$PANEL/api/users/by-id/42" -H "Authorization: Bearer $REBECCA_API_KEY"
```

Prefer the ID in an integration that must survive a rename.

A user's usage and the IPs seen for them:

```bash
curl -s "$PANEL/api/user/sample_user/usage" -H "Authorization: Bearer $REBECCA_API_KEY"
curl -s "$PANEL/api/user/sample_user/ips" -H "Authorization: Bearer $REBECCA_API_KEY"
```

A page of users in one service (`offset` and `limit` page through the list):

```bash
curl -s "$PANEL/api/users?service_id=1&offset=0&limit=50" -H "Authorization: Bearer $REBECCA_API_KEY"
```

Server load and resources:

```bash
curl -s "$PANEL/api/system" -H "Authorization: Bearer $REBECCA_API_KEY"
```

## Create and renew

Create a user. `data_limit` is in bytes (10 GB below) and `expire` is a Unix timestamp; leave either out for unlimited:

```bash
curl -s -X POST "$PANEL/api/user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"username": "sample_user", "service_id": 1, "data_limit": 10737418240, "expire": 1893456000}'
```

Renew: change the limit or the expiry and the existing link keeps working.

```bash
curl -s -X PUT "$PANEL/api/users/by-id/42" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data_limit": 21474836480, "expire": 1896134400}'
```

Disable or enable a user by status:

```bash
curl -s -X PUT "$PANEL/api/users/by-id/42" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"status": "disabled"}'
```

A **Limited** user reconnects when you add quota or reset usage, and an **Expired** user when you add time; flipping the status alone fixes neither.

## Reset and revoke

Reset a user's used traffic to zero:

```bash
curl -s -X POST "$PANEL/api/user/sample_user/reset" -H "Authorization: Bearer $REBECCA_API_KEY"
```

Revoke the subscription, so the old link stops working and a new one is issued:

```bash
curl -s -X POST "$PANEL/api/user/sample_user/revoke_sub" -H "Authorization: Bearer $REBECCA_API_KEY"
```

Both need the matching user permission (`reset_usage`, `revoke`).

## Bulk actions

`POST /api/users/actions` applies one action to many users. Select them by `usernames`, by `user_ids`, by `service_id`, or by conditions such as `last_online_days`.

Extend the expiry of two users by 30 days:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "extend_expire", "days": 30, "usernames": ["user_a", "user_b"]}'
```

Add 5 GB to every user of a service:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "increase_traffic", "gigabytes": 5, "service_id": 1}'
```

Count first with a dry run before a destructive action:

```bash
curl -s -X POST "$PANEL/api/users/actions" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"action": "cleanup_status", "days": 60, "statuses": ["expired", "limited"], "dry_run": true}'
```

Rules to know:

- `days` is limited to 1–36500, `factor` to values above 0 up to 1000, and `gigabytes` to values above 0 up to 1,000,000. Larger values are rejected with `400`.
- `delete_users` and `cleanup_status` need the **Delete** user permission, and a delete matching more than 500 users is refused; narrow the conditions.
- The other actions need the **Advanced actions** permission. Activate, disable and the group and tag actions are allowed even when the admin's created-data limit is reached; the rest are not.

## Handle errors

Errors are JSON with a single `detail` field. Branch on the HTTP status, not on the text:

```bash
status=$(curl -s -o response.json -w "%{http_code}" "$PANEL/api/user/sample_user" \
  -H "Authorization: Bearer $REBECCA_API_KEY")
if [ "$status" != "200" ]; then
  echo "Request failed with $status"; cat response.json
fi
```

Back off on `429`, `502` and `503` instead of retrying in a tight loop, and page through large lists. The full status table is in [API documentation](../api-docs/#errors-and-status-codes).

## Safety checklist

- One key per script, with the shortest lifetime that works.
- Try writes on a test user or test service first.
- Use `dry_run` before a bulk delete or cleanup.
- Send the key only in the `Authorization` header over HTTPS, never in a URL.
