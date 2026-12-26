import { useId, useState } from "react";
import { useTranslation } from "react-i18next";
import {
  PresetDetail,
  BASE_URL_KEY,
  MODEL_KEY,
  SONNET_MODEL_KEY,
  OPUS_MODEL_KEY,
  HAIKU_MODEL_KEY,
  FABLE_MODEL_KEY,
  SUBAGENT_MODEL_KEY,
} from "../../presets/presets";
import { Collapsible, FormField, Input, SegmentedControl, Select } from "../../components/ui";

type EnvField = {
  key: string;
  labelKey: string;
  placeholderKey?: string;
  type?: "text" | "select";
  options?: string[];
};

export type EnvFieldValues = Record<string, string>;

type EnvFieldEditorProps = {
  preset: PresetDetail | null;
  values: EnvFieldValues;
  onChange: (key: string, value: string) => void;
  apiFormat: string;
  onApiFormatChange: (value: string) => void;
  authField: string;
  onAuthFieldChange: (value: string) => void;
  onTargetBlur?: () => void;
};

const commonFields: EnvField[] = [
  { key: BASE_URL_KEY, labelKey: "form.baseURLLabel", placeholderKey: "form.baseURLPlaceholder" },
  { key: MODEL_KEY, labelKey: "form.modelLabel", placeholderKey: "form.modelPlaceholder" },
];

const modelFields: EnvField[] = [
  {
    key: SONNET_MODEL_KEY,
    labelKey: "form.sonnetModelLabel",
    placeholderKey: "form.modelPlaceholder",
  },
  {
    key: OPUS_MODEL_KEY,
    labelKey: "form.opusModelLabel",
    placeholderKey: "form.modelPlaceholder",
  },
  {
    key: HAIKU_MODEL_KEY,
    labelKey: "form.haikuModelLabel",
    placeholderKey: "form.modelPlaceholder",
  },
  {
    key: FABLE_MODEL_KEY,
    labelKey: "form.fableModelLabel",
    placeholderKey: "form.modelPlaceholder",
  },
  {
    key: SUBAGENT_MODEL_KEY,
    labelKey: "form.subagentModelLabel",
    placeholderKey: "form.modelPlaceholder",
  },
];

const commonToggleFields: EnvField[] = [
  {
    key: "CLAUDE_CODE_HIDE_AI_INDICATOR",
    labelKey: "form.hideAIIndicatorLabel",
    type: "select",
    options: ["", "true", "false"],
  },
  {
    key: "CLAUDE_CODE_ENABLE_TEAMMATES",
    labelKey: "form.enableTeammatesLabel",
    type: "select",
    options: ["", "true", "false"],
  },
  {
    key: "CLAUDE_CODE_ENABLE_TOOL_SEARCH",
    labelKey: "form.enableToolSearchLabel",
    type: "select",
    options: ["", "true", "false"],
  },
  {
    key: "CLAUDE_CODE_MAX_THINKING",
    labelKey: "form.maxThinkingLabel",
    type: "select",
    options: ["", "true", "false"],
  },
  {
    key: "CLAUDE_CODE_DISABLE_AUTOUPDATE",
    labelKey: "form.disableAutoUpdateLabel",
    type: "select",
    options: ["", "true", "false"],
  },
];

export function EnvFieldEditor({
  preset,
  values,
  onChange,
  apiFormat,
  onApiFormatChange,
  authField,
  onAuthFieldChange,
  onTargetBlur,
}: EnvFieldEditorProps) {
  const { t } = useTranslation("providers");
  const [showModelMapping, setShowModelMapping] = useState(false);
  const [showCommon, setShowCommon] = useState(false);
  const [showAdvanced, setShowAdvanced] = useState(false);
  const apiFormatId = useId();
  const authFieldId = useId();

  return (
    <div style={{ display: "flex", flexDirection: "column", gap: "0.5rem" }}>
      {commonFields.map((f) => (
        <TextField
          key={f.key}
          field={f}
          onBlur={f.key === BASE_URL_KEY ? onTargetBlur : undefined}
          value={values[f.key] || ""}
          onChange={(v) => onChange(f.key, v)}
        />
      ))}

      <Collapsible
        title={t("form.modelMappingTitle")}
        open={showModelMapping}
        onToggle={() => setShowModelMapping((s) => !s)}
        data-testid="toggle-model-mapping"
      >
        {modelFields.map((f) => (
          <TextField
            key={f.key}
            field={f}
            value={values[f.key] || ""}
            onChange={(v) => onChange(f.key, v)}
          />
        ))}
      </Collapsible>

      <Collapsible
        title={t("form.commonSettingsTitle")}
        open={showCommon}
        onToggle={() => setShowCommon((s) => !s)}
        data-testid="toggle-common-settings"
      >
        {commonToggleFields.map((f) => (
          <SelectField
            key={f.key}
            field={f}
            value={values[f.key] || ""}
            onChange={(v) => onChange(f.key, v)}
          />
        ))}
      </Collapsible>

      <Collapsible
        title={t("form.advancedTitle")}
        open={showAdvanced}
        onToggle={() => setShowAdvanced((s) => !s)}
        data-testid="toggle-advanced"
      >
        <FormField label={t("form.apiFormatLabel")} htmlFor={apiFormatId}>
          <Select
            id={apiFormatId}
            data-testid="provider-api-format-select"
            value={apiFormat}
            onChange={(e) => onApiFormatChange(e.target.value)}
          >
            <option value="">
              {t("form.defaultOption", { value: preset?.apiFormat || "anthropic" })}
            </option>
            <option value="anthropic">anthropic</option>
            <option value="openai_chat">openai_chat</option>
            <option value="openai_responses">openai_responses</option>
            <option value="gemini_native">gemini_native</option>
          </Select>
        </FormField>

        <FormField label={t("form.authFieldLabel")} htmlFor={authFieldId}>
          <Select
            id={authFieldId}
            data-testid="provider-auth-field-select"
            value={authField}
            onChange={(e) => onAuthFieldChange(e.target.value)}
          >
            <option value="">
              {t("form.defaultOption", { value: preset?.authField || "ANTHROPIC_AUTH_TOKEN" })}
            </option>
            <option value="ANTHROPIC_AUTH_TOKEN">ANTHROPIC_AUTH_TOKEN</option>
            <option value="ANTHROPIC_API_KEY">ANTHROPIC_API_KEY</option>
          </Select>
        </FormField>
      </Collapsible>
    </div>
  );
}

function TextField({
  onBlur,
  field,
  value,
  onChange,
}: {
  onBlur?: () => void;
  field: EnvField;
  value: string;
  onChange: (v: string) => void;
}) {
  const { t } = useTranslation("providers");
  const id = useId();
  return (
    <FormField label={t(field.labelKey)} htmlFor={id}>
      <Input
        id={id}
        data-testid={`env-field-${field.key}`}
        type="text"
        value={value}
        onBlur={onBlur}
        onChange={(e) => onChange(e.target.value)}
        placeholder={field.placeholderKey ? t(field.placeholderKey) : undefined}
      />
    </FormField>
  );
}

function SelectField({
  field,
  value,
  onChange,
}: {
  field: EnvField;
  value: string;
  onChange: (v: string) => void;
}) {
  const { t } = useTranslation("providers");
  const id = useId();
  const options = [
    { value: "", label: t("form.unsetOption") },
    ...(field.options?.filter((o) => o !== "").map((o) => ({ value: o, label: o })) ?? []),
  ];

  return (
    <FormField label={t(field.labelKey)} htmlFor={id}>
      <SegmentedControl
        id={id}
        data-testid={`env-field-${field.key}`}
        options={options}
        value={value}
        onChange={onChange}
        aria-label={t(field.labelKey)}
      />
    </FormField>
  );
}
