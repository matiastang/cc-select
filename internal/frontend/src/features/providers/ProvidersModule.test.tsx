import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import i18n from "../../i18n";
import { ToastProvider } from "../../components/ui";
import { ProvidersModule } from "./ProvidersModule";

const api = vi.fn();
const provider = {
  id: "demo",
  name: "Demo",
  env: {},
  hasKey: false,
  isolationMode: "",
  varKeys: [],
};
const populated = () => Response.json({ providers: { demo: provider } });
function show() {
  render(
    <ToastProvider>
      <ProvidersModule />
    </ToastProvider>,
  );
}
beforeEach(async () => {
  await i18n.changeLanguage("en");
  api.mockReset();
  vi.stubGlobal("fetch", (url: string, request?: RequestInit) =>
    url.endsWith("/shell-integration")
      ? Promise.resolve(Response.json({ supported: true, installed: true }))
      : api(url, request),
  );
});
afterEach(() => vi.unstubAllGlobals());

it.each(["server", "offline", "invalid"])(
  "shows a retryable %s failure instead of the empty state",
  async (kind) => {
    api
      .mockImplementationOnce(async () => {
        if (kind === "offline") throw Error("offline");
        if (kind === "invalid") return Response.json({});
        return Response.json({ error: "unavailable" }, { status: 500 });
      })
      .mockResolvedValueOnce(populated());
    show();
    expect(screen.queryByTestId("providers-empty-state")).toBeNull();
    const retry = await screen.findByRole("button", { name: "Retry" });
    expect(screen.getByRole("alert")).toBeVisible();
    expect(screen.queryByTestId("providers-empty-state")).toBeNull();
    fireEvent.click(retry);
    expect(await screen.findByTestId("provider-card-demo")).toBeVisible();
    expect(screen.queryByRole("alert")).toBeNull();
  },
);
it("keeps the existing card and reports disconnected deletion", async () => {
  vi.stubGlobal("confirm", () => true);
  api.mockResolvedValueOnce(populated()).mockRejectedValueOnce(Error("offline"));
  show();
  fireEvent.click(await screen.findByTestId("delete-provider-demo"));
  await waitFor(() => expect(screen.getByText("Delete failed")).toBeVisible());
  expect(screen.getByTestId("provider-card-demo")).toBeVisible();
});
