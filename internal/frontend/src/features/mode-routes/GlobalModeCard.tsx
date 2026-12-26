import { ModeOptions } from "./ModeOptions";
import { useId } from "react";
import { useTranslation } from "react-i18next";
import { IsolationMode } from "../../types";
import { Card, FormField, Select } from "../../components/ui";

type GlobalModeCardProps = {
  mode: IsolationMode;
  loading: boolean;
  saving: boolean;
  onChange: (mode: IsolationMode) => void;
};

export function GlobalModeCard({ mode, loading, saving, onChange }: GlobalModeCardProps) {
  const { t } = useTranslation("providers");
  const controlId = useId();

  return (
    <Card>
      <h2 style={{ marginTop: 0 }}>{t("globalModeTitle")}</h2>
      <p className="muted">{t("globalModeHint")}</p>
      {loading ? (
        <p className="muted">{t("loading", { ns: "common" })}</p>
      ) : (
        <FormField label={t("globalModeTitle")} htmlFor={controlId}>
          <Select
            id={controlId}
            data-testid="global-mode-select"
            disabled={saving}
            value={mode}
            onChange={(e) => onChange(e.target.value as IsolationMode)}
            aria-label={t("globalModeTitle")}
          >
            <ModeOptions />
          </Select>
        </FormField>
      )}
    </Card>
  );
}
