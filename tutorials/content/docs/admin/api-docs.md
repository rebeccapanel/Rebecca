---
title: "API Docs"
weight: 17
description: "Offline Swagger UI served by the Rebecca binary; the schema loads from /openapi.json and is enabled in Settings."
adminOnly: true
---

The **API Docs** page shows the full panel API reference as a Swagger UI. The interface is offline and served by the Rebecca binary itself; its schema is loaded from `/openapi.json` on the same panel domain, so reading the docs needs no internet access or external service.

<p class="rb-panel-actions"><a class="rb-panel-button" data-primary="true" href="#" data-panel-route="/api-docs">Open API Docs</a></p>

## Step 1: Enable it

API docs are off by default. To enable them:

1. Go to [Settings](../../settings/), the **Panel** tab, **Runtime settings** section.

2. Turn on **Enable API docs**; it serves the embedded OpenAPI/Swagger UI from `/docs`.

3. Store the change with **Save Settings**, then restart or reload the panel so the docs interface comes up.

While the docs are disabled, the **API Docs** page says so and points back to this setting.

## Step 2: Use the docs

Once enabled, the Swagger UI loads inside this page and lists the documented API routes with their parameters, request body, and responses, including the by-id user routes (`/api/users/by-id/{id}` and its sub-routes) for working with a user across a username change. The same UI is served directly at `/docs/` on the panel domain (`/docs` redirects there), and the schema file itself is at `/openapi.json`, where external tools can read it. While the docs are disabled, the page instead shows an **Open /docs** link to that route.

Enabling the docs does not change API permissions: API calls still need authentication and admin permission, and each admin reaches only what their role allows. The docs and schema themselves, however, are served without a login while enabled, so anyone who can reach the panel address can read the full route list; keep them off unless you need them. Use your own account's API key for applications and scripts; creating keys is covered on the My account page. MCP tokens do not work on the regular API, and vice versa; see [AI access (MCP)](../mcp/).

{{< callout type="info" >}}
If you do not need the API docs, leave them off to keep the panel's visible surface smaller. They can be re-enabled from the same Settings switch at any time.
{{< /callout >}}
