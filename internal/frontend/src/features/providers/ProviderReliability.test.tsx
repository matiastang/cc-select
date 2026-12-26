import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import i18n from "../../i18n";
import { JsonForm } from "./JsonForm";

const token = "ANTHROPIC_AUTH_TOKEN";

const url = "https://provider.test";
const settings = { env: { ANTHROPIC_BASE_URL: url, ANTHROPIC_MODEL: "m", [token]: "original" } };
const calls = vi.fn();
const get = (id: string) => screen.getByTestId(id);
const change = (id: string, value: string) => fireEvent.change(get(id), { target: { value } });
const save = () => fireEvent.click(get("provider-save-button"));
const json = () => JSON.parse((get("provider-json-textarea") as HTMLTextAreaElement).value);

async function edit(extra: Record<string, unknown> = {}) {
  const onSaved = vi.fn();
  calls.mockImplementation(async (path: string, init?: RequestInit) => {
    if (path.endsWith("/presets")) return Response.json({ presets: [], categories: [] });
    if (init?.method) return Response.json({});
    return Response.json({ id: "demo", settings, ...extra });
  });
  render(<JsonForm mode="edit" id="demo" onCancel={vi.fn()} onSaved={onSaved} />);
  await screen.findByTestId("provider-api-key-input");
  return onSaved;
}

beforeEach(async () => {
  calls.mockReset();
  vi.stubGlobal("fetch", calls);
  await i18n.changeLanguage("en");
});
afterEach(() => vi.unstubAllGlobals());

describe("provider credentials", () => {
  it("resolves the default auth selection without creating an unnamed variable", async () => {
    const onSaved = await edit();
    change("provider-auth-field-select", "");
    expect(Object.keys(json().env)).not.toContain("");
    expect(json().env[token]).toBe("original");
    change("provider-api-key-input", "replacement");
    save();
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    const payload = JSON.parse(calls.mock.lastCall![1].body);
    expect(payload.settings.env).toEqual({ ...settings.env, [token]: "replacement" });
  });
  it("rejects empty names from advanced JSON", async () => {
    await edit();
    change("provider-json-textarea", JSON.stringify({ env: { ...settings.env, "": "invalid" } }));
    save();
    expect(screen.getByRole("alert")).toHaveTextContent(/variable name/i);
    expect(calls.mock.calls.some(([, init]) => init?.method)).toBe(false);
  });
});
