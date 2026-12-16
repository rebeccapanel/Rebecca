---
title: "Glossary"
weight: 5
description: "Short definitions of the words used across the Rebecca guides: inbound, host, service, node, subscription, placeholder, reseller and more."
---

Short definitions, in alphabetical order, with a link to the guide that explains each one in full.

## A

**Admin** — a person who signs in to the panel. Every admin has a role and permissions. See [Admins](../../admin/admins/).

**API key** — a personal credential (`rk_…`) that lets a script act as one admin. It follows that admin's role and limits and bypasses two-factor authentication. See [API documentation](../../admin/api-docs/).

**Auto inbound** (service inbound) — a dedicated inbound tagged `setservice-<id>` that lets legacy clients choose a service by selecting an inbound. See [Service inbound auto-assign](../../admin/service-auto-inbound/).

## B

**Backup** — one portable `.rbbackup` file with the panel database and, optionally, its files. See [Backup, restore and moving servers](../../backup-restore/).

**Binary install** — the install mode where the panel runs as a system service on the server. The in-panel update, restart and backup buttons work only here. The other mode is Docker. See [Installation](../../installation/).

## D

**Defaults** — the **Settings → Defaults** tab: values that new users, admins, nodes, hosts and services open with. They are suggestions, not locks.

**Diagnostics** — the page that lists current problems of the panel and nodes by severity. See [Errors and diagnostics](../../admin/errors-and-diagnostics/).

## F

**Full access** — the highest admin role. It bypasses every permission key and can only be created on the server or by another full-access admin. See [Admin roles](../../admin/roles/).

## G

**Group** and **tag** — two labels for organising users and admins (and tags also for hosts, inbounds and nodes). An item belongs to at most one group but can carry many tags. See [Groups and tags](../../admin/groups/).

## H

**Host** — what a client is told to connect to: public address, port, name and per-host overrides. A host belongs to one inbound, and one inbound can have many hosts. See [Hosts](../../admin/hosts/).

## I

**Inbound** — a listening endpoint on the panel server or a node: one protocol, one port, with its transport, security layer and keys. See [Inbounds](../../admin/inbounds/).

## L

**License key** — the key that unlocks Premium features such as resellers and the wallet. It is entered under **Settings → Panel → License**.

## M

**MCP** (AI access) — a token-protected tool server at `/api/mcp` that lets an AI assistant work with the panel within permissions you choose. See [AI access (MCP)](../../admin/mcp/).

**MyHosts** — a page where standard and reseller admins rename, reorder or hide hosts for their own users only. See [MyHosts](../../admin/myhosts/).

## N

**Node** — an extra server that runs Xray and serves users for the panel. The panel is the *master*. The connection runs either **Master to node** or **Node to master** (reverse), the second needing no open port on the node. See [Nodes](../../admin/nodes/).

## O

**On hold** — a user whose validity timer starts at the first connection instead of at creation. See [On-hold user](../../users/on-hold/).

**Outbound** — where Xray sends traffic after it enters through an inbound, set in the Xray core settings. See [Xray core settings](../../admin/xray-core/).

## P

**Placeholder** — a single dummy config shown instead of real ones when a subscription is expired, limited or disabled, carrying a message you wrote. See [Subscription placeholders](../../admin/subscription-placeholders/).

**Premium** — the licensed edition of Rebecca. Resellers and the wallet exist only there.

## R

**Reseller** — a Premium admin with a shared traffic pool who can create sub-admins. See [Resellers](../../admin/resellers/).

**Reverse node** — a node installed in the **Node to master** direction: it dials the panel, so it needs no public address.

## S

**Service** — a shared plan: an ordered set of hosts assigned to admins. A user belongs to exactly one service, and the service decides which hosts and protocols their subscription contains. See [Services](../../admin/services/).

**Subscription** — a user account plus the link (and QR code) a client app uses to fetch its configs. See [Create user](../../users/create-user/).

**Sudo** — a global admin role below full access, whose abilities can be narrowed with permission areas. See [Admin roles](../../admin/roles/).

## U

**User** — a customer account with a data limit, an expiry date and a service.

## W

**Wallet** — a Premium pay-as-you-go balance for admins, charged by the gigabytes their users spend. See [Wallet](../../admin/wallet/).

## X

**Xray core** — the engine that carries proxy traffic. Its configuration is edited in the panel and sent to every node that uses it. See [Xray core settings](../../admin/xray-core/).
