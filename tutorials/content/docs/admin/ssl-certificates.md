---
title: "SSL certificates"
weight: 7
description: "Issue, import, renew, and serve TLS certificates for panel domains, hosts, HAProxy, and hosted applications from the SSL certificates page."
adminOnly: true
---

The **SSL certificates** page is a standalone page in the panel. It lists every certificate the panel can serve. Each certificate covers one or more domains. Enabled certificates are selected by domain using SNI, so one panel can serve several domains at the same time. Hosts, HAProxy, and hosted applications use this same list.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/ssl">Open SSL certificates</a></p>

## Step 1: Review the certificate list

The top of the page summarizes how many certificates exist and how many are active. Search by domain, provider, or status, or use the **Expiring in the next 7 days** filter to see certificates that expire within seven days. Click **Get new SSL** to request a new certificate.

{{< panel-shot "ssl-cert-list" "Step 1: Review the certificate list" >}}

1. **Domain** shows the certificate's main domain and its alternative names (SANs).
2. **Status** shows the certificate state, such as active or expiring, together with its provider.
3. **Expires** is the certificate expiry date. Plan the renewal before this date.
4. **Use for panel and subscriptions**: when this is on, the certificate is served for the panel and subscription links and is selected by SNI. The certificate configured in ENV remains the fallback for domains that have no enabled certificate.
5. **Auto-renew** turns automatic renewal on or off. Keep it on for certificates you do not renew yourself.

## Step 2: Get a certificate with Certbot or ZeroSSL

Click **Get new SSL** and choose a provider. To issue on this server, choose **Certbot / Let's Encrypt** or **ZeroSSL**:

{{< panel-shot "ssl-get-certbot" "Step 2: Get a certificate with Certbot or ZeroSSL" >}}

1. **Provider**: choose one of the four options: **Certbot / Let's Encrypt**, **ZeroSSL**, **Node (Let's Encrypt)**, or **Manual PEM**.
2. **Email**: enter a contact email. With free ZeroSSL issuance, the ACME account is registered with this email; no access key is required, and none is stored.
3. **Domains**: enter one or more domains, separated by commas, such as `example.com,sub.example.com`.
4. Click **Issue certificate** and follow the request status in the certificate list.

{{< callout type="info" >}}
ACME issuance requires public port 80 on this server. Point the domain's DNS record to this server before you request the certificate, and make sure port 80 is reachable from the internet and not used by another service.
{{< /callout >}}

## Step 3: Get a certificate for a node

The **Node (Let's Encrypt)** provider issues the certificate on a node:

{{< panel-shot "ssl-get-node" "Step 3: Get a certificate for a node" >}}

1. Set **Provider** to **Node (Let's Encrypt)**.
2. **Email**: enter a contact email.
3. **Node**: select the node the certificate is issued for.
4. **Domain**: enter the certificate domain. Leave this field empty to get a short-lived certificate for the node's own IP address, valid for about a week; in that case **Auto-renew** must stay on so the certificate is renewed before it expires.
5. Click **Issue certificate**.

Node issuance also needs public port 80 and correct DNS for the domain.

## Step 4: Import a manual certificate (Manual PEM)

If you already have a certificate, import it with **Manual PEM**:

{{< panel-shot "ssl-get-manual" "Step 4: Import a manual certificate (Manual PEM)" >}}

1. Set **Provider** to **Manual PEM**.
2. **Domain**: enter one domain for this certificate; an IP address the certificate covers is also accepted.
3. **fullchain.pem**: paste the full text of the `fullchain.pem` file.
4. **privkey.pem**: paste the full text of the `privkey.pem` file, the private key that matches the certificate.
5. Click **Import certificate**.

A manual certificate can only be deleted; it has no renew or revoke action. Import a new certificate before the old one expires.

## Serve a certificate

- Turn on **Use for panel and subscriptions** so the certificate is used for the panel and subscription links.
- The enabled certificate is selected by the server name the client sends (SNI). If a domain has no enabled certificate, the certificate configured in ENV is served as the fallback.
- [External apps](../external-apps/) lists every currently valid certificate (**active** or **expiring**), whether or not **Use for panel and subscriptions** is on. If a domain does not appear there, check the certificate status here first; if the application then serves the wrong certificate, turn the serving switch on for its domain.

## Renew, revoke, and delete

- **Renew** sends a renewal request for an eligible certificate. With **Auto-renew** on, renewal happens automatically.
- **Revoke** revokes the certificate. **Delete** removes it from the panel. Both can interrupt TLS access for clients that use the domain, and neither changes DNS.
- A manual (**Manual PEM**) certificate can only be deleted.
- Before you revoke or delete a certificate, check which hosts, inbounds, HAProxy configurations, and hosted applications use its domain, and make sure a replacement is ready.
- A certificate in use by the **Node-to-Master** listener cannot be revoked or deleted, and renewing or re-importing over its domain is rejected unless the replacement still covers the listener endpoint and verifies against its saved trust. Migrate the affected nodes first, or change the listener certificate in Settings, then retry.

## Troubleshooting

- **The issuance request fails**: confirm the domain points to this server (or, for a node certificate, to that node), that port 80 is reachable from the internet, and that no other service is using the port.
- **Clients still see the old certificate**: confirm **Use for panel and subscriptions** is on for the new certificate and that the domain matches the server name the client sends.
- **Manual import fails**: confirm both files were pasted in full, belong to the same domain, and that the private key matches the certificate.
- **The node IP certificate expired**: this certificate is short-lived, about a week. Keep **Auto-renew** on so it is renewed before it expires.
