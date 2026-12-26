import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import i18n from "./i18n";
import App from "./App";

const mode = vi.fn();
let desktop = false;
const fetchApi = async (path: string, init?: RequestInit) => {
  switch (path.replace(/^\.?\/api\/v1\//, "")) {
    case "desktop/info":
      return desktop
        ? Response.json({ mode: "desktop", cli: { installedPath: null } })
        : new Response(null, { status: 404 });
    case "desktop/settings":
      return Response.json({ autoUpdateCheck: false, autoStart: false, trayResident: true });
    case "language":
      return Response.json({ language: "en" });
    case "shell-integration":
      return Response.json({ supported: true, installed: true });
    case "providers":
      return Response.json({ providers: {} });
    case "mode":
      return mode(init);
    case "routes":
      return Response.json({ router: { running: false }, routes: [] });
    case "presets":
      return Response.json({ presets: [], categories: [] });
    case "remote-presets":
    case "keychain":
      return Response.json({ enabled: false });
    default:
      return Response.json({});
  }
};
beforeEach(async () => {
  desktop = false;
  mode.mockReset().mockImplementation(async () => Response.json({ isolationMode: "full" }));
  vi.stubGlobal("fetch", fetchApi);
  await i18n.changeLanguage("en");
  window.history.replaceState(null, "", "/#/providers");
});
afterEach(() => vi.unstubAllGlobals());

it("registers desktop settings after detection and reaches each module via hash navigation", async () => {
  desktop = true;
  render(<App />);
  await screen.findByTestId("providers-empty-state");
  await screen.findByTestId("nav-desktop");
  for (const page of ["security", "general", "about", "desktop", "providers"]) {
    fireEvent.click(screen.getByTestId("nav-" + page));
    expect(await screen.findByTestId("module-" + page)).toBeVisible();
    expect(window.location.hash).toBe("#/" + page);
  }
});
async function openMode() {
  window.history.replaceState(null, "", "/#/mode-routes");
  render(<App />);
  const select = await screen.findByTestId("global-mode-select");
  expect(screen.queryByTestId("nav-desktop")).toBeNull();
  return select;
}
it("persists a global mode selection on web", async () => {
  const select = await openMode();
  expect(select).toHaveValue("full");
  fireEvent.change(select, { target: { value: "proxy" } });
  await waitFor(() => expect(mode).toHaveBeenCalledTimes(2));
  expect(JSON.parse(mode.mock.lastCall![0].body)).toEqual({ isolationMode: "proxy" });
  await waitFor(() => expect(select).toHaveValue("proxy"));
});
it.each(["offline", "rejected"])(
  "restores the last known mode when saving is %s",
  async (error) => {
    const select = await openMode();
    if (error === "offline") mode.mockRejectedValue(Error("offline"));
    else
      mode
        .mockResolvedValueOnce(Response.json({ error: "invalid" }, { status: 400 }))
        .mockResolvedValueOnce(Response.json({ isolationMode: "settings-only" }));
    fireEvent.change(select, { target: { value: "proxy" } });
    expect(await screen.findByRole("alert")).toHaveTextContent("Failed to save global mode");
    expect(screen.getByTestId("global-mode-select")).toHaveValue(
      error === "offline" ? "full" : "settings-only",
    );
  },
);
