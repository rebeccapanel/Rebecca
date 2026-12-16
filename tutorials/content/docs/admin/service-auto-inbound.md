---
title: "Service inbound auto-assign"
weight: 1
description: "Use a service inbound tag to auto-select a service while creating or editing users."
adminOnly: true
---

<span id="section-service-auto-inbound"></span>

Each service can have its own **Service inbound**: a dedicated inbound tagged `setservice-<service_id>` (for example `setservice-1`). It exists for API and legacy (Marzban-style) clients that create or edit users by selecting **inbounds** instead of a service. When such a client selects only that tag, the panel assigns the linked service to the user and applies that service's hosts, inbounds, and limits — exactly as if `service_id` had been sent.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/services">Open Services</a></p>

## How it works

Manual inbound selection was removed in Rebecca v0.2.0: every user must belong to a service, and the user's inbounds are derived from the service's hosts. The service inbound is the compatibility bridge for clients that still send an `inbounds` map:

| Client sends | Result |
| --- | --- |
| `service_id` only | Normal path; the service is assigned directly. |
| `inbounds` containing only `setservice-<id>` | The panel resolves the tag to that service and assigns it. |
| `service_id` **and** the matching `setservice-<id>` tag | Accepted; both must name the same service. |
| `service_id` and a **different** service's tag | Rejected: `400` "service_id does not match the selected service inbound". |
| Any real inbound tag (with or without a service tag) | Rejected: `400` "Manual inbound selection was removed in v0.2.0. Assign a service to the user, or use the service inbound tag setservice-\<id\> for legacy clients." |
| Neither `service_id` nor a service tag (create) | Rejected: `400` "service_id is required. Users must be assigned to a service." |

In the dashboard itself you do not need this feature: the create/edit user dialog has a service selector, and that is what it sends. Create the service inbound only when an external client, bot, or legacy panel integration needs to discover and select the service as an inbound.

## Step 1: Create the service inbound

Open the service on the **Services** page. The **Service inbound** card sits in the **Details** tab of the Edit Service dialog:

{{< panel-shot "service-auto-inbound-edit" "Step 1: Create the service inbound" >}}

1. The tag is derived from the service ID — `setservice-<service_id>` — and cannot be renamed. For a new service the card says "Save the service to generate the tag" and both buttons stay disabled until the service has been saved once and has an ID.

2. The badge shows **Created** or **Not created**, based on whether an inbound with that tag exists in the configuration.

3. **Create inbound** creates it immediately, and **Delete inbound** removes it immediately. Both act at once through the API; they are not part of the dialog's **Save changes**, and cancelling the dialog afterwards does not undo them. Conversely, editing the service's name/hosts still needs **Save changes** as usual.

4. Creating or deleting a service inbound needs a full-access admin, or a sudo admin with the **Services** section permission. Other admins do not get this card's actions, and the API answers `403` "You're not allowed".

The same operations are available through the API (see [API Docs](../api-docs/)):

```bash
curl -s -X POST "$PANEL/api/v2/services/1/auto-inbound" \
  -H "Authorization: Bearer $REBECCA_API_KEY"
# {"detail":"Auto inbound created","tag":"setservice-1","port":23456}

curl -s -X DELETE "$PANEL/api/v2/services/1/auto-inbound" \
  -H "Authorization: Bearer $REBECCA_API_KEY"
# {"detail":"Auto inbound removed"}
```

### What is created

| Field | Value |
| --- | --- |
| Tag | `setservice-<service_id>`, fixed |
| Protocol | Shadowsocks, with empty client list and `network: tcp,udp` |
| Listen | `::` (all interfaces) |
| Port | A free port chosen at random between 10000 and 60000, avoiding ports already used by inbounds in the master configuration |
| Hosts | None. The automatic default host that other host-capable inbounds get is deliberately skipped for `setservice-*` tags |
| Where | Added to the master Xray configuration, recorded in the inbounds table, and a config sync is queued so nodes receive it too |

Because it has no hosts and no clients, the service inbound never appears in any subscription and gives nobody a working config; its only job is to be selectable by legacy clients. It does, however, really listen on its random port on the master (and, after sync, on nodes), so do not be surprised to see it in the inbounds list or in port scans. If every port in 10000–60000 is taken by the master configuration, creation fails with `500` "No available port found"; creating it twice fails with `400` "Auto inbound already exists", and an unknown service ID returns `404`.

{{< callout type="warning" >}}
Keep the service inbound without hosts: do not create hosts for the `setservice-*` tag and do not add such a host to a service. A host would turn the marker inbound into a real, distributable config, and it also blocks deleting the service inbound later. The panel does not stop you from creating such a host manually — it only skips the automatic default host — so this rule is yours to keep.
{{< /callout >}}

## Step 2: Use it when creating or editing a user

A legacy client first lists inbounds (for example `GET /api/inbounds`), finds the `setservice-<id>` tag under Shadowsocks, and then sends it as the **only** selected inbound. The `inbounds` field is a map of protocol name to tag list; the panel reads the tag itself, so the protocol key the client files it under does not change the result, but well-behaved clients send it under `shadowsocks`, matching the inbound.

Create:

```bash
curl -s -X POST "$PANEL/api/user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{
        "username": "sample_user",
        "inbounds": {"shadowsocks": ["setservice-1"]},
        "data_limit": 10737418240,
        "expire": 1893456000
      }'
```

Edit (move an existing user to service 2, or re-assert the current service):

```bash
curl -s -X PUT "$PANEL/api/user/sample_user" \
  -H "Authorization: Bearer $REBECCA_API_KEY" \
  -H "Content-Type: application/json" \
  -d '{"inbounds": {"shadowsocks": ["setservice-2"]}}'
```

The same detection runs on `POST /api/v2/users`, `PUT /api/v2/users/{username}`, and the by-id update route (`PUT`/`PATCH /api/users/by-id/{id}`), because they share the user create/update logic. On update, sending no `service_id` and no service tag leaves the user's current service untouched; sending `service_id: null` is rejected — a user cannot be left without a service.

### Selection rules, exactly

- **Alone**: the service tag must be the only distinct tag in the whole `inbounds` map. Combining it with any real inbound tag gives the "Manual inbound selection was removed…" error above.
- **One service**: two different service tags (for example `setservice-1` and `setservice-2`) are rejected with `400` "Only one service inbound can be selected at a time."
- **Duplicates and formatting**: repeated copies of the exact same tag collapse into one, surrounding whitespace is trimmed, empty strings are ignored, and matching is case-insensitive (`SetService-1` works — but sending both spellings at once counts as two tags and is rejected, so pick one spelling). Leading zeros resolve to the numeric ID (`setservice-001` is service 1); `setservice-0` is invalid.
- **The service must exist and be usable**: an unknown ID returns `404` "Service not found". The acting admin must be allowed to see and use that service (assignment/scope rules from [Services](../services/) and [Roles](../roles/) apply unchanged), and the service must have at least one active host, otherwise creation/move fails with `400` "Service does not have any active hosts". The usual user limits, created-traffic accounting, and permission checks for the target service also apply — auto-assign bypasses none of them.
- **The inbound itself is only a discovery marker**: the panel resolves the tag from the ID inside it. A client that already knows the ID can send `setservice-<id>` even before the inbound is created (or after it is deleted) and the assignment still works; creating the inbound is what makes the service visible/selectable in inbound lists. Do not rely on deleting the inbound to revoke a client's ability to assign that service — revoke the client's credential or service access instead.

## What the assignment applies

Auto-assign is not a partial or special assignment. The user ends up in the service exactly as with `service_id`:

- **Hosts/inbounds/protocols**: derived from the service's enabled hosts, in service order (with the owner's [MyHosts](../myhosts/) adjustments where applicable). The `setservice-*` inbound itself contributes nothing — no host, no client, no subscription entry.
- **Limits and accounting**: the owner's per-service limit row, users limit, created-traffic records, and usage coefficient of the target service apply; moving a user between services records the transfer the same way a manual move does.
- **Subscription placeholders**: if the user later expires, hits the traffic limit, or is disabled, the placeholder messages configured for that service (and admin) apply; see [Subscription placeholders](../subscription-placeholders/).
- **Nodes**: the normal user add/update operations are queued for the nodes serving the old and new services, so configs move with the user.
- **Response**: the returned user object carries the resolved `service_id` and the service-derived `inbounds`; the `setservice-*` tag does not appear in it. A client that reads the user back should expect the real inbounds, not the marker it sent.

## Deleting the service inbound

**Delete inbound** in the card, or `DELETE /api/v2/services/{id}/auto-inbound`, removes the inbound from the master configuration and the inbounds table and queues a config sync to nodes.

- Deletion is refused with `400` "Inbound has hosts assigned. Remove hosts before deleting." while any host uses the tag — remove those hosts first (see the warning in Step 1).
- Deleting a non-existent service inbound returns `404` "Auto inbound not found"; the button is disabled in that state anyway.
- Existing users are **not** affected: they keep their service assignment, hosts, and configs. Only legacy-client discovery of the tag disappears.
- Recreating it later is fine and picks a new random port; nothing else needs to change, because clients select by tag, not by port.

## Deleting the service, and orphans

When a service is deleted (with its users transferred or deleted, per the delete dialog), the panel afterwards tries to delete its service inbound automatically. Two cases can still leave an orphan `setservice-<id>` inbound behind:

- A host was manually created for the tag, so the cleanup deletion is refused. The service deletion itself still succeeds; the failure is only written to the panel log.
- The cleanup hits another error (for example a database problem) after the service row is already gone.

An orphan is harmless but untidy: it keeps listening on its random port with no clients, and a legacy client sending its tag now gets `404` "Service not found", because the service no longer exists. To clean up, delete the tag from the **Inbounds** page like any other inbound (removing its hosts first if it has any). The same applies if someone renamed or deleted the inbound manually from the Inbounds page while the service still exists: the card then shows **Not created** (or the tag no longer matches), and **Create inbound** restores the expected state. Avoid editing the service inbound's tag, protocol, or port by hand — if you must change the port, delete and recreate it instead.

## Dependencies at a glance

| Area | Relationship |
| --- | --- |
| [Services](../services/) | Owns the tag (`setservice-<service_id>`); assignment, hosts, admins, and limits all come from the service |
| [Inbounds](../inbounds/) | The marker is a real Shadowsocks inbound in the master config; visible in the list, synced to nodes, no default host |
| [Hosts](../hosts/) | Must stay hostless; a manual host makes it distributable and blocks deletion |
| [Nodes](../nodes/) | Receive the inbound via config sync; user moves queue the usual node operations |
| [Subscription placeholders](../subscription-placeholders/) | Apply per assigned service once the user is expired/limited/disabled |
| [Admins](../admins/) / [Roles](../roles/) | Creating/deleting the marker needs full access or sudo + Services; assigning users still needs service access |
| [API Docs](../api-docs/) | The `auto-inbound` endpoints and user create/update routes used above |

## Errors

| Status | Detail | Cause |
| --- | --- | --- |
| `400` | Auto inbound already exists | Creating a service inbound that is already there |
| `400` | Inbound has hosts assigned. Remove hosts before deleting. | Deleting while a host uses the tag |
| `400` | Manual inbound selection was removed in v0.2.0… | A real inbound tag was sent, alone or mixed with a service tag |
| `400` | Only one service inbound can be selected at a time. | Two distinct `setservice-*` tags in one request |
| `400` | service_id does not match the selected service inbound | `service_id` and tag name different services |
| `400` | service_id is required. Users must be assigned to a service. | Create with neither field; update with `service_id: null` |
| `400` | Service does not have any active hosts | Target service has no enabled host to give the user |
| `400` | Invalid service inbound tag "…" | Malformed ID inside the tag, e.g. `setservice-0` |
| `403` | You're not allowed | Marker create/delete without full access or sudo + Services; or no access to the target service |
| `404` | Service not found / Auto inbound not found | Unknown service ID in the tag/URL, or deleting a marker that does not exist |
| `500` | No available port found | Every port in 10000–60000 is used in the master configuration |

## Checklist

1. Save the service, give it its real hosts and admins, then **Create inbound** in the Edit Service dialog and confirm the badge says **Created**.
2. Confirm no host uses the `setservice-*` tag, and do not add one later.
3. Point the legacy client at the tag as its only inbound selection; test with a throwaway user and verify the returned `service_id` and inbounds.
4. Remember the marker is discovery, not access control: control who can assign the service through admin credentials and service assignment.
5. Before deleting a service, delete its service inbound first if you want a guaranteed-clean removal; afterwards, check the inbounds list for an orphan tag.
