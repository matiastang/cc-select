import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { GlobalModeCard } from "./GlobalModeCard";
import { RoutesPanel } from "./RoutesPanel";
import { IsolationMode } from "../../types";
import { API_BASE } from "../../constants";

const MODE_API = `${API_BASE}/mode`;

async function loadMode(): Promise<IsolationMode> {
  const r = await fetch(MODE_API);
  if (!r.ok) throw new Error(String(r.status));
  const data = await r.json();
  return data.isolationMode || "settings-only";
}

// 「模式与路由」模块：全局隔离模式切换（承自旧 App 的状态逻辑）+ Mode P 路由面板。
export function ModeRoutesModule() {
  const { t } = useTranslation("providers");
  const [globalMode, setGlobalMode] = useState<IsolationMode>("settings-only");
  const [globalModeLoading, setGlobalModeLoading] = useState(true);

  const [saving, setSaving] = useState(false);
  const [saveFailed, setSaveFailed] = useState(false);

  useEffect(() => {
    void (async () => {
      try {
        setGlobalMode(await loadMode());
      } catch {
        // 模式加载失败时保持默认值，卡片自身不阻断模块渲染
      } finally {
        setGlobalModeLoading(false);
      }
    })();
  }, []);

  const saveGlobalMode = async (mode: IsolationMode) => {
    setSaving(true);
    setSaveFailed(false);
    try {
      const r = await fetch(MODE_API, {
        method: "PUT",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ isolationMode: mode }),
      });
      if (!r.ok) throw new Error(String(r.status));
      setGlobalMode(mode);
    } catch {
      // If the refresh also fails, keep the last confirmed selection.
      setGlobalMode(await loadMode().catch(() => globalMode));
      setSaveFailed(true);
    } finally {
      setSaving(false);
    }
  };

  return (
    <div data-testid="module-mode-routes" className="flex flex-col gap-4">
      <GlobalModeCard
        mode={globalMode}
        loading={globalModeLoading}
        saving={saving}
        onChange={saveGlobalMode}
      />
      {saveFailed && (
        <p role="alert" className="text-danger">
          {t("errors.saveGlobalModeFailed")}
        </p>
      )}
      <RoutesPanel />
    </div>
  );
}
