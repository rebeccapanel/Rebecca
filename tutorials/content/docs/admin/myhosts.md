---
title: "MyHosts"
weight: 15
description: "Rename, reorder, or hide servers for your own users only; the main hosts are not changed."
---

The **MyHosts** page lets a standard or reseller admin personalise server names, order, and visibility for their own users only. The panel's main hosts are not changed, and other admins' users keep seeing the original names and order. Sudo and full-access admins do not have this page; their users follow the service order. The page also needs the **Customize own hosts (MyHosts)** self-permission, which is enabled by default.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/myhosts">Open MyHosts</a></p>

## Step 1: Rename, reorder, and hide

The list shows the enabled hosts of your services in the order your users see them in their configs and subscription page; hosts an admin has disabled are not listed:

{{< panel-shot "myhosts-list" "Step 1: Rename, reorder, and hide" >}}

1. **Server name**: type your own name for each server, for example `My Germany server`; the original main-host name is shown under the field and as its placeholder. Leave a name empty — or type exactly the main host's name — to keep following the main host when it is renamed later. Names can be up to 256 characters and may use the same remark variables as a host remark, such as `{DATA_LEFT}`.

2. Drag the handle (Drag to reorder) or use **Move up** and **Move down** to change the server order. Your order overrides the service's host order for your users.

3. The **Visible** switch on each row shows or hides that server for your users; hiding removes it from your users' configs without deleting or disabling the main host for anyone else, and the hidden server stays in this list so you can show it again.

4. **Save** stores your changes and stays disabled until you change something. **Reset to defaults** returns every name, order, and visibility choice to the main host settings; it applies immediately without a confirmation and is disabled when you have no customizations.

## Notes

- New hosts appear at the end with their main name, and deleted hosts are removed automatically; there is nothing to update by hand.
- If your services have no hosts, the page says so and there is nothing to customize; a service with hosts must be assigned to you first. Creating the main hosts is covered in [Hosts](../hosts/).
- If the hosts changed while the page was open, saving reports a conflict: reload the page and make the change again.
- Renaming changes only the display label; the address, port, and connection settings stay those of the main host.
