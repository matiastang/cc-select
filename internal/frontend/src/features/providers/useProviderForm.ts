import { useEffect, useMemo, useRef, useState } from "react";
import i18n from "../../i18n";
import { useTranslation } from "react-i18next";
import { ProviderDetail, IsolationMode } from "../../types";
import { API_BASE } from "../../constants";
import {
  Preset,
  PresetCategory,
  PresetDetail,
  CUSTOM_PRESET_ID,
  AUTH_FIELDS,
  fetchPresets,
  fetchPreset,
  applyPresetTemplate,
  placeholdersIn,
} from "../../presets/presets";
import type { EnvFieldValues } from "./EnvFieldEditor";
const EMPTY_ENV: EnvFieldValues = Object.freeze({});
const PROVIDERS_API = `${API_BASE}/providers`;

function emptySettings(): Record<string, unknown> {
  return { env: {} };
}

export type JsonFormProps =
  | {
      mode: "create";
      id?: undefined;
      onCancel: () => void;
      onSaved: () => void;
      initialPresetId?: string; // 画廊选择后带入（US3：第一步只需 API key）
    }
  | { mode: "edit"; id: string; onCancel: () => void; onSaved: () => void };

export function useProviderDraft(props: JsonFormProps) {
  const isEdit = props.mode === "edit";
  const [id, setId] = useState(isEdit ? props.id : "");
  const [name, setName] = useState("");
  const [isolationMode, setIsolationMode] = useState<IsolationMode>("");

  const [presets, setPresets] = useState<Preset[]>([]);
  const [categories, setCategories] = useState<PresetCategory[]>([]);
  const [presetId, setPresetId] = useState<string>(CUSTOM_PRESET_ID);
  // 只有来自创建向导或用户明确选择的预设才可重建表单。
  const [requestedPreset, requestPreset] = useState<string | null>(
    props.mode === "create" ? (props.initialPresetId ?? null) : null,
  );
  const [presetDetail, setPresetDetail] = useState<PresetDetail | null>(null);

  const [settings, setSettings] = useState<Record<string, unknown>>(emptySettings);
  const [revision, setRevision] = useState<string>();
  const [loaded, setLoaded] = useState(!isEdit);
  const [loading, setLoading] = useState(isEdit);
  const [err, setErr] = useState("");
  // Load presets and provider detail on mount.
  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const presetList = await fetchPresets();
        if (cancelled) return;
        setPresets(presetList.presets);
        setCategories(presetList.categories);

        if (isEdit) {
          const detail = await fetchProvider(props.id);
          if (cancelled) return;

          setRevision(detail.revision);
          setLoaded(true);
          setName(detail.name || detail.id);
          setIsolationMode((detail.isolationMode as IsolationMode) || "");
          setSettings(settingsForEdit(detail));
          const initialPreset = detail.preset || CUSTOM_PRESET_ID;
          setPresetId(initialPreset);
          if (initialPreset !== CUSTOM_PRESET_ID) {
            const p = await fetchPreset(initialPreset);
            if (!cancelled) setPresetDetail(p);
          }
        }
      } catch (e) {
        if (!cancelled) setErr(String(e));
      } finally {
        if (!cancelled) setLoading(false);
      }
    })();
    return () => {
      cancelled = true;
    };
  }, [isEdit, props.id]);

  // 切换预设时丢弃旧凭据。只在获取成功时提交新的预设 ID，避免请求
  // 失败后将旧表单与新的供应商地址混用。
  useEffect(() => {
    if (!requestedPreset) return;
    if (requestedPreset === CUSTOM_PRESET_ID) {
      setPresetId(requestedPreset);
      setPresetDetail(null);
      setSettings((prev) => {
        const env = { ...(prev.env as EnvFieldValues) };
        for (const field of AUTH_FIELDS) delete env[field];
        return { ...prev, env };
      });
      requestPreset(null);
      return;
    }
    let cancelled = false;
    fetchPreset(requestedPreset)
      .then((p) => {
        if (cancelled) return;
        setPresetDetail(p);
        setPresetId(p.id);
        setName((prev) => prev || p.displayName);
        setSettings((prev) => ({ ...prev, env: applyPresetTemplate(p, {}) }));
        setErr("");
      })
      .catch((e) => {
        if (!cancelled)
          setErr(i18n.t("errors.loadPresetFailed", { ns: "providers", message: e.message }));
      })
      .finally(() => {
        if (!cancelled) requestPreset(null);
      });
    return () => {
      cancelled = true;
    };
  }, [requestedPreset]);

  return {
    revision,
    loaded,
    isEdit,
    id,
    setId,
    name,
    setName,
    isolationMode,
    setIsolationMode,
    presets,
    categories,
    presetId,
    requestedPreset,
    requestPreset,
    presetDetail,
    settings,
    setSettings,
    loading,
    err,
    setErr,
  };
}
// A changed target must not inherit either credential, even when JSON moves it between fields.
function clearInheritedAuth(before: EnvFieldValues, next: EnvFieldValues) {
  const old = AUTH_FIELDS.map((field) => before[field]).filter(Boolean);
  for (const field of AUTH_FIELDS) {
    if (old.includes(next[field])) delete next[field];
  }
}

// Missing env is allowed for OAuth. Never discard individual malformed fields on save.
function validEnv(value: unknown): value is EnvFieldValues | undefined {
  return (
    value === undefined ||
    (value !== null &&
      typeof value === "object" &&
      !Array.isArray(value) &&
      Object.values(value).every((v) => typeof v === "string"))
  );
}

export function useProviderFields({
  isEdit,
  settings,
  setSettings,
  presetDetail,
}: ReturnType<typeof useProviderDraft>) {
  const { t } = useTranslation("providers");
  const [jsonText, setJsonText] = useState("");
  const [jsonError, setJsonError] = useState("");
  const [lastSavedJson, setLastSavedJson] = useState("");
  const jsonEditingRef = useRef(false);

  const parsedEnv = useMemo(
    () => (validEnv(settings.env) ? (settings.env ?? {}) : null),
    [settings.env],
  );
  const jsonProblem = jsonError || (parsedEnv === null ? t("errors.invalidEnv") : "");
  const env = parsedEnv ?? EMPTY_ENV;

  const authField = useMemo(() => {
    return (env._auth_field as string) || presetDetail?.authField || "ANTHROPIC_AUTH_TOKEN";
  }, [env, presetDetail]);

  const apiFormat = useMemo(() => {
    return (env._api_format as string) || presetDetail?.apiFormat || "anthropic";
  }, [env, presetDetail]);

  const oauth = presetDetail?.oauth ?? false;

  // 输入框里不显示 ${API_KEY} 这类模板占位符，只显示用户真正输入过的值。
  const apiKey = useMemo(() => {
    const raw = env[authField] || "";
    if (raw !== "" && placeholdersIn(raw).length > 0) {
      return "";
    }
    return raw;
  }, [env, authField]);

  // OAuth relies on the preset requirements alone. Other providers use the selected auth field.
  const requiredEnvKeys = useMemo(() => {
    const set = new Set<string>(oauth ? [] : ["ANTHROPIC_BASE_URL", authField]);
    for (const key of presetDetail?.requiredVars ?? []) {
      if (!(AUTH_FIELDS as readonly string[]).includes(key)) set.add(key);
    }
    return set;
  }, [presetDetail, authField, oauth]);

  // Sync jsonText from settings whenever settings changes (unless user is typing JSON).
  useEffect(() => {
    if (jsonEditingRef.current) return;
    const text = JSON.stringify(settings, null, 2);
    if (text !== lastSavedJson) {
      setJsonText(text);
      setLastSavedJson(text);
      setJsonError("");
    }
  }, [settings, lastSavedJson]);

  // In a new custom form the key may be typed before the first URL.
  const initialUrlPending = useRef(!isEdit);
  const bindTarget = () => {
    initialUrlPending.current = false;
  };
  const updateEnv = (patch: EnvFieldValues) => {
    setSettings((prev) => {
      const nextEnv = { ...(prev.env as EnvFieldValues) };
      for (const [k, v] of Object.entries(patch)) {
        if (v === "" && !requiredEnvKeys.has(k)) {
          // 非必填字段清空后从 JSON 移除；必填字段保留空字符串，便于用户感知并做校验。
          delete nextEnv[k];
        } else {
          nextEnv[k] = v;
        }
      }
      if (
        "ANTHROPIC_BASE_URL" in patch &&
        nextEnv.ANTHROPIC_BASE_URL !== env.ANTHROPIC_BASE_URL &&
        (presetDetail || !initialUrlPending.current)
      )
        clearInheritedAuth(env, nextEnv);
      return { ...prev, env: nextEnv };
    });
  };

  const handleFieldChange = (key: string, value: string) => {
    updateEnv({ [key]: value });
  };

  const handleApiKeyChange = (value: string) => {
    if (env.ANTHROPIC_BASE_URL) bindTarget();
    updateEnv({ [authField]: value });
  };

  const handleAuthFieldChange = (selection: string) => {
    const newAuthField = selection || presetDetail?.authField || "ANTHROPIC_AUTH_TOKEN";
    setSettings((prev) => {
      const prevEnv = { ...(prev.env as EnvFieldValues) };
      if (newAuthField !== authField) clearInheritedAuth(env, prevEnv);
      prevEnv._auth_field = newAuthField;
      return { ...prev, env: prevEnv };
    });
  };

  const handleApiFormatChange = (value: string) => {
    updateEnv({ _api_format: value });
  };

  const handleJsonChange = (text: string) => {
    jsonEditingRef.current = true;
    setJsonText(text);
    try {
      const parsed = JSON.parse(text);
      if (typeof parsed !== "object" || Array.isArray(parsed) || parsed === null) {
        setJsonError(t("errors.jsonObject"));
        return;
      }
      if (!validEnv(parsed.env)) {
        setJsonError(t("errors.invalidEnv"));
        return;
      }
      if (parsed.env) {
        const nextField =
          parsed.env._auth_field || presetDetail?.authField || "ANTHROPIC_AUTH_TOKEN";
        if (parsed.env.ANTHROPIC_BASE_URL !== env.ANTHROPIC_BASE_URL || nextField !== authField) {
          clearInheritedAuth(env, parsed.env);
          setJsonText(JSON.stringify(parsed, null, 2));
        }
        if (parsed.env.ANTHROPIC_BASE_URL) bindTarget();
      }
      setJsonError("");
      setSettings(parsed);
    } catch (e) {
      setJsonError(t("errors.jsonParse", { message: String(e) }));
    } finally {
      // Allow the next settings-derived update to run after a brief delay.
      setTimeout(() => {
        jsonEditingRef.current = false;
      }, 0);
    }
  };

  const handleJsonBlur = () => {
    jsonEditingRef.current = false;
    if (!jsonError) setJsonText(JSON.stringify(settings, null, 2));
  };

  return {
    env,
    authField,
    apiFormat,
    oauth,
    apiKey,
    requiredEnvKeys,
    jsonText,
    jsonError: jsonProblem,
    bindTarget,
    handleFieldChange,
    handleApiKeyChange,
    handleAuthFieldChange,
    handleApiFormatChange,
    handleJsonChange,
    handleJsonBlur,
  };
}
function settingsForEdit(detail: ProviderDetail) {
  const loadedSettings = (detail.settings || emptySettings()) as Record<string, unknown>;
  if (!validEnv(loadedSettings.env)) return loadedSettings;
  loadedSettings.env ??= {};
  // Seed form meta fields from persisted provider metadata so edits keep the same auth/api format.
  const loadedEnv = loadedSettings.env as Record<string, string>;
  if (detail.apiFormat && !loadedEnv._api_format) {
    loadedEnv._api_format = detail.apiFormat;
  }
  // Legacy CLI profiles can have a key without auth metadata. Infer it only on load
  // so clearing the field later cannot switch to a different credential.
  if (!loadedEnv.ANTHROPIC_AUTH_TOKEN && loadedEnv.ANTHROPIC_API_KEY) {
    loadedEnv._auth_field = "ANTHROPIC_API_KEY";
  } else if (detail.authField && !loadedEnv._auth_field) {
    loadedEnv._auth_field = detail.authField;
  }
  return loadedSettings;
}
async function fetchProvider(id: string): Promise<ProviderDetail> {
  const r = await fetch(`${PROVIDERS_API}/${id}`);
  if (!r.ok)
    throw new Error(
      (await r.json().catch(() => ({}))).error ||
        i18n.t("errors.loadFailed", { ns: "providers", status: r.status }),
    );
  return r.json();
}
