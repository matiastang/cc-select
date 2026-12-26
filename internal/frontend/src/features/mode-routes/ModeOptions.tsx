import { useTranslation } from "react-i18next";

export function ModeOptions() {
  const { t } = useTranslation("providers");
  return (
    <>
      <option value="settings-only">{t("mode.settingsOnly")}</option>
      <option value="full">{t("mode.full")}</option>
      <option value="proxy">{t("mode.proxy")}</option>
    </>
  );
}
