---
title: "Admin roles"
weight: 4
adminOnly: true
---

<span id="admin-roles"></span>

Every admin has a role that sets their baseline access level. You choose it when creating the admin and refine the details later on the **Permissions** tab; see [Admins](../admins/) for the full guide.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/admins">Go to Admins</a></p>

## Role comparison

| Role | Access level | Suited to |
| --- | --- | --- |
| **Full access** | Complete control of the panel, including sensitive settings and managing other sudo admins | The owner or primary administrator; keep the count low |
| **Sudo** | Extended operational access, including advanced settings and admin management, without full ownership | Senior technical and support staff |
| **Reseller** | Selling within defined data and user limits; creates and manages their own users and admins | Partners and sellers |
| **Standard** | Manages only their own users and the sections enabled for them | Constrained support staff and trainees |

## Notes

- The role is only a starting point: each admin's data and user limits, expiry date, allowed services, and detailed permissions are set separately. See [Admin roles](../admins/#section-admins-page-guide) for the detail per role.
- Protect **Full access** and **Sudo** accounts with strong passwords and two-factor authentication (2FA), and keep their numbers low.
- If an admin needs only part of the panel, give them a lower role and enable just that part under **Section access**.
- Two self permissions differ by default for standard and reseller admins: **Customize own hosts (MyHosts)** is on, so they can rename, reorder, and hide hosts for their own users, while **Manage own placeholders** is off until granted. Sudo and full-access admins do not use MyHosts; they edit the main hosts.
