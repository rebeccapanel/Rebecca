---
title: "Administration"
weight: 5
description: "Manage nodes, HAProxy, admins, roles, services, groups, Telegram, SSL, hosts, external apps, placeholders, wallet, resellers, MyHosts, MCP, phpMyAdmin, API docs, Xray, monitoring, My Account, usage, service automation, and scheduled backups."
adminOnly: true
---

Administration contains system-wide tasks that can change infrastructure, permissions, or shared services, so most of it is for `sudo` and `full_access` administrators. A few pages also serve standard admins with the matching permission, such as placeholders, MyHosts, and their own wallet.

## Guides

- [Service inbound auto-assign](service-auto-inbound/) — select a service automatically from inbound tags.
- [Telegram backup activation](telegram-backup/) — connect the bot and schedule panel backups.
- [Nodes](nodes/) — create the node in the panel first, copy its install bundle, and connect the node host.
- [HAProxy shared ports](haproxy/) — route several Xray inbounds, TCP services, and websites through shared public ports on selected nodes.
- [Admins](admins/) — create administrators and apply limits.
- [Admin roles](roles/) — understand the access level behind each role.
- [Services](services/) — group hosts into plans, assign admins, and monitor usage per service.
- [Groups](groups/) — organise users and admins, then filter or run bulk actions on a whole group.
- [Telegram bot and notifications](telegram-bot/) — connect the admin bot and choose notification events (bot commands are Coming Soon).
- [External apps](external-apps/) — deploy PHP or static applications such as MirzaBot or Faoxima with their own certificate and database.
- [SSL certificates](ssl-certificates/) — issue, import, renew, and serve TLS certificates by domain.
- [Inbounds](inbounds/) — create the protocol endpoints on the master and nodes, then expose them through hosts.
- [Hosts](hosts/) — turn each inbound into the addresses and options clients receive.
- [Errors and diagnostics](errors-and-diagnostics/) — read problems by severity and open the section that fixes each one.
- [Xray core settings and logs](xray-core/) — edit the core configuration, routing, and logs with care.
- [Usage, live connections, and recent actions](monitoring/) — track traffic, see connected platforms, and roll back recent changes.
- [Logs](logs/) — live Xray log stream per node with level, inbound, and text filters.
- [Diagnostics: checks and results](diagnostics/) — the full catalogue of system health checks and what each result means.
- [Live connections](live-connections/) — online users, IPs, and protocols in a five-minute window.
- [Recent actions](recent-actions/) — admin change history and rollback.
- [Subscription placeholders](subscription-placeholders/) — show clear messages for expired, limited, or disabled subscriptions.
- [Wallet](wallet/) — pay-as-you-go admin balances, per-service prices, recharges, and history (premium).
- [Resellers](resellers/) — resellers create admins under their own volume; own and admins' usage kept apart (premium).
- [MyHosts](myhosts/) — rename, reorder, or hide servers for your own users only.
- [AI access (MCP)](mcp/) — connect AI assistants with tokens, permissions, rules, and memory.
- [phpMyAdmin](phpmyadmin/) — manage the MySQL or MariaDB panel database from inside the panel (full access to open).
- [API recipes](api-recipes/) — copy-and-run curl examples for everyday jobs.
- [API Docs](api-docs/) — offline Swagger UI from /openapi.json, enabled in Settings.
- [My Account](my-account/) — your own usage and limits, password, 2FA, login sessions, and personal API keys.
- [Usage](usage/) — usage by service, admin, and node, history recording and retention, resets, and the limit lifecycle.
- [Panel logic](panel-logic/) — decide what the panel does in each situation: user lifecycle, admin quota, nodes, built-in rules, test, and log (premium).

{{< callout type="warning" >}}
Confirm the target and keep a current backup before changing nodes, roles, or shared integration settings.
{{< /callout >}}
