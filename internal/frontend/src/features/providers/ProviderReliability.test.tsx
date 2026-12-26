import { ProviderCard } from "./ProviderCard";
import { presets } from "../../../../presets/presets.json";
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

describe("changing a credential target", () => {
  it.each(["field", "json", "auth"])(
    "invalidates saved keys on %s change before probe and save",
    async (source) => {
      const onSaved = await edit();
      const next = "https://next.test";
      if (source === "field") change("env-field-ANTHROPIC_BASE_URL", next);
      if (source === "auth") change("provider-auth-field-select", "ANTHROPIC_API_KEY");
      if (source === "json")
        change(
          "provider-json-textarea",
          JSON.stringify({ env: { ...settings.env, ANTHROPIC_BASE_URL: next } }),
        );
      expect(get("provider-api-key-input")).toHaveValue("");
      expect(get("probe-test-button")).toBeDisabled();
      save();
      expect(calls.mock.calls.some(([, init]) => init?.method)).toBe(false);
      change("provider-api-key-input", "fresh");
      fireEvent.click(get("probe-test-button"));
      await screen.findByTestId("probe-result");
      save();
      await waitFor(() => expect(onSaved).toHaveBeenCalled());
      const writes = calls.mock.calls.filter(([, init]) => init?.method);
      expect(writes).toHaveLength(2);
      for (const [, init] of writes) {
        expect(init.body).toContain("fresh");
        expect(init.body).not.toContain("original");
      }
    },
  );
  it("drops both saved key types including references, while retaining an explicit new JSON value", async () => {
    const env = {
      ...settings.env,
      ANTHROPIC_API_KEY: "$keychain:cc-select:demo:ANTHROPIC_API_KEY",
    };
    await edit({ settings: { env } });
    change(
      "provider-json-textarea",
      JSON.stringify({ env: { ...env, [token]: "new", ANTHROPIC_BASE_URL: "https://other.test" } }),
    );
    expect(json().env).not.toHaveProperty("ANTHROPIC_API_KEY");
    expect(get("provider-api-key-input")).toHaveValue("new");
  });
});

it("submits the loaded revision, preserving edits on a concurrent update", async () => {
  const onSaved = await edit({ revision: "v1" });
  calls.mockResolvedValueOnce(Response.json({ error: "server conflict" }, { status: 409 }));
  change("provider-name-input", "Draft name");
  save();
  await waitFor(() => expect(calls.mock.lastCall![1]?.method).toBe("PUT"));
  expect(JSON.parse(calls.mock.lastCall![1].body).revision).toBe("v1");
  expect(await screen.findByRole("alert")).toHaveTextContent(/changed.*reopen/i);
  expect(get("provider-name-input")).toHaveValue("Draft name");
  expect(onSaved).not.toHaveBeenCalled();
});

it("keeps the draft and restores the save button if submission loses the connection", async () => {
  const onSaved = await edit({ revision: "v1" });
  calls.mockRejectedValueOnce(new TypeError("offline"));
  save();
  expect(await screen.findByRole("alert")).toHaveTextContent(/save failed/i);
  expect(get("provider-save-button")).toBeEnabled();
  expect(onSaved).not.toHaveBeenCalled();
});

async function createFrom(id: string) {
  const onSaved = vi.fn();
  calls.mockImplementation(async (path: string, init?: RequestInit) => {
    if (init?.method) return Response.json({});
    if (path.endsWith("/presets"))
      return Response.json({
        presets,
        categories: Array.from(new Set(presets.map((p) => p.category))),
      });
    return Response.json(presets.find((p) => p.id === id));
  });
  render(<JsonForm mode="create" initialPresetId={id} onCancel={vi.fn()} onSaved={onSaved} />);
  await waitFor(() => expect(get("provider-save-button")).toBeEnabled());
  change("provider-id-input", "my-provider");
  return onSaved;
}
it.each(["github-copilot", "claude-official"])(
  "creates %s using declared OAuth requirements",
  async (id) => {
    const onSaved = await createFrom(id);
    expect(screen.queryByTestId("provider-api-key-input")).toBeNull();
    save();
    expect(screen.queryByRole("alert")).toBeNull();
    await waitFor(() => expect(onSaved).toHaveBeenCalled());
    expect(JSON.parse(calls.mock.lastCall![1].body).preset).toBe(id);
  },
);

it("creates a full preset with the exact edited JSON and metadata", async () => {
  const saved = await createFrom("deepseek");
  change("provider-mode-select", "full");
  change("provider-api-key-input", "fresh");
  const doc = json();
  delete doc.env.ANTHROPIC_MODEL;
  doc.permissions = { deny: ["Read(.env)"] };
  change("provider-json-textarea", JSON.stringify(doc));
  save();
  await waitFor(() => expect(saved).toHaveBeenCalled());
  const body = JSON.parse(calls.mock.lastCall![1].body);
  expect(body.settings).toEqual(doc);
  expect(body).toMatchObject({ preset: "deepseek", isolationMode: "full", authField: token });
  expect(body).not.toHaveProperty("apiKey");
});
it("does not silently restore a deleted preset URL during validation", async () => {
  await createFrom("deepseek");
  const doc = json();
  delete doc.env.ANTHROPIC_BASE_URL;
  doc.env[token] = "fresh";
  change("provider-json-textarea", JSON.stringify(doc));
  save();
  expect(get("provider-form-error")).toHaveTextContent("ANTHROPIC_BASE_URL");
});

it("labels a proxy override independently of the global mode", () => {
  render(
    <ProviderCard
      provider={{
        id: "p",
        name: "Example",
        isolationMode: "proxy",
        env: {},
        varKeys: [],
        hasKey: false,
      }}
      onDelete={vi.fn()}
      onEdit={vi.fn()}
    />,
  );
  expect(get("provider-card-p")).toHaveTextContent("Proxy routing");
});
it("round trips a per-provider proxy override in the selector", async () => {
  const saved = await edit({ isolationMode: "proxy" });
  expect(get("provider-mode-select")).toHaveValue("proxy");
  change("provider-mode-select", "full");
  change("provider-mode-select", "proxy");
  save();
  await waitFor(() => expect(saved).toHaveBeenCalled());
  expect(JSON.parse(calls.mock.lastCall![1].body).isolationMode).toBe("proxy");
});

it.each([
  ["{bad", "JSON parse failed"],
  ["[1,2]", "settings must be a JSON object"],
])("prioritizes the current JSON error (%s) over stale field validation", async (text, message) => {
  await edit({ settings: { env: {} } });
  change("provider-json-textarea", text);
  save();
  expect(get("provider-form-error")).toHaveTextContent(message);
  expect(calls.mock.calls.some(([, init]) => init?.method)).toBe(false);
});

describe("legacy authentication metadata", () => {
  const field = "ANTHROPIC_API_KEY";
  const base = { ANTHROPIC_BASE_URL: url, ANTHROPIC_MODEL: "m" };
  it.each(["legacy-value", "$keychain:cc-select:demo:ANTHROPIC_API_KEY"])(
    "uses an existing API key %s without creating a token",
    async (value) => {
      const env = { ...base, [field]: value, EXTRA: "untouched" };
      const saved = await edit({ settings: { env } });
      expect(get("provider-auth-field-select")).toHaveValue(field);
      expect(get("provider-api-key-input")).toHaveValue(value);
      fireEvent.click(get("probe-test-button"));
      await screen.findByTestId("probe-result");
      expect(JSON.parse(calls.mock.lastCall![1].body)).toEqual({
        providerId: "demo",
        env: { ...base, [field]: value },
      });
      save();
      await waitFor(() => expect(saved).toHaveBeenCalledOnce());
      const body = JSON.parse(calls.mock.lastCall![1].body);
      expect(body.authField).toBe(field);
      expect(body.settings.env).toEqual(env);
    },
  );
  it("sends only the selected credential to the probe and preserves both on an unchanged save", async () => {
    const env = { ...base, [token]: "keep", [field]: "active" };
    const saved = await edit({ settings: { env }, authField: field });
    fireEvent.click(get("probe-test-button"));
    await screen.findByTestId("probe-result");
    expect(JSON.parse(calls.mock.lastCall![1].body).env).toEqual({ ...base, [field]: "active" });
    save();
    await waitFor(() => expect(saved).toHaveBeenCalledOnce());
    expect(JSON.parse(calls.mock.lastCall![1].body).settings.env).toEqual(env);
  });
});

describe("environment data integrity", () => {
  it.each([null, [], "text", { ...settings.env, EXTRA: 5 }, { ...settings.env, FLAG: false }])(
    "rejects an invalid env %j and allows a corrected draft",
    async (env) => {
      const saved = await edit();
      const other = { count: 3, enabled: false, permissions: { deny: ["Read(test)"] } };
      change("provider-json-textarea", JSON.stringify({ ...other, env }));
      expect(get("probe-test-button")).toBeDisabled();
      save();
      expect(get("provider-form-error")).toHaveTextContent(/env.*object.*string/i);
      expect(calls.mock.calls.some(([, init]) => init?.method)).toBe(false);
      const fixed = { ...other, env: { ...settings.env, EXTRA: "5" } };
      change("provider-json-textarea", JSON.stringify(fixed));
      save();
      await waitFor(() => expect(saved).toHaveBeenCalledOnce());
      expect(JSON.parse(calls.mock.lastCall![1].body).settings).toEqual(fixed);
    },
  );
  it("does not silently discard invalid environment data read from disk", async () => {
    const env = { ...settings.env, EXTRA: 17 };
    await edit({ settings: { env } });
    change("provider-name-input", "renamed");
    save();
    expect(get("provider-form-error")).toHaveTextContent(/env.*object.*string/i);
    expect(json().env).toEqual(env);
    expect(calls.mock.calls.some(([, init]) => init?.method)).toBe(false);
  });
});
