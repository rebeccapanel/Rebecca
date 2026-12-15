# Per-node management connection

[فارسی](node-control-transport.fa.md)

Rebecca can initiate gRPC to a node, or Rebecca-node can open an authenticated tunnel to the master. The master uses the existing node RPCs in both modes. Traffic from users continues to use the node's configured Xray and VPN endpoints.

Each node can keep a master-to-node proxy and a separate node-to-master proxy. Each path supports a direct connection, HTTP CONNECT and SOCKS5. The host initiating each path connects to its configured proxy. Enter a hostname or an IPv4 or IPv6 address in the proxy host field and supply the port separately. Both bare and bracketed IPv6 addresses are accepted. An explicitly configured proxy is required to work for that path to activate.

## Use Node-to-Master

Select **Node to master** when adding or editing a node. With the default
listener settings, Rebecca starts the listener automatically on TCP 62443
using the panel hostname and TLS certificate. If the listener is not ready,
the form links a full-access administrator to **System → Settings → Nodes**.
That tab shows the last listener problem and the settings for fixing it. It
also groups the panel-wide node usage recording preferences.

**Automatic** uses the primary panel hostname. Rebecca can identify it from
an explicitly configured gateway certificate with a single concrete DNS or
IP subject alternative name, or from an unambiguous managed TLS certificate
when the gateway uses Certificate Manager. With a wildcard, multiple names,
or TLS termination in an external reverse proxy, enter the panel's hostname
in the dashboard. Rebecca remembers that choice. An operator can also seed
detection with `REBECCA_PANEL_DOMAIN`. Rebecca uses the matching gateway
certificate or a uniquely matching Certificate Manager certificate enabled
for serving TLS. If several certificates are suitable, select one in
**Custom**. Request headers, subscription URLs, and external app settings
never select the primary host.

**Custom** lets you select the advertised DNS hostname or IP address, its
public TCP port, and a certificate from **Manage certificates** or the
configured gateway pair. An IP endpoint requires that IP in the certificate's
SAN. A wildcard server certificate can cover the corresponding concrete name.
The advanced section sets the local TCP port and optional bind address.
Rebecca can listen on an internal address or port while advertising a
different public endpoint for NAT or a TCP load balancer. Configuration
applies live after validation. If the socket is already in use, the previous
configuration remains active. To switch between overlapping local addresses
on the same port, first move any dependent nodes to a working direct route,
then disable the listener and re-enable it with the new bind address.

### Network access and installation

Allow access to the chosen TCP port from the nodes or their configured
proxies. The official Docker Compose configuration uses host networking and
mounts `/var/lib/rebecca`. With bridge networking, publish the local TCP
port and use the published port in the advertised endpoint. A load balancer
must pass TCP through with TLS intact. Configure firewall and NAT rules in
your network infrastructure. The dashboard's **Listening locally** status
means the local socket is bound. Use **Test saved connection** after enrollment
to check the node's authenticated connection. Binary and Docker upgrades with
no saved listener settings use the automatic default. An explicit disable
remains in effect across restarts.

### Certificate renewal and trust changes

Use the existing Certificate Manager to issue, import, or renew the selected
certificate. Rebecca verifies the advertised hostname and chain, uses
TLS 1.3, and keeps the existing node enrollment and revocation checks. For a
public certificate, the node receives a verified root from the panel's system
trust store. For a private CA, include the root and required intermediates
with the imported full chain. A self-signed certificate is its own trust
anchor.

Rebecca remembers the trust bundle that nodes received and uses a renewed
certificate for the next TLS handshakes once it validates against that bundle.
Existing tunnels stay open. Certificate Manager rejects replacing a selected
certificate with one that would break that trust or deleting or revoking the
selected certificate. If an external tool replaces configured gateway files,
Rebecca retains the previous usable pair in memory and shows a certificate
error. Restore a compatible pair before the previous certificate expires or
the gateway restarts.

Changes to the advertised host or port, local bind, trust roots, and listener
disablement can strand enrolled or pending nodes. Rebecca guards these changes
while a node has either a requested or active Node-to-Master route. To change
them, move each node to a verified Master-to-Node route and wait for its active
direction to update. For a reverse-only node, enable its inbound management
listener first as described below. Apply the new configuration and move the
nodes back. For an incompatible CA change, select the new certificate under a
different record if possible, or disable the listener after migrating the
nodes before replacing its selected certificate. Plan a maintenance window
when a working direct route cannot be established.

### State key and backups

On first activation Rebecca generates a 32-byte state key and stores it in
`$REBECCA_DATA_DIR/node-control.key` with mode 0600. It encrypts reverse
proxy passwords independently of the forward-proxy key. Include this file
and the certificate files in a protected data-directory backup alongside the
database. If you supply `REBECCA_CONTROL_STATE_KEY`, keep an equivalent
protected backup of that value. Restore the matching key and certificates
before startup. A missing or mismatched key stops reverse activation instead
of replacing the credentials. Use one active gateway to manage the listener
and its nodes. A database-only import that changes the listener settings
requires reapplying them or restarting after restoring the supporting files.

### Existing environment configurations

The following settings still configure the listener explicitly. If any of
the listener, advertised endpoint, or TLS file variables are present, that
configuration takes precedence over dashboard settings. A state-key variable
by itself supplies the key for dashboard configuration.

```dotenv
REBECCA_CONTROL_LISTEN="0.0.0.0:62443"
REBECCA_CONTROL_ENDPOINT="master.example.com:62443"
REBECCA_CONTROL_TLS_CERT="/path/to/fullchain.pem"
REBECCA_CONTROL_TLS_KEY="/path/to/privkey.pem"
REBECCA_CONTROL_TLS_CA="/path/to/issuer-ca.pem"
REBECCA_CONTROL_STATE_KEY="<base64-encoded random 32-byte key>"
```

For file-based configuration keep the same existing key. Set the CA file to
the appropriate root or trust bundle to retain trust across routine
certificate renewal. With a self-signed certificate the CA file can be
omitted. A listener configuration error is reported in System → Settings → Nodes.
The panel's API and existing direct nodes remain available.

To migrate from the environment, first move existing reverse nodes to a
verified direct route. Keep the existing `REBECCA_CONTROL_STATE_KEY` value
so the dashboard can still decrypt saved reverse proxy credentials. Remove
the listener, endpoint and TLS file variables, restart the panel, confirm
the automatic listener in System → Settings → Nodes, and switch the nodes back.

## Switch an existing node

Open the node's edit form and select **Connection direction**. The **Proxy settings** section shows the profile for the selected direction. Rebecca stores each direction's profile separately. Enter the node's address and control port when selecting master-to-node, then save the form.

For a master-to-node proxy, enter the proxy host and TCP port separately in the node form. The proxy must be reachable from the master and must allow TCP connections to the node's control port. With HTTP CONNECT or SOCKS5 enabled, the master sends the node's hostname to the proxy. Proxy usernames and passwords preserve leading and trailing spaces. Re-enter any credential that an older panel version saved with those spaces removed.

The management RPCs use mutual TLS through the proxy. The HTTP CONNECT and SOCKS5 authentication exchange happens before this TLS session. Use a protected network path to the proxy when sending a password.

Both proxy passwords are write-only. Leave the password field empty to keep the saved password, or select **Remove saved proxy password** to clear it. A master-to-node proxy edit for a connected node verifies the new route with mutual TLS before saving. If the check fails, the current settings stay active. You can save recovery settings for a node that is already offline.

On upgrade, the master encrypts existing master-to-node passwords with the private key file `/var/lib/rebecca/node-proxy.key`. Set `REBECCA_NODE_PROXY_KEY_FILE` for another persistent path. Keep the key separately from database-only backups and restore it before starting the panel with the restored database. Master instances sharing a database need the same key. Backups and database journals created before the upgrade may still contain the original passwords.

An upgraded and reachable node enrolls its public reverse identity automatically. The panel reports the requested and active directions while Rebecca verifies and activates the new path. A proxy failure during preparation leaves the previous route active. While an activation is awaiting confirmation, restore the requested path. Rebecca retries the same generation to resolve an interrupted activation. If the node was configured to listen only in reverse mode, enable its management listener and allow the incoming connection before requesting master-to-node mode.

## Diagnose the management connection

Select **Test saved connection** in the node's edit form or installation dialog. The read-only test checks the saved active direction, including while a requested direction awaits activation.

For master-to-node, the panel opens a temporary authenticated connection through the saved route, then sends a management health request. For node-to-master, the panel sends the health request through the active reverse session. If the node has yet to open a session, check its service logs and its outgoing path to the panel. The panel can report an absent session, a revoked identity or an unavailable listener from its side. A reachable management service can report that its runtime is stopped.

API clients with full access can call `POST /api/node/{node_id}/transport/diagnostics` with an empty body. HTTP 200 contains the diagnostic `status`, `stage`, `code`, active direction and generation, and duration in milliseconds. `runtime_running` is present when the node returned runtime state. Use `code` to look up the cause or the next check. A missing node returns HTTP 404.

## Install a fresh node from the dashboard

On the master, place a trusted build of the matching Rebecca-node agent in
`/var/lib/rebecca/node-install/rebecca-node-linux-amd64` or
`rebecca-node-linux-arm64` for the node CPU. The gateway must have read
access. Supply additional architectures using the same filename convention.
Use `REBECCA_NODE_INSTALL_ARTIFACT_DIR` to select another directory. Set this
up once per panel release. For example, from the matching Rebecca-node checkout,
an administrator can stage the Linux amd64 executable with the following commands.

```sh
build_dir=$(mktemp -d)
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o "$build_dir/rebecca-node-linux-amd64" ./cmd/rebecca-node
sudo install -d -m 0755 /var/lib/rebecca/node-install
sudo install -m 0644 "$build_dir/rebecca-node-linux-amd64" /var/lib/rebecca/node-install/
```

Open the dashboard over HTTPS. Choose the connection direction, fill in the
node's details and any proxy settings, then add the node. Select **Create install
command**, copy it, and run it as root on a fresh Linux systemd server. The
node needs HTTPS access to the panel, its package repositories and the Xray
release. In master-to-node mode the installer listens on the saved control port,
which must be reachable from the master or its proxy. In node-to-master mode
the node uses the configured master endpoint and reverse proxy. The installer
uses a dedicated service named `rebecca-node-<id>`. Check the status in the
setup dialog or at the top of the node's edit form.

The command contains a 15-minute single-node bearer credential. Treat the
clipboard and shell history as sensitive until it is consumed or expires.
Issuing a replacement invalidates the previous command. Enrollment is bound to
the saved transport generation. For a reverse installation, the reverse private key stays on the node.
The installer generates a service TLS pair for either direction. Rebecca's inner gRPC
connection uses this pair at both ends, so enrollment transfers it to the master
over HTTPS. The panel stores the enrollment digest and consumes it atomically
with the new identities.

If the final request is interrupted, check the panel first. If still pending,
generate a replacement command and run it on the **same server** with the same
saved settings. The installer reuses the staged identity. For logs, run
`journalctl -u rebecca-node-<id>`. A node installed in node-to-master mode starts with its inbound management
listener closed. To enable a later switch to master-to-node,
set `REBECCA_CONTROL_REVERSE_ONLY=false` and a reachable `SERVICE_HOST` in
its installation's `.env`, restrict inbound access to the master or its proxy,
and restart the node before switching the direction in the panel.

## Bootstrap with no incoming access to the node

1. Create the node record and install its regular gRPC certificate and key as usual.
2. On the node, run `rebecca-node --control-certificate` using the service's data directory and account. Paste the resulting **public** certificate into the management settings, select **Node to master**, and save.
3. Download the bootstrap from the node's management settings. Place it on the node with mode `0600`. Set `REBECCA_CONTROL_BOOTSTRAP` to its path. Set `REBECCA_CONTROL_REVERSE_ONLY=true` to keep the incoming management listener closed.
4. Start the node and verify the direction and connection state in the panel. Keep bootstrap files private. They can contain the proxy credential.

A revoked reverse identity cannot enroll again. To recover a reverse-only node after revocation, use `rebecca-node --rotate-control-certificate`, register the new public certificate, and install the new bootstrap. Replacing a healthy enrolled identity can be staged from a reachable master-to-node route. The regular gRPC certificate and the reverse identity are separate.

VPN session callbacks and template downloads use their existing HTTP endpoints and network settings. Configure reachability for those endpoints when deploying a node with restricted egress.

## Usage during a management outage

Both directions use the same accounting protocol. The node collects counters into its local usage spool, and the master acknowledges a batch after committing its receipt and usage deltas to the database. A retry of that batch uses the same ID. A non-reset preview on an upgraded node reads buffered traffic without consuming runtime counters or acknowledging the batch.

During a management outage, the node checks once a minute for counters that regular collection has not sampled recently. It skips a busy collection and retries later. On a normal systemd stop, the agent takes a final checkpoint before stopping Xray. Update the installer-managed service unit as part of the node upgrade so systemd signals the agent first. Unacknowledged totals are grouped by user, inbound and outbound, so a longer outage does not create one file per poll. Keep the node data directory on persistent storage across restarts.

When the usage spool cannot be loaded or committed, the node reports a storage error in its health details and retries. The management connection remains available. Check free space and filesystem permissions. Preserve a damaged spool and any adjacent recovery file before restoring a known-good copy. Linux filesystems with allocation support reserve space before runtime counters are reset. A sudden loss of the runtime before sampling, or a disk failure between sampling and a durable write, can still lose traffic. Master-side quotas also see offline usage only after delivery.

## Verify the change

Build the Rebecca-node binary and run the cross-project test from Rebecca. Use an official Xray binary that supports the configuration used by your Rebecca-node version.

```sh
REBECCA_E2E_NODE=/path/to/rebecca-node \
REBECCA_E2E_XRAY=/path/to/xray \
go test -race ./internal/app/api -run '^TestControlDirectionEndToEnd$' -v
```

The test uses temporary key material and loopback ports. It exercises the management API, both directions, HTTP CONNECT, SOCKS5, failure during preparation, process restart, and reverse identity revocation and replacement.

Set `REBECCA_E2E_PROXY_BINARY` to a sing-box executable to also run authenticated HTTP CONNECT and SOCKS5 against an independent proxy implementation. This test routes the master and node hostnames exclusively inside sing-box and stops and restarts the proxy in both directions while Xray runs.

To reproduce the node's disk-full recovery test on Linux, provide an empty, dedicated tmpfs of at most 4 MiB. From the Rebecca-node checkout run `REBECCA_TEST_USAGE_TMPFS=/path/to/test-mount go test ./internal/node -run '^TestUsageFullVolume$' -v -count=1`. The test fills this mount, checks accounting and health responses, releases its reservation, then checks delivery and acknowledgment.

Run `TestNodeQuickInstall` with the same node and Xray binaries to verify enrollment
and replay protection. For a first-install system test, set
`REBECCA_E2E_INSTALL_SSH_CONFIG` to an SSH config that defines
`rebecca-install-test` as root on a **disposable amd64 Linux VM with systemd**,
then run `go test ./internal/app/api -run '^TestNodeQuickInstallSystemdVM$' -v -timeout 25m`.
It installs real packages and a system service, interrupts the final enrollment
request and checks the recovered connection through an authenticated proxy.
