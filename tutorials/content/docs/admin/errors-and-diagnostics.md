---
title: "Errors and diagnostics"
weight: 9
description: "Read the panel's and nodes' current problems by severity, look up common errors and their fixes, and open the section that controls each one."
adminOnly: true
---

The **Diagnostics** page lists the current problems of the panel and its nodes with their severity levels. Check it first when something stops working; it is more complete than the dashboard, which shows only critical, service-stopping failures on its critical-failures card. This page also catalogues the errors you are most likely to meet — at sign-in, on nodes, in the Xray configuration, and elsewhere — with their usual causes and fixes.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/errors">Open Diagnostics</a></p>

## Step 1: Read the problems

{{< panel-shot "errors-diagnostics" "Step 1: Read the problems" >}}

1. The band at the top counts the **Problems requiring attention**, the failed requests (**Request failed**), and the problems at each severity level.
2. Use **Filter by severity** to show all levels or just one.
3. The problems table has five columns: **Level**, **Source**, **Resource**, **Detail**, and **Section**.
4. **Open section** next to a problem goes directly to the page that controls it.

The page refetches automatically; click **Refresh** to load the current state immediately. In practice the system diagnostics section only loads for **Full access** admins; a Sudo admin sees the page but the data does not load. The full check catalogue is in [Diagnostics: checks and results](../diagnostics/).

## Severity levels

| Level | Meaning |
| --- | --- |
| **Critical** | A failure that stops a service; it also appears on the dashboard. |
| **Error** | A failed operation or broken component that needs action. |
| **Warning** | A condition that can cause a problem later. |

## Sources

The **Source** column names the component a problem comes from:

- **Inbound** and **Host**: for example, a host pointing to an inbound that is missing from the saved Xray configuration.
- **Xray configuration** and **Outbound / proxy service**: configuration and proxy-service failures.
- **Node**, **Node synchronization**, and **Native node service**: node connectivity, pending operations, and services running on a node.
- **Server resources**: problems with the server's resources.
- **TLS certificate**: certificates that are expired or misconfigured; see [SSL certificates](../ssl-certificates/).
- **HAProxy**, **Hosted application / bot**, **Outbound subscription**, **Telegram**, **Backup**, **Webhook**, and **Database**: each component's own failures.
- **Recent runtime warning** and **Recent runtime error**: system messages from the last 15 minutes.

Failed requests from your current browser session are also listed here; they come from the panel's own requests, not from the system.

## Which tool answers what

Diagnostics is one of three troubleshooting views. Picking the right one first saves time:

| Question | Tool | What it shows |
| --- | --- | --- |
| What is broken right now? | **Diagnostics** (this page) | Current problems by severity, each with **Open section** to the controlling page. Recorded failures can lag behind the fix until their stored error clears. |
| What is the core doing at this moment? | [Logs](../logs/) | One node's live Xray log stream, filterable by level, inbound, and text. Best right after a restart or configuration change; it is not an archive of old logs. |
| Who changed what, and can it be undone? | [Recent Actions](../recent-actions/) | The audit trail of administrator changes, with before/after preview and rollback while nothing newer touched the same resources. |
| Why did my last click fail? | **Request failed** cards here | Failed requests from your own browser session only, with the server's message; other admins never see them. |

## Common errors

The tables below quote messages as the panel shows them. A message in the **Detail** column is the recorded text, so search this page for its distinctive words.

### Sign-in and permissions

| Error | Likely cause | Fix |
| --- | --- | --- |
| "Incorrect username or password" | Wrong username or password; the same message covers both, and also an unknown username. | Re-check the credentials. If the password is lost, a senior admin resets it under [Admins](../admins/). |
| "too many login attempts; try again later" | Repeated failed sign-ins from your address hit the login rate limit. | Wait a few minutes and sign in once with the correct password; repeated retries extend the wait. |
| "Invalid authentication code" | Wrong or expired 2FA code, or the phone and server clocks disagree. | Enter a fresh 6-digit code; check the phone's automatic time. After 5 wrong codes in one sign-in, start the sign-in again. |
| 2FA code accepted nowhere and the phone is lost | There are no recovery codes. | A senior admin with the manage-2FA permission resets 2FA under [Admins](../admins/); see [My Account](../my-account/). |
| "You're not allowed" / a tab or page is missing | Your role or permissions do not include that section or self permission. | Ask a senior admin to enable the matching permission; the self permissions are listed in [My Account](../my-account/). |
| "A new device must wait 24 hours after login before changing the password or logging out other devices" | This session is under 24 hours old and another active session exists. | Wait out the 24 hours, or use the older, already trusted session. |
| "API keys cannot create new API keys" | The request was authenticated with an API key instead of a signed-in session. | Sign in normally and create the key from [My Account](../my-account/); each admin can hold at most 20 keys. |
| Signed out everywhere after a password or 2FA change | Expected: those changes close all other (password: all) login sessions. | Sign in again with the new password or code. API keys are not revoked by this. |

### Nodes and synchronization

Node problems appear under **Node**, **Node synchronization**, and **Native node service**. The node guide is [Nodes](../nodes/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| "Connection timeout during … for node N" | The master cannot reach the node's address and control port: node down, firewall, or wrong address/port. | Check the node server is up and the control port is open to the master; verify the address in node settings. |
| "Connection refused during …" | The host answers but nothing listens on the control port — the node agent is stopped. | Start or reinstall the node agent on that server, then refresh Diagnostics. |
| "DNS lookup failed during …" | The node hostname does not resolve from the master. | Fix the DNS record or use the node's IP address in node settings. |
| "TLS/certificate error during …" / "server certificate does not match the pinned node certificate" | The node's transport certificate changed or expired, so the master no longer trusts it. | Re-enroll the node transport from node settings so the panel pins the current certificate. |
| "node N rejected … authentication" | The node's credentials no longer match the panel record, for example after a reinstall. | Reinstall or re-enroll the node with a fresh install bundle from the panel. |
| "node N is waiting for its reverse control connection" | The node uses the reverse direction and has not connected to the master yet. | Check the node can reach the master's reverse listener (address, port, TLS) and that the agent is running. |
| "installation command is invalid, expired or already used" | The install bundle was already consumed or has expired. | Generate a new install command in node settings and run that one. |
| Synchronization operation stuck in failed/retrying | A queued change (users, configuration) cannot be applied on the node, usually for one of the reasons above. | Fix the node's connectivity first; the operation retries, and its row clears once the stored error does. New users do not reach the node until it syncs. |
| "no service inbound user was applied for user … on node …" | The user has no host/inbound on that node through any assigned service. | Check the user's service assignment and that the service has a host for an inbound on that node; see [Services](../services/) and [Hosts](../hosts/). |

### Xray configuration and inbounds

Configuration problems appear under **Inbound**, **Host**, **Xray configuration**, and **Outbound / proxy service**. Edit in [Xray core settings](../xray-core/), [Inbounds](../inbounds/), and [Hosts](../hosts/); watch the result on [Logs](../logs/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| "duplicate inbound tag" / "all inbounds must have a unique tag" | Two inbounds in one target share a tag, often after a JSON edit or restore. | Rename one inbound's tag and update hosts and routing rules that referenced it. |
| "port N is already used in target" | Another inbound in the same target already listens on that port. | Give the new inbound a free port, or route both through [HAProxy](../haproxy/) on a shared port. |
| "invalid REALITY private key" / "Reality private key must decode to 32 bytes" | The REALITY private key is empty, truncated, or not valid Base64/hex. | Regenerate the key pair in the inbound editor and update the host's public key to match. |
| Routing rule points at a missing outbound | The outbound was renamed or deleted after the rule was written. | Point the rule at an existing outbound, or recreate the outbound with the referenced tag. |
| Host points at an inbound missing from the saved configuration | The inbound was deleted or renamed, or exists only on another target. | Re-point the host to an existing inbound tag, or restore the inbound. |
| "local proxy port N is already used by outbound …" | Two managed outbounds (Tor, Windscribe, Psiphon) claim the same loopback SOCKS port. | Change one outbound's local proxy port to a free one. |
| "only one Windscribe outbound can run on a node" | A second Windscribe outbound was added to the same target. | Keep one Windscribe outbound per node and route by location instead. |
| Core stopped after saving ("Native node service" error) | The saved configuration is invalid for the core, or a referenced certificate file is missing. | Open [Logs](../logs/) for that node to see the core's own message, fix the named inbound/outbound, and save again; roll the change back in [Recent Actions](../recent-actions/) if it was recent. |

### Certificates

Certificate problems appear under **TLS certificate**, and inside an inbound's or outbound's stream settings under that component instead. Manage them in [SSL certificates](../ssl-certificates/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| Certificate **expiring** (Warning) | A managed certificate is within 30 days of expiry (48 hours for node IP certificates). | Renew it in SSL certificates; check auto-renew is on for issued certificates. |
| Certificate expired, not yet valid, missing, or invalid (Error) | Renewal failed, the imported pair does not match, or the server clock is wrong. | Reissue or re-import a matching certificate/key pair; check the server time. |
| "TLS certificate/private key is missing, invalid or mismatched" on an inbound | The inbound's certificate paths or pasted pair are wrong. | Select a managed certificate for the domain, or paste a matching pair. |
| "managed certificate does not cover …" | The selected certificate was issued for other domains than the hostname in use. | Issue or select a certificate that includes this hostname. |
| Issuance fails in the ACME/certbot step | The domain does not point at this server, port 80 is blocked for the HTTP challenge, or the CA rate limit was hit. | Point DNS at the server, open port 80, wait out any rate limit, then issue again. |
| "certbot is not installed; update Rebecca or install certbot first" | The server lacks the certbot the panel expects. | Update Rebecca or install certbot on the panel server, then retry issuance. |
| "only a valid certificate can be served" / revoked certificate errors | The certificate was revoked or never finished issuing. | Issue a new certificate for the domain; revoked ones must be issued again, not renewed. |

### HAProxy

HAProxy problems appear under **HAProxy**, and a stopped HAProxy service also as a **Native node service** row. Configure it in [HAProxy shared ports](../haproxy/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| "a node can only belong to one HAProxy config" | The node is already a target of another HAProxy configuration. | Remove the node from the other configuration, or add the listener to that configuration instead. |
| "duplicate listener …" / "only one default route is allowed per listener" | Two listeners share address/port, or a listener has two default routes/websites. | Keep one listener per address/port and one default per listener; route the rest by SNI, Host, or Path. |
| "TLS websites require an SNI hostname" | A TLS website route has no hostname to match on. | Set the website's hostname, or make it the listener's single default website. |
| "inbound … does not support this HAProxy matcher" | The chosen matcher (SNI/Host/Path) does not fit that inbound's protocol or transport. | Pick a matcher the inbound supports; the eligibility list is in [HAProxy shared ports](../haproxy/). |
| "route … backend conflicts with listener port" | A route's backend points back at the HAProxy listener itself. | Point the backend at the inbound's own port, not the shared listener port. |
| HAProxy service stopped or erroring on a node | The generated configuration was rejected, or another process holds the listener port. | Open the HAProxy page to re-validate and re-apply; check nothing else listens on the shared port on that node. |

### External apps

Hosted-application problems appear under **Hosted application / bot**; only enabled applications are checked. Manage them in [External apps](../external-apps/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| Application directory or entry point missing | The app's files were deleted or an upload/deploy did not finish. | Redeploy the application from External apps; for custom uploads, re-upload the archive. |
| Runtime listener does not answer (Error), or check timed out (Warning) | The app process crashed or hangs; a timeout means the status is unknown, not proven down. | Restart the application and read its logs; fix the crash (missing dependency, wrong start command) before restarting again. |
| "Node.js application package.json must define a start script" | The uploaded Node.js project has no `start` script. | Add a `start` script to `package.json` and redeploy. |
| "PHP application hosting requires PHP 8.1 or newer" (MirzaBot: 8.2) | The server's PHP is too old for the application. | Upgrade PHP on the panel server, then redeploy. |
| "Telegram did not accept this bot token" / webhook rejected | Wrong or revoked bot token, or Telegram cannot reach the app's domain/certificate. | Paste the current token from BotFather; make sure the app domain resolves and its certificate is valid. |
| Archive rejected: unsafe path, unsupported type, or over 32 MiB | The ZIP contains absolute/`..` paths, special files, or is too large. | Rebuild the ZIP with the app files at its root (`index.php`/`index.html` or `package.json`) under the size limit. |
| "a managed SSL certificate is required for this domain" | The app's domain has no valid managed certificate yet. | Issue the certificate in [SSL certificates](../ssl-certificates/), then deploy again. |

### Subscriptions

Subscription trouble is usually reported by users, not as a Diagnostics row — except **Outbound subscription**, which is the panel fetching someone else's subscription as an outbound.

| Symptom / error | Likely cause | Fix |
| --- | --- | --- |
| Subscription link returns "Not Found" | The link was revoked, the user was deleted, or the token in the URL is wrong or truncated. | Copy a fresh subscription link or QR code from the user's row; revoking invalidates all older links. |
| User sees one dummy config with a message instead of real configs | The user is expired, limited, or disabled and placeholders are on. | Renew, top up, or enable the user; the messages are set in [Subscription placeholders](../subscription-placeholders/). |
| Subscription loads but every config fails to connect | The hosts point at inbounds or nodes that are down or misconfigured, not a subscription problem. | Check Diagnostics for the node/inbound, then the node's [Logs](../logs/); verify the host address and port clients receive. |
| New configs missing from a user's subscription | The user's service has no host for that inbound, or the host is hidden for that admin. | Add the host to the service; check [MyHosts](../myhosts/) visibility for your own users. |
| **Outbound subscription** row with a recorded error | The remote subscription URL is unreachable, returns an HTTP error, exceeds the size limit, or contains no usable links. | Open Core Settings **Outbounds** for that target, fix or replace the URL, and refresh; private/local hosts are rejected by design. |
| "push subscription expired" / web-push alerts stopped | The browser push subscription expired or was revoked by the browser. | Re-enable notifications on that device from the subscription page. |

### Database and server resources

Database problems appear under **Database**; **Open section** leads to [phpMyAdmin](../phpmyadmin/).

| Error | Likely cause | Fix |
| --- | --- | --- |
| "Required database table is missing; the database restore or migration is incomplete" (Critical) | A restore or upgrade stopped halfway, leaving tables such as `users` or `xray_config` absent. | Restore a complete backup or finish the migration before using the panel; do not keep writing to a half-restored database. |
| Saved Xray configuration or diagnostic records cannot be read | Corrupt stored data, often from a manual database edit or a bad restore. | Restore from backup; if you edited rows by hand, undo that edit first. |
| "database is locked" / deadlock errors in runtime rows | Heavy concurrent writes (bulk actions, usage recording) contended for the database. | Usually transient and retried automatically; if it repeats, avoid parallel bulk operations and check disk speed and free space. |
| Memory or disk at least 95% used (Warning, Error when nothing is free) | Logs, backups, or hosted apps filled the disk, or the server is undersized. | Free space (old backups and logs first) or add resources; a full disk also blocks certificate renewal and database writes. |
| "phpMyAdmin is available only for MySQL or MariaDB installations" | This panel runs on SQLite, which phpMyAdmin cannot open. | Manage the database from the server shell, or migrate the panel to MySQL/MariaDB first. |
| "rollback conflict: the affected resources changed after this action" | A newer change touched the same resources, so the older snapshot no longer applies cleanly. | Undo the newer change first, or re-apply the wanted state manually; see [Recent Actions](../recent-actions/). |

## Step 2: Work through the problems

1. Filter to **Critical** first and fix those before anything else.
2. Use **Open section** to go to the page that controls the problem.
3. Change one thing at a time, then **Refresh** to confirm the problem is gone.
4. If the row survives the fix, check whether it is recorded history: a stored error clears only when the operation succeeds again, and recent runtime rows stay for their full 15 minutes. Re-run the failing action in its section and judge by that result.

{{< callout type="info" >}}
A problem that returns after a fix often has a second cause; check related resources, such as the node that serves the inbound, and refresh again. If the breakage followed an admin change, [Recent Actions](../recent-actions/) shows who changed what and may offer a rollback.
{{< /callout >}}
