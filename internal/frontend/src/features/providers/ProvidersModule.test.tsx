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

it("presents a failed deletion without discarding data, then refreshes after retry", async () => {
  vi.stubGlobal("confirm", () => true);
  api
    .mockResolvedValueOnce(populated())
    .mockResolvedValueOnce(Response.json({ error: "still linked" }, { status: 400 }))
    .mockResolvedValueOnce(new Response(null, { status: 204 }))
    .mockResolvedValueOnce(Response.json({ providers: {} }));
  show();
  fireEvent.click(await screen.findByTestId("delete-provider-demo"));
  expect(await screen.findByText("still linked")).toBeVisible();
  fireEvent.click(screen.getByTestId("delete-provider-demo"));
  expect(await screen.findByTestId("providers-empty-state")).toBeVisible();
});
it("replaces the editor with the refreshed list after a successful save", async () => {
  const settings = {
    env: { ANTHROPIC_BASE_URL: "https://example.test", ANTHROPIC_AUTH_TOKEN: "fake" },
  };
  api
    .mockResolvedValueOnce(populated())
    .mockResolvedValueOnce(Response.json({ presets: [], categories: [] }))
    .mockResolvedValueOnce(Response.json({ id: "demo", settings, revision: "r1" }))
    .mockResolvedValueOnce(Response.json({}))
    .mockResolvedValueOnce(
      Response.json({ providers: { demo: { ...provider, name: "Renamed" } } }),
    );
  show();
  fireEvent.click(await screen.findByTestId("edit-provider-demo"));
  await screen.findByTestId("provider-api-key-input");
  fireEvent.change(screen.getByTestId("provider-name-input"), { target: { value: "Renamed" } });
  fireEvent.click(screen.getByTestId("provider-save-button"));
  expect(await screen.findByText("Renamed")).toBeVisible();
  expect(screen.queryByTestId("provider-save-button")).toBeNull();
});
