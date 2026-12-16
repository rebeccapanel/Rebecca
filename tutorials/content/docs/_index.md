---
title: "Overview"
weight: 1
description: "What Rebecca is, how a user's connection travels through it, and where to begin."
cascade:
  params:
    noindex: true
---

## What is Rebecca {#what-is-rebecca}

**Goal of this page:** by the end of it you will know what Rebecca does, what it deliberately does not do, how a user's connection travels through it, and which words the rest of the documentation uses. Nothing is changed here; this is the map you read before the first journey.

Rebecca is a free, open-source web panel for running a proxy service. You install it on a Linux server, open its dashboard in a browser, and from there you create users, hand each of them a subscription link, connect more servers and watch usage. Underneath, the traffic is carried by [Xray-core](https://github.com/XTLS/Xray-core) and a set of VPN protocols (VLESS, VMess, Trojan, Shadowsocks, Hysteria2, WireGuard, AmneziaWG, OpenVPN and more). The panel's job is to configure those engines for you, keep count of who uses what, and keep everything manageable when there are hundreds of users instead of three.

Three kinds of people meet Rebecca, and the panel is built around them:

- **You, the owner.** You install it, see everything and decide who may do what.
- **Your admins.** People you invite and limit: a helper who adds users, or a seller who looks after their own customers. Each admin sees only what their role allows.
- **Your users.** They never open the panel. They receive a link, paste it into an app, and connect.

Everything you can click in the dashboard is also available through an [API](admin/api-docs/), and an [admin bot in Telegram](admin/telegram-bot/) can send you alerts and backups, so the panel fits the way you already work.

### What Rebecca is not {#what-it-is-not}

Knowing the boundaries saves the most common disappointments:

- **It is not a client app.** Your users still need an app on their phone or computer to connect. Any client that understands subscription links works; [RebConnect](https://github.com/rebeccapanel/RebConnect) is the project's own desktop client.
- **It is not a server.** Rebecca runs on a server you rent or own. It does not provide one, and it needs a domain name with an SSL certificate to open the dashboard.
- **It is not a payment system.** Collecting money from your customers happens outside the panel. The Premium wallet only keeps the pay-as-you-go balance of your admins.
- **It does not choose a protocol for you.** Which protocol survives on your users' networks is something you test and decide; the panel gives you every option and the tools to try them.

{{< callout type="info" >}}
**Example:** you install Rebecca on one server, create one VLESS inbound, a host with your domain, a service called *Standard*, and a user *sara* with 50 GB for 30 days. Sara gets a link, pastes it into an app and connects. Next month you add a second server in another country as a node, put its host into the same service, and Sara's existing link now offers both locations. She changes nothing.
{{< /callout >}}

## How a connection travels {#how-it-works}

Rebecca keeps two things apart on purpose: what the **server does**, and what the **client is told**. That separation is why you can change addresses, add servers or move users between plans without anyone reinstalling anything. Five ideas carry the whole panel:

{{< rb-flow >}}
Inbound | The server side: one protocol on one port, with its keys and security layer.
Host | What the client is told: public address, port and name. One inbound can have many hosts.
Service | A plan: an ordered set of hosts that a group of users receives.
User | A customer account in exactly one service, with a data limit and an expiry date.
Subscription | The user's link. The app opens it and gets one config per host.
{{< /rb-flow >}}

When a user taps connect, this is what happens:

1. **The app opens the subscription link.** It asks the panel for the user's configs.
2. **The panel checks the account.** An active user gets real configs. An expired, limited or disabled user gets a single [placeholder](admin/subscription-placeholders/) with your message instead, so the app shows something useful rather than a broken list.
3. **The configs are built from the user's service.** Every host in the service becomes one config in the order you set.
4. **The app connects to a host.** The connection reaches the inbound behind it, on the master server or on a node, and Xray carries the traffic.
5. **Usage is counted.** Each user's traffic is added up, so limits, expiry and admin quotas can be enforced automatically.

| Layer | What it decides | Where you set it |
| --- | --- | --- |
| Inbound | Protocol, transport, server port, security, credentials | [Inbounds](admin/inbounds/) |
| Host | Address, port, name and per-client overrides for one inbound | [Hosts](admin/hosts/) |
| Service | Which hosts a group of users receives, and in which order | [Services](admin/services/) |
| User | Which service the user belongs to, limits and expiry | [Users](users/) |

{{< callout type="warning" >}}
**Creating a host alone gives it to nobody.** A user receives a host only when the host is in a service and the user belongs to that service. If a user's link is empty, look at the chain from the right: the user's service, its hosts, and the inbound behind each host.
{{< /callout >}}

### Master and nodes {#master-and-nodes}

The server where you installed Rebecca is the **master**: it holds the panel, the database and its own Xray. To offer more locations or spread the load, add **nodes**, which are extra servers that run Xray for the master. A node connects either **Master to node** (the master dials it) or **Node to master** (the node dials the master, so it needs no public address and no open port). Your users do not notice the difference: they only see the hosts you gave them. See [Nodes](admin/nodes/).

## Who does what {#who-does-what}

Every admin has a role, which sets how far they see. Permissions refine it.

| Role | What they see | Typical use |
| --- | --- | --- |
| **Full access** | Everything, and no permission can limit them | The owner. As few people as possible. |
| **Sudo** | All users and services, with areas you can switch off | A trusted co-manager |
| **Standard** | Their own users and the services you assigned | A seller or a helper |
| **Reseller** {{< edition "premium" >}} | Their own users and sub-admins, with a shared quota | A reseller who builds their own team |

The details, with every permission, are in [Admins](admin/admins/) and [Admin roles](admin/roles/).

## A map of the panel {#panel-map}

The dashboard is organised by task. You will use a few pages daily and the rest rarely:

| Page | What it is for | When you open it |
| --- | --- | --- |
| [**Dashboard**](dashboard/) | System load, bandwidth, users and admins at a glance, plus update, backup and restart | Every day; this is the front door |
| [**Users**](users/) | Create, search, renew and troubleshoot accounts | Every day |
| [**Services**](admin/services/) | Plans: which hosts a group of users gets | When you sell a new kind of plan |
| [**Inbounds** and **Hosts**](admin/inbounds/) | The server side and the client side of each protocol | When you add a protocol or change an address |
| [**Nodes**](admin/nodes/) | Extra servers and their connection status | When you add a location |
| [**Admins**](admin/admins/) | People, roles, limits and API keys | When your team changes |
| [**Settings**](settings/) | Subscription, Telegram and panel behaviour | At the start, then rarely |
| [**Diagnostics**](admin/errors-and-diagnostics/) | Current problems, ordered by severity | When something does not work |

A useful habit: start on the dashboard and open another page only when you have a specific question. "Why can't this user connect?" is a **Users** question. "Is a node down?" is a **Nodes** or **Diagnostics** question.

## What you need {#what-you-need}

Before installing, gather three things:

- **A Linux server with root access.** A small one is enough to start. Ubuntu and Debian are the most common choices.
- **A domain name pointing at the server.** The dashboard does not open by IP address, and the certificate for it is issued for the domain. [Installation](installation/) shows exactly how.
- **A few minutes.** Installing is one command, and your first user is a short list of clicks: see [Quick start](quick-start/).

You do not need an account anywhere, a license, or a second server. Add those later if you want them.

{{< callout type="warning" >}}
**Common beginner mistakes:**

- **Opening the dashboard by IP address.** It will never load. Use your domain, or an SSH tunnel for a quick test.
- **Making a host and expecting users to get it.** Put it into a service first.
- **A service with no enabled host.** The panel marks it **Broken**, and nobody in it receives any config.
- **Changing a host's address after users have their links.** The change reaches every subscription at once, so test it on one host first.
- **Updating without a backup.** Database migrations cannot be rolled back. Take a [backup](backup-restore/) first, every time.
{{< /callout >}}

## Words we use {#glossary}

The documentation shares a small vocabulary. Learn these eight words and almost every page becomes easy to read:

| Word | Meaning here |
| --- | --- |
| **User** | A customer account with a data limit, an expiry date and one service |
| **Subscription** | The user's link (and QR code); apps fetch their configs from it |
| **Inbound** | A listening endpoint on a server: one protocol on one port |
| **Host** | What a client is told to connect to; belongs to one inbound |
| **Service** | A plan: an ordered set of hosts that users are placed into |
| **Node** | An extra server that runs Xray for the master |
| **Admin** | A person who signs in to the panel, with a role and permissions |
| **Placeholder** | A one-line message shown instead of configs when a subscription cannot be used |

Interface labels are written in bold exactly as the panel shows them, in both languages of this documentation, so the word you read here is the word you click there. The full list is in the [glossary](reference/glossary/).

## Next {#next}

Follow the pages in order; each one ends where the next begins.

1. [Installation and first setup](installation/): install the panel, create the first admin and get an SSL certificate.
2. [Quick start](quick-start/): create your first inbound, host, service and user, and hand over a link.
3. [Dashboard](dashboard/): a tour of the front page, and how to update, back up and restart.
4. [Users](users/) and [Services](admin/services/): the two ideas that run the day-to-day work.
5. [Troubleshooting](troubleshooting/) and [Security](security/): read these before you have real customers.

{{< callout type="info" >}}
**Check it worked:** you can say, in your own words, what an inbound, a host and a service are; you know why a host alone reaches nobody; and you know whether you will start with one server or add a node. If any of those is fuzzy, read the chain above once more. Every following page builds on it.
{{< /callout >}}

Questions or ideas? The project is on [GitHub](https://github.com/rebeccapanel/Rebecca) and the community is on [Telegram](https://t.me/RebeccaPanel).
