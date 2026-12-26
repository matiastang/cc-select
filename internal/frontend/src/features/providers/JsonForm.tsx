import { useId, useState } from "react";
import type { TFunction } from "i18next";
import { useTranslation } from "react-i18next";
import { IsolationMode } from "../../types";
import { API_BASE } from "../../constants";
import { CUSTOM_PRESET_ID, applyPresetTemplate, placeholdersIn } from "../../presets/presets";
import { useProviderDraft, useProviderFields, type JsonFormProps } from "./useProviderForm";
import { PresetSelect } from "./PresetSelect";
import { EnvFieldEditor } from "./EnvFieldEditor";
import { ProbeButton } from "./ProbeButton";
import {
  Button,
  Collapsible,
  FormField,
  Input,
  Select,
  Stepper,
  Textarea,
} from "../../components/ui";

const PROVIDERS_API = `${API_BASE}/providers`;

export function JsonForm(props: JsonFormProps) {
  const { t } = useTranslation("providers");
  const isEdit = props.mode === "edit";

  const form = useProviderDraft(props);
  const fields = useProviderFields(form);
  const { id, setId, name, setName, requestedPreset, loading, err, setErr } = form;
  const [advancedOpen, setAdvancedOpen] = useState(false);
  const [saving, setSaving] = useState(false);
  const submit = async () => {
    setErr("");
    if (!validate({ form, fields }, isEdit, t)) return;

    const body = providerPayload({ form, fields });
    setSaving(true);
    try {
      const response = await fetch(isEdit ? `${PROVIDERS_API}/${props.id}` : PROVIDERS_API, {
        method: isEdit ? "PUT" : "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(
          isEdit ? { ...body, revision: form.revision } : { id: id.trim(), ...body },
        ),
      });
      if (isEdit && response.status === 409) {
        setErr(t("errors.conflict"));
        return;
      }
      if (!response.ok) {
        const result = await response.json().catch(() => ({}));
        setErr(result.error || t("errors.saveFailed", { status: response.status }));
        return;
      }
      props.onSaved();
    } catch {
      setErr(t("errors.saveOffline"));
    } finally {
      setSaving(false);
    }
  };

  return (
    <div className="flex flex-col gap-4">
      <div className="flex flex-wrap items-center justify-between gap-2">
        <h2 className="text-base font-semibold">
          {isEdit ? t("editTitle", { id: props.id }) : t("addTitle")}
        </h2>
        <Stepper
          data-testid="wizard-stepper"
          steps={[t("wizard.basic"), t("wizard.advanced")]}
          current={advancedOpen ? 1 : 0}
        />
      </div>

      {/* 基础步骤（US3）：ID + 名称 + API key——通常到这里就能保存 */}
      {!isEdit && (
        <FormField label={t("form.idLabel")} htmlFor="provider-id-input">
          <Input
            id="provider-id-input"
            data-testid="provider-id-input"
            value={id}
            onChange={(e) => setId(e.target.value)}
            placeholder={t("form.idPlaceholder")}
          />
        </FormField>
      )}

      <FormField label={t("form.nameLabel")} htmlFor="provider-name-input">
        <Input
          id="provider-name-input"
          data-testid="provider-name-input"
          value={name}
          onChange={(e) => setName(e.target.value)}
          placeholder={t("form.namePlaceholder")}
        />
      </FormField>

      <Credentials form={form} fields={fields} providerId={props.id} />
      <AdvancedFields
        form={form}
        fields={fields}
        open={advancedOpen}
        toggle={() => setAdvancedOpen((v) => !v)}
      />
      {err && (
        <div role="alert" data-testid="provider-form-error" className="text-sm text-danger">
          {err}
        </div>
      )}

      <div className="flex gap-2">
        <Button
          data-testid="provider-save-button"
          onClick={submit}
          disabled={loading || !form.loaded || saving || !!requestedPreset}
        >
          {t("save", { ns: "common" })}
        </Button>
        <Button variant="secondary" data-testid="provider-cancel-button" onClick={props.onCancel}>
          {t("cancel", { ns: "common" })}
        </Button>
      </div>
    </div>
  );
}

type SectionProps = {
  form: ReturnType<typeof useProviderDraft>;
  fields: ReturnType<typeof useProviderFields>;
};

function providerPayload({ form, fields }: SectionProps) {
  const { name, isolationMode, presetId, settings, isEdit } = form;
  const { env, authField, apiFormat } = fields;
  const isPresetMode = presetId !== CUSTOM_PRESET_ID;
  const apiKeyValue = env[authField] || "";

  const baseBody = {
    name,
    isolationMode,
    apiFormat,
    authField,
  };

  let body: Record<string, unknown>;
  if (!isEdit && isPresetMode) {
    // Preset 模式下后端用 preset + apiKey + overrides 重新生成 settings。
    const overrides: Record<string, string> = {};
    for (const [k, v] of Object.entries(env)) {
      if (k === authField || k === "_api_format" || k === "_auth_field") continue;
      overrides[k] = v;
    }
    body = { ...baseBody, preset: presetId, apiKey: apiKeyValue, overrides };
  } else {
    // 编辑时提交原始快照，防止后端套用变更后的模板或恢复已删除字段。
    const cleanEnv = { ...env };
    delete cleanEnv._api_format;
    delete cleanEnv._auth_field;
    body = {
      ...baseBody,
      preset: isPresetMode ? presetId : undefined,
      settings: { ...settings, env: cleanEnv },
    };
  }

  return body;
}

function validate(
  { form, fields }: SectionProps,
  isEdit: boolean,
  t: TFunction<"providers">,
): boolean {
  const { id, presetDetail, setErr } = form;
  const { env, requiredEnvKeys, jsonError } = fields;
  if (!isEdit && !id.trim()) {
    setErr(t("errors.missingId"));
    return false;
  }

  if (Object.keys(env).some((key) => !key.trim())) {
    setErr(t("errors.emptyVariable"));
    return false;
  }

  // 合并 preset 模板（如果有）与当前 env 得到待校验的最终 env。
  const mergedEnv = !isEdit && presetDetail ? applyPresetTemplate(presetDetail, env) : { ...env };
  const missing = Array.from(requiredEnvKeys).filter((key) => {
    const val = mergedEnv[key] || "";
    return val === "" || placeholdersIn(val).length > 0;
  });
  if (missing.length > 0) {
    setErr(t("errors.missingRequired", { vars: missing.join(", ") }));
    return false;
  }

  if (jsonError) {
    setErr(jsonError);
    return false;
  }
  return true;
}

function Credentials({ form, fields, providerId }: SectionProps & { providerId?: string }) {
  const { t } = useTranslation("providers");
  const { loading, requestedPreset, presetDetail } = form;
  const { authField, apiKey, handleApiKeyChange, oauth, env } = fields;
  const [showKey, setShowKey] = useState(false);
  return (
    <>
      {loading || requestedPreset ? (
        <p className="text-sm text-muted">{t("form.loadingRealConfig")}</p>
      ) : oauth ? (
        <p className="text-sm text-muted">{t("form.oauthNotice")}</p>
      ) : (
        <FormField
          label={t("form.apiKeyLabel", { field: authField })}
          htmlFor="provider-api-key-input"
          helper={
            presetDetail?.apiKeyURL ? (
              <a
                href={presetDetail.apiKeyURL}
                target="_blank"
                rel="noopener noreferrer"
                className="text-xs"
              >
                {t("form.getApiKeyLabel")}
              </a>
            ) : undefined
          }
        >
          <div className="flex gap-2">
            <Input
              id="provider-api-key-input"
              data-testid="provider-api-key-input"
              type={showKey ? "text" : "password"}
              value={apiKey}
              onChange={(e) => handleApiKeyChange(e.target.value)}
              placeholder={t("form.apiKeyPlaceholder")}
              className="flex-1"
            />
            <Button
              type="button"
              variant="secondary"
              size="sm"
              icon={showKey ? "eyeOff" : "eye"}
              onClick={() => setShowKey((v: boolean) => !v)}
              data-testid="provider-api-key-toggle"
              aria-pressed={showKey}
              aria-label={showKey ? t("form.hideApiKey") : t("form.showApiKey")}
            >
              {showKey ? t("form.hideApiKey") : t("form.showApiKey")}
            </Button>
          </div>
        </FormField>
      )}
      {!loading && !requestedPreset && !oauth && (
        <div className="flex items-end">
          <ProbeButton providerId={providerId} env={() => ({ ...env, [authField]: apiKey })} />
        </div>
      )}
    </>
  );
}
function AdvancedFields({
  form,
  fields,
  open,
  toggle,
}: SectionProps & { open: boolean; toggle: () => void }) {
  const { t } = useTranslation("providers");
  const modeControlId = useId();
  const {
    presets,
    categories,
    requestedPreset,
    presetId,
    requestPreset,
    presetDetail,
    isolationMode,
    setIsolationMode,
  } = form;
  const {
    env,
    authField,
    apiFormat,
    jsonText,
    jsonError,
    handleFieldChange,
    handleAuthFieldChange,
    handleApiFormatChange,
    handleJsonChange,
    handleJsonBlur,
  } = fields;
  return (
    <Collapsible
      title={t("wizard.advanced")}
      open={open}
      onToggle={toggle}
      data-testid="wizard-advanced-toggle"
    >
      <div className="flex flex-col gap-3">
        <PresetSelect
          presets={presets}
          categories={categories}
          value={requestedPreset ?? presetId}
          onChange={requestPreset}
          label={t("form.presetLabel")}
        />

        <EnvFieldEditor
          preset={presetDetail}
          values={env}
          onChange={handleFieldChange}
          onTargetBlur={fields.bindTarget}
          apiFormat={apiFormat}
          onApiFormatChange={handleApiFormatChange}
          authField={authField}
          onAuthFieldChange={handleAuthFieldChange}
        />

        <FormField label={t("form.modeLabel")} htmlFor={modeControlId}>
          <Select
            id={modeControlId}
            data-testid="provider-mode-select"
            value={isolationMode}
            onChange={(e) => setIsolationMode(e.target.value as IsolationMode)}
            aria-label={t("form.modeLabel")}
          >
            <option value="">{t("mode.inherit")}</option>
            <option value="settings-only">{t("mode.settingsOnly")}</option>
            <option value="full">{t("mode.full")}</option>
          </Select>
        </FormField>

        <FormField label={t("form.jsonLabel")} htmlFor="provider-json-textarea">
          <Textarea
            id="provider-json-textarea"
            data-testid="provider-json-textarea"
            value={jsonText}
            onChange={(e) => handleJsonChange(e.target.value)}
            onBlur={handleJsonBlur}
            spellCheck={false}
            rows={10}
          />
        </FormField>
        {jsonError && <p className="text-xs text-danger">{jsonError}</p>}
      </div>
    </Collapsible>
  );
}
