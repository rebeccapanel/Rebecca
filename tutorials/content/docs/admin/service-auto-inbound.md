---
title: "Service inbound auto-assign"
weight: 1
description: "Use a service inbound tag to auto-select a service while creating or editing users."
adminOnly: true
---

<span id="section-service-auto-inbound"></span>

Each service can have its own **Service inbound**. When you select only that inbound while creating or editing a user, the panel automatically assigns the linked service and applies that service's settings.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/services">Open Services</a></p>

## Step 1: Create the service inbound

Open the service on the **Services** page. The **Service inbound** card sits in the Edit Service dialog:

{{< panel-shot "service-auto-inbound-edit" "Step 1: Create the service inbound" >}}

1. The inbound tag follows the format `setservice-<service_id>`, for example `setservice-1`.
2. The card status, **Created** or **Not created**, shows whether the inbound exists yet.
3. **Create inbound** creates it; **Delete inbound** removes it.
4. Finish with **Save changes** to save the service.

For a new service, save the service first, then create its inbound. The inbound is created with Shadowsocks defaults and must stay without hosts; do not define hosts for it.

## Step 2: Use it when creating or editing a user

1. In the create or edit user dialog, leave the service unselected and choose only that service's `setservice-<service_id>` tag in the inbounds list.
2. The panel assigns the linked service automatically and applies that service's inbounds and hosts.
3. If you select a service manually, the inbound selection is ignored and the service settings are applied.

{{< callout type="warning" >}}
The service inbound must be selected alone; do not combine it with any other inbound tag. If you need manual inbound control, do not use the `setservice-*` tags.
{{< /callout >}}
