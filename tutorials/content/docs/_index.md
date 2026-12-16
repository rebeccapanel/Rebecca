---
title: "Panel overview"
weight: 1
description: "The Rebecca panel creates, manages, and troubleshoots users, admins, services, and nodes. Main areas: Users, Account, Settings, Administration, and Reference."
cascade:
  params:
    noindex: true
---

The Rebecca panel is for creating, managing, and troubleshooting users, admins, services, and nodes. This guide is organized by the tasks you do in the panel; start with the section that matches your task.

- [Installation and first setup](installation/) — binary or Docker install, database choice, first admin, SSL certificate and day-to-day commands.
- [Dashboard](dashboard/) — system overview, resource and bandwidth cards, users/admins overviews, history charts, critical failures, update, backup, and restart.
- [Users](users/) — create, search, renew, and troubleshoot accounts, on-hold users, single configs, and bulk actions.
- [Account](account/) — admin messages and automatic alerts in your notifications inbox; your own usage, password, two-factor authentication, and API keys are under Administration.
- [Settings](settings/) — shared panel behavior, Telegram, subscriptions, and node settings. SSL certificates have their own page under Administration.
- [Reference](reference/) — the user dialog guide, status guide, sample user rows, and frequently asked questions.

<p class="rb-admin-only"><a href="admin/">Open administration guides</a> — admins and roles, services, groups, hosts and nodes, Wallet, Resellers, MyHosts, AI access (MCP), phpMyAdmin, external apps, SSL certificates, subscription placeholders, the Telegram bot, monitoring, and diagnostics, for privileged administrators.</p>

## Quick tips

- To hand over an account in advance, turn on the **On Hold** toggle while creating it so validity counts from the user's first connection; **Expires in (days)** is the validity after that connection.
- Leave a short note on each user about the plan type or account owner, so later searches and renewals are easier.
- If a user has link trouble, take a fresh subscription link or QR code from their row icons.
- Before deleting an account or handing it over again, revoke the subscription so old links stop working.
- The Users search box accepts a username, key, token, UUID, config link, and subscription URL.

- [GitHub](https://github.com/rebeccapanel/rebecca)
- [Telegram](https://t.me/rebeccapanel)
