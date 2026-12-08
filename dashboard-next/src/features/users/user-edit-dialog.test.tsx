import { screen, waitFor } from "@testing-library/react"
import userEvent from "@testing-library/user-event"
import { expect, it, vi } from "vitest"

import { UserEditDialog } from "@/features/users/user-edit-dialog"
import { createFetchMock, jsonResponse, renderWithProviders } from "@/test/utils"

it.each([1, null])("renames by ID with service %s even when the list has an older username", async (serviceId) => {
  const account = {
    id: 1042,
    username: "current_name",
    status: "active",
    service_id: serviceId,
    data_limit: null,
    expire: null,
  }
  const updates: unknown[] = []
  const close = vi.fn()
  const mock = createFetchMock(({ url, method, body }) => {
    if (url.pathname === "/api/v2/services") {
      return jsonResponse({ services: [{ id: 1, name: "Primary" }] })
    }
    if (url.pathname === "/api/users/by-id/1042" && method === "GET") {
      return jsonResponse(account)
    }
    if (url.pathname === "/api/users/by-id/1042" && method === "PUT") {
      updates.push(JSON.parse(body ?? "{}"))
      return jsonResponse({ ...account, username: "new_name" })
    }
  })
  mock.install()
  try {
    renderWithProviders(
      <UserEditDialog open target={{ mode: "edit", id: 1042, username: "old_name" }} onOpenChange={close} />,
    )
    const user = userEvent.setup()
    const field = await screen.findByDisplayValue("current_name")
    expect(field).toBeEnabled()
    await user.clear(field)
    await user.type(field, "new_name")
    await user.click(screen.getByRole("button", { name: /save/i }))
    await waitFor(() => expect(close).toHaveBeenCalledWith(false))
    expect(updates).toEqual([{ username: "new_name" }])
  } finally {
    mock.restore()
  }
})
