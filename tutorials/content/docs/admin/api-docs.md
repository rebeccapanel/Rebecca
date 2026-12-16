---
title: "API Docs"
weight: 17
description: "Offline Swagger UI served by the Rebecca binary; the schema loads from /openapi.json and is enabled in Settings."
adminOnly: true
---

The **API Docs** page shows the panel API reference as a Swagger UI. The interface is offline and embedded in the Rebecca binary itself; its schema is loaded from `/openapi.json` on the same panel domain, so reading the docs needs no internet access, CDN, or external service. The schema describes itself as **Rebecca API 0.3.0** (OpenAPI 3.0.3) and currently documents 164 paths with 196 operations.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/api-docs">Open API Docs</a> <a class="rb-panel-button" href="#" data-panel-route="/settings#panel">Open Settings</a></p>

## What this page is — and is not

- The **API Docs** menu entry is shown to full-access and sudo admins. It is a reference and a test console for the same HTTP API the dashboard, bots, and third-party clients use; it is not a separate API and enabling it grants nobody any new permission.
- The documented routes are the supported integration surface. The panel also has dashboard-internal routes that are not in the schema (for example notifications, labels/groups, notes, MyHosts, HAProxy, external apps, defaults, and recent actions). A route missing from Swagger is not proof that it does not exist — but undocumented routes can change without notice, so build integrations only on documented ones.
- Many request bodies are documented as a generic JSON object rather than a strict schema. Swagger then shows the route, parameters, and status codes, but not every accepted field; the operation description and the examples below carry the field-level detail. Test writes against a test service/user first.
- While the docs are enabled, `/docs/` and `/openapi.json` are served **without a login**: anyone who can reach the panel address can read the full documented route list. The API calls themselves still require authentication and permission (see "Authentication"), but the route list alone is information you may not want to publish. Keep the docs off unless you need them.

## Step 1: Enable the docs

API docs are off by default (`api_docs_enabled` in the runtime settings). To enable them:

{{< panel-shot "settings-panel" "Step 1: Enable API docs in Runtime settings" >}}

1. Go to [Settings](../../settings/), the **Panel** tab, **Runtime settings** section. Changing runtime settings needs a full-access admin, or a sudo admin with the **Settings** permission.

2. Turn on **Enable API docs** — "Serve the embedded OpenAPI/Swagger UI from /docs."

3. Store the change with **Save Settings**.

4. **Restart the panel.** The `/docs` and `/openapi.json` routes are registered when the panel process starts, from the saved setting; saving alone does not add or remove them in the running process. The same applies in reverse: after turning the switch off and saving, the docs stay reachable until the next restart.

While the docs are disabled, the **API Docs** page says **API docs are disabled**, tells you to enable them from Settings and restart or reload, and offers an **Open /docs** link. Direct requests to `/docs`, `/docs/*`, and `/openapi.json` then return `404` with `{"detail":"API docs are disabled"}`.

To verify from a terminal (no credentials needed, which is exactly the exposure described above):

```bash
curl -s https://panel.example.com/openapi.json | head -c 200
curl -sI https://panel.example.com/docs
```

The first should return JSON starting with the OpenAPI version and title; the second should answer `301` redirecting to `/docs/`.

## Step 2: Use the Swagger UI

Once enabled and the panel has restarted, the **API Docs** page embeds the Swagger UI in a frame. The same UI is served directly at `/docs/` on the panel domain (`/docs` redirects there with `301`), which is easier to bookmark or open in its own tab. It uses a dark theme and works fully offline.

- Operations are grouped by tag (Admin, Users, Services, Nodes, Core, Settings, and so on — see the catalog below). Expand a group, then an operation, to see its parameters, request body, and documented responses.
- **Authorize** (top right) accepts a bearer credential — paste an API key or a legacy JWT (see "Authentication"). Authorization is persisted in the browser, so it survives reloading the page; on a shared computer, use **Authorize → Logout** when you finish, and never paste a full-access key into a browser you do not control.
- **Try it out → Execute** sends a real request to this panel, with real side effects: a `DELETE` executed here deletes. Because the UI runs on the panel origin, requests can also ride on your signed-in dashboard session even without **Authorize**. Treat the console as production access, not a sandbox.
- The **Schemas** section at the bottom lists the few named models (among them `Error`, `AuthSession`, and `AdminSession`); most bodies are free-form JSON, as noted above.
- External tools can skip the UI and read `/openapi.json` directly — for example to generate a client or to feed an API tester. The file is the same one the UI loads and the same one the [MCP](../mcp/) catalog is built from (plus a small list of extra endpoints MCP adds).

## Authentication

Every documented route except the public ones (the docs themselves, the two login endpoints, `/`, and the subscription routes) requires an authenticated admin. There are three accepted credential types, plus two that deliberately do not work here:

| Credential | How it is sent | Intended for | Notes |
| --- | --- | --- | --- |
| **API key** (`rk_…`) | `Authorization: Bearer rk_…` | Bots, scripts, third-party integrations | Recommended. Personal to one admin; inherits that admin's role, permissions, service scope, and limits, which are re-read from the database on every request. |
| **Legacy JWT** | `Authorization: Bearer <jwt>` | Older Marzban-compatible clients | Issued by `POST /admin/token` or `POST /api/admin/token`. Still accepted, but do not automate username/password login for new integrations. |
| **Dashboard session** | `rebecca_session` cookie | The browser dashboard | Opaque, HttpOnly, server-side session from `POST /api/auth/login`; managed by the browser. Not a credential to copy into scripts. Mutating session requests must also pass a same-origin check. |
| MCP token (`rbmcp_…`) | — | AI assistants on `/api/mcp` only | Rejected on the regular API, and an API key/session is rejected on MCP. See [AI access (MCP)](../mcp/). |
| Subscription identifier | In the `/sub/…` URL | End-user clients | Only renders that user's subscription; it is not an admin credential. |

### API keys

Create keys on the [My account](../my-account/) page, **API Keys** tab (a senior admin can also manage another admin's keys from the Admins page, within the limits on [Admins](../admins/)):

- A key is shown **once**, at creation; only a hash is stored and the list afterwards shows a masked form with creation, expiry, and last-used times. If you lose a key, delete it and create another.
- **Lifetime** is one of `1m` (30 days), `3m` (90 days), `6m` (180 days), `12m` (365 days), or `forever`. Prefer the shortest practical lifetime and a separate key per application, so one leak can be revoked without breaking the rest.
- An admin can hold at most **20** keys; creating a 21st returns `409` ("Too many API keys. Delete an unused key first.").
- An API key **cannot create new API keys** (`403`, "API keys cannot create new API keys") — key creation needs a browser session or another interactive login. Deleting a key revokes it immediately.
- A key stops working when it expires, when it is deleted, or when its owner is disabled, expired, or deleted. Changing the owner's permissions or service assignment takes effect on the next request; there is no cached copy inside the key.

### Legacy JWT

`POST /admin/token` and `POST /api/admin/token` accept `username` and `password` as form data or JSON and return `{"access_token": "…", "token_type": "bearer"}`. The token is an HS256 JWT whose lifetime comes from the panel's `JWT_ACCESS_TOKEN_EXPIRE_MINUTES` setting (default 1440 minutes, i.e. 24 hours). A password reset invalidates JWTs issued before it. Wrong credentials return `401` with "Incorrect username or password", and repeated failures are rate-limited (see "Rate limits and size limits").

### Two-factor authentication and the API

2FA (TOTP) protects **dashboard session login**: after the password step, an admin with 2FA enabled gets a short-lived pending session (5 minutes) and must confirm a 6-digit code before the session becomes active; five wrong codes revoke the pending session. An admin who is required to have 2FA but has not set it up is held in a setup-required state instead.

API keys and legacy JWTs are bearer credentials: no TOTP code is asked per API request, and issuing a JWT with username/password does not run the TOTP step. Treat a key or JWT exactly like the account password — whoever holds it acts as that admin, within that admin's permissions — and prefer short-lived, per-application API keys over long-lived tokens, especially for admins with 2FA.

### Permissions still apply

Authentication only proves who you are. Each route then checks the admin's role and permissions: some routes need any authenticated admin, others need sudo with a specific scope (Nodes, Backups, Subscriptions, PHPMyAdmin, Maintenance, Settings, or Xray) or full access, and standard/reseller admins are additionally limited to their assigned services and users. A `403` with "You're not allowed" usually means the credential is valid but the admin lacks the role, scope, section permission, or service assignment for that route. See [Roles](../roles/).

One compatibility quirk to avoid relying on: the bearer token is also accepted as a `?token=` query parameter. URLs end up in logs, history, and referrers, so always send the `Authorization` header instead.

## Endpoint groups

The schema groups its 196 operations under these tags. Base paths are the common prefixes; the Swagger UI is the authoritative list.

| Group | Operations | Covers | Main base paths |
| --- | ---: | --- | --- |
| Nodes | 31 | Node CRUD, certificates, transport, sync/restart/update, usage, logs, install tickets | `/api/node`, `/api/nodes`, `/api/node-install/…` |
| Admin | 30 | Admin CRUD, permissions, usage, enable/disable, sessions, 2FA, API keys, legacy token | `/api/admin`, `/api/admins`, `/api/auth/…`, `/admin/token` |
| Core | 30 | Xray core status/config/targets, geo files, WARP, access insights, panel Xray helpers | `/api/core/…`, `/api/panel/xray/…`, `/api/xray/{helper}` |
| Users | 22 | User CRUD by username and by stable ID, usage, IPs, reset/revoke, bulk actions | `/api/user`, `/api/users`, `/api/users/by-id/{id}`, `/api/v2/users` |
| Settings | 20 | Panel/runtime, subscription, Telegram, placeholder, certificate, and backup settings | `/api/settings/…` |
| Services | 14 | Service CRUD, admins/limits, usage, users, service auto-inbound | `/api/v2/services` |
| Inbounds | 12 | Inbound CRUD and full config (sudo/Xray scope) | `/api/inbounds`, `/inbounds` |
| My Account | 11 | Own profile, password, API keys, per-node usage | `/api/myaccount/…` |
| Subscriptions | 11 | Subscription rendering and info/usage in client formats | `/sub/…`, `/api/v1/client/subscribe` |
| Hosts | 6 | Host list/replace and per-host status | `/api/hosts`, `/hosts` |
| System | 5 | System statistics and panel maintenance (info, update, restart, soft-reload) | `/api/system`, `/api/maintenance/…` |
| Docs | 2 | This Swagger UI and the schema | `/docs`, `/openapi.json` |
| Home | 1 | Panel home/subscription fallback | `/` |
| Maintenance | 1 | Maintenance status | `/api/maintenance/status` |

Notes on shapes you will meet repeatedly:

- Users can be addressed by username (`/api/user/{username}`) or by stable numeric ID (`/api/users/by-id/{id}` and its sub-routes for usage, IPs, reset, revoke, and next plan). Prefer the ID in integrations that must survive a username change.
- List endpoints accept `offset`/`limit` where documented, plus endpoint-specific filters (for users: `search`, `status`, `service_id`, `owner`, `sort`, and others shown in Swagger).
- Creation usually returns `201` with the created object (users) or `200` with the resulting object (services, keys); deletions often return `204` with no body, but some return `200` with a small status object. Check the operation's documented responses instead of assuming.
- Long-running node/core actions can return `202` (accepted, work queued) or `502` when a node cannot be reached; poll the relevant status/log route instead of retrying blindly.

## Examples (curl)

Sample data only — replace the domain and key with your own, and keep the key out of shell history and source control (an environment variable or secret store is enough for the pattern below).

```bash
export PANEL="https://panel.example.com"
export REBECCA_API_KEY="rk_replace_with_your_own_key"
```

Who am I, and what may this credential do:

```bash
curl -s "$PANEL/api/admin" \
  -H "Authorization: Bearer $REBECCA_API_KEY"
```

List users of one service, first page:

```bash
curl -s "$PANEL/api/users?service_id=1&offset=0&limit=50" \
  -H "Authorization: Bearer $REBECCA_API_KEY"
```

Create a user in a service (`data_limit` is in bytes, `expire` is a Unix timestamp; omit or zero them for unlimited):

```bash
curl -s -X POST "$PANEL/api/user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
        "username": "sample_user",
        "service_id": 1,
        "data_limit": 10737418240,
        "expire": 1893456000,
        "status": "active"
      }'
```

The same create through a service inbound tag, for legacy clients that select inbounds instead of services (see [Service inbound auto-assign](../service-auto-inbound/)):

```bash
curl -s -X POST "$PANEL/api/user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
        "username": "sample_user2",
        "inbounds": {"shadowsocks": ["setservice-1"]},
        "data_limit": 10737418240
      }'
```

Update a user by stable ID, and create/delete a service's auto-inbound:

```bash
curl -s -X PUT "$PANEL/api/users/by-id/42" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"data_limit": 21474836480}'

curl -s -X POST "$PANEL/api/v2/services/1/auto-inbound" \
  -H "Authorization: Bearer $REBECCA_API_KEY"

curl -s -X DELETE "$PANEL/api/v2/services/1/auto-inbound" \
  -H "Authorization: Bearer $REBECCA_API_KEY"
```

Legacy JWT for a Marzban-compatible client (prefer an API key for anything new):

```bash
curl -s -X POST "$PANEL/api/admin/token" \
  -H "Content-Type: application/x-www-form-urlencoded" \
  -d 'username=sample_admin&password=replace_me'
```

## Errors and status codes

Errors are JSON with a single human-readable field:

```json
{"detail": "Service not found"}
```

Branch on the HTTP status, not on the exact `detail` text, which can change between versions. The statuses you will actually meet:

| Status | Meaning here | Typical causes |
| --- | --- | --- |
| `200` / `201` | Success / created | Normal reads and writes; `201` mainly for user creation |
| `202` | Accepted, work queued | Node/core actions that finish asynchronously |
| `204` | Success, no body | Many deletions and logout |
| `301` | Redirect | `/docs` → `/docs/` |
| `400` | Validation failed | Bad fields, manual inbound selection, mismatched `service_id`/service inbound, service without active hosts |
| `401` | Not authenticated | Missing/invalid/expired key or JWT ("Could not validate credentials", with `WWW-Authenticate: Bearer`), wrong login password, wrong 2FA code |
| `403` | Authenticated but not allowed | Missing role/scope/section permission or service assignment; API key trying to create keys; MCP disabled; invalid request origin on session writes |
| `404` | Not found | Unknown user/service/admin/key; docs disabled; wrong path |
| `405` | Method not allowed | Right path, wrong HTTP method |
| `409` | Conflict | Duplicate username, too many API keys, state conflicts on bulk actions |
| `413` | Request body too large | Body over the limit below |
| `422` | Semantically invalid | Some admin/certificate/geo validations |
| `429` | Rate limited | Too many failed logins or 2FA codes; see below |
| `500` | Panel-side failure | Database or unexpected errors; the `detail` may carry the underlying message |
| `502` | Upstream/node failure | Node unreachable or its internal API timed out during sync/actions |
| `503` | Temporarily unavailable | For example the session check during a database hiccup |

Exceptions to the `{"detail": …}` shape: subscription routes return client formats (links, YAML, JSON, profile files) rather than JSON errors, `204` responses have no body at all, and the internal validation route returns `{"valid": false, "detail": …}`. WebSocket routes (core logs, system metrics) upgrade with `101` and are meant for the dashboard, not for polling integrations.

## Rate limits and size limits

There is **no general per-key or per-IP rate limit** on authenticated API calls. The limits that do exist:

- **Login attempts**: after 5 failed logins for the same client IP + username within 5 minutes, further attempts return `429` ("too many login attempts; try again later") with `Retry-After: 300`. A successful login clears the counter. This covers both the session login and the legacy token endpoint, so a bot with a wrong password will lock its own username/IP pair — another reason to use API keys.
- **2FA verification**: 5 wrong codes revoke the pending session and return `429` ("Too many invalid codes"); sign in again to retry.
- **Request body**: 8 MiB for ordinary API routes. A few upload routes allow more (external-app archives, HAProxy templates, phpMyAdmin), and backup import is exempt from the generic cap. Oversized bodies return `413` before the handler runs.
- **MCP** has its own 1 MiB message cap; see [AI access (MCP)](../mcp/).

Because there is no general throttle, be a good citizen anyway: cache list responses, page with `offset`/`limit` instead of fetching everything, and back off on `429`/`502`/`503` instead of retrying in a tight loop — node syncs and usage aggregation are the expensive paths.

## Relation to MCP

[AI access (MCP)](../mcp/) is a separate, token-authenticated tool server at `/api/mcp` for AI assistants. Its endpoint catalog is built from this same OpenAPI schema plus a short list of extra endpoints, and each MCP call is executed through the regular API as the token's admin, additionally limited by the MCP category permissions. Practical consequences:

- Enabling or disabling the API docs does **not** enable or disable MCP, and MCP works while the docs are off.
- Credentials are not interchangeable: MCP tokens (`rbmcp_…`) only work on `/api/mcp`; API keys, JWTs, and sessions only work on the regular API.
- If an AI assistant can do something through MCP, the same operation exists in this API for scripts — and vice versa, within the documented catalog.

## Security checklist

1. Leave the docs **off** unless someone is actively integrating; remember a restart is needed for the switch to take effect either way.
2. While they are on, assume the route list is public to anyone who can reach the panel address. Do not treat an obscure panel domain as protection.
3. Use per-application API keys with the shortest practical lifetime; never share a full-access key with a bot that only manages one service — create a scoped admin for it instead.
4. Send credentials only in the `Authorization` header over HTTPS, never in the URL, and never commit them.
5. In Swagger's **Try it out**, remember you are acting on production with your own session/key; log out of **Authorize** on shared machines.
6. On `401`, check key expiry/revocation and owner status before retrying; on `403`, check role/scope/service assignment — retrying unchanged will not help.

## Troubleshooting

| Symptom | Likely cause | Check |
| --- | --- | --- |
| API Docs page says disabled after enabling | Panel not restarted since saving | Save Settings, restart the panel, reload the page |
| `/docs/` returns `404` "API docs are disabled" | Switch off at last panel start | Enable, save, restart; verify with `curl` above |
| Docs still reachable after disabling | Same, in reverse | Restart the panel; the running process keeps its start-up routes |
| Swagger loads but every call is `401` | No/expired credential in **Authorize**, or session expired | Paste a current `rk_…` key; check owner status and key expiry |
| Calls return `403` "You're not allowed" | Role/scope/service scope of the key's owner | Compare with [Roles](../roles/); try the same action in the dashboard as that admin |
| Login returns `429` | 5 failed attempts for that IP + username | Wait 5 minutes, fix the password, or switch the integration to an API key |
| A route from the dashboard is missing in Swagger | Dashboard-internal route, not in the schema | Build on documented routes only; see "What this page is — and is not" |
| `502` on node actions | Node unreachable or busy | Check node status/logs; retry after the node recovers, do not loop |

Related pages: [My account](../my-account/) for creating API keys, [AI access (MCP)](../mcp/) for AI-assistant access, [Service inbound auto-assign](../service-auto-inbound/) for the legacy inbound-selection flow, [Roles](../roles/) for who may call what, and [Settings](../../settings/) for the enable switch.
