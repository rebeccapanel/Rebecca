---
title: "Services"
weight: 4
description: "Group hosts into a service, assign admins, and monitor usage per service."
adminOnly: true
---

A **service** is a shared plan: a set of hosts assigned to specific admins. A user tied to a service receives that service's protocol and hosts, and their usage is recorded under it. For example, you can create one service per country or per sales plan.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/services">Open Services</a></p>

## Step 1: The service list

The top of the page summarises all services: how many services and hosts exist, total and lifetime usage, healthy and broken hosts, and the user count per service. Each table row shows the service ID, name and description, host and user counts, and usage. Use the search box to find a service by name.

{{< panel-shot "services-list" "Step 1: The service list" >}}

1. **New Service** opens the dialog for creating a service.

2. The **Hosts**, **Users**, and **Usage** columns show each service's size and consumption; a service with no hosts produces no configs for its users.

3. Each row menu offers **Edit**, **View**, **Reset usage**, and **Delete**. **Reset usage** zeroes the service usage counter and does not affect users.

## Step 2: Create a service

The **Create Service** dialog has three tabs: **Details**, **Admins**, and **Hosts**.

{{< panel-shot "services-create-dialog" "Step 2: Create a service" >}}

1. **Name** and **Description**: the service name (required) and a short description shown in the list.

2. **Default admin usage coefficient**: the default admin usage multiplier for this service. Admin usage is user usage × node coefficient × inbound coefficient × this value; you can override it per admin, and leaving that empty uses this service default.

3. On the **Admins** tab, select the admins who may create users for this service. On the **Hosts** tab, select the hosts its users receive, then order the selected hosts by dragging their handle, or with the move-to-top, move-up, and move-down buttons; the saved order is the order users receive them in.

4. **Service inbound**: after saving the service you can create its dedicated inbound (Step 3). Before saving it shows **Not created** and its tag does not exist yet.

5. **Create** saves the service. Edit it afterwards to finish hosts and admins if you skipped them.

## Step 3: Edit a service and its service inbound

The **Edit Service** dialog has the same three tabs and also shows the service's wallet price:

{{< panel-shot "services-edit-dialog" "Step 3: Edit a service and its service inbound" >}}

1. **Wallet price per GB (Credit)**: the wallet price of one gigabyte on this service; empty means free. See [Wallet](../wallet/) for details.

2. **Service inbound** is created with a tag of the form `setservice-<service_id>`. Click **Create inbound** to create it and **Delete inbound** to remove it.

3. **Save changes** stores your edits. Changing hosts affects the configs of every user on the service.

If you select only this service inbound while creating or editing a user and no service is selected, the panel assigns the linked service automatically; the steps and rules are in [Service inbound auto-assign](../service-auto-inbound/). The inbound uses Shadowsocks defaults and should stay without hosts.

{{< callout type="warning" >}}
Deleting a service cannot be undone. If the service has linked users, the panel asks whether to delete them with the service or transfer them to another service; check the transfer target before confirming.
{{< /callout >}}
