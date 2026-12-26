import { useCallback, useEffect, useState, useRef } from "react";
import { useTranslation } from "react-i18next";

import { Button } from "../../components/ui";
import { API_BASE } from "../../constants";

// Web 仍使用 CLI 自更新。桌面端先查自动检查偏好，下载后由用户确认重启。
type CheckResp = {
  error?: string;
  status?: string;
  currentVersion?: string;
  latestVersion?: string;
  hasUpdate?: boolean;
  devBuild?: boolean;
  releaseNotes?: string;
  htmlUrl?: string;
};

type Phase = "idle" | "staged" | "available" | "installing" | "installed" | "refused" | "error";

// 轮询间隔 6h：单用户本地 GUI 远低于 GitHub 未认证 60/hr 限流。
const CHECK_INTERVAL_MS = 6 * 60 * 60 * 1000;

async function shouldCheck() {
  const settings = await fetch(`${API_BASE}/desktop/settings`);
  return settings.ok && (await settings.json()).autoUpdateCheck === true;
}

function useUpdate(desktop: boolean) {
  const [phase, setPhase] = useState<Phase>("idle");
  const [info, setInfo] = useState<CheckResp>({});
  const [refusedKind, setRefusedKind] = useState("");
  const [err, setErr] = useState("");

  const [checking, setChecking] = useState(false);
  const [latest, setLatest] = useState(false);
  const inFlight = useRef(false);
  const check = useCallback(
    async (manual = false) => {
      if (inFlight.current) return;
      inFlight.current = true;
      setChecking(true);
      if (manual) {
        setLatest(false);
        setErr("");
      }
      try {
        if (!manual && desktop && !(await shouldCheck())) return;
        const r = await fetch(`${API_BASE}/update/check${manual ? "" : "?auto=1"}`);
        if (!r.ok) throw new Error(String(r.status));
        const d: CheckResp = await r.json();
        if (d.error) throw new Error(d.error);
        setInfo(d);
        if (d.status === "staged") setPhase("staged");
        else if (d.hasUpdate) setPhase("available");
        else if (manual) setLatest(true);
      } catch (e) {
        if (manual) setErr(String(e));
      } finally {
        inFlight.current = false;
        setChecking(false);
      }
    },
    [desktop],
  );

  useEffect(() => {
    void check();
  }, [check]);

  useEffect(() => {
    if (phase !== "idle") return;
    const id = setInterval(() => void check(), CHECK_INTERVAL_MS);
    return () => clearInterval(id);
  }, [phase, check]);

  const install = async () => {
    setPhase("installing");
    setErr("");
    try {
      const r = await fetch(`${API_BASE}/update`, { method: "POST" });
      const d = await r.json().catch(() => ({}));
      if (!r.ok) {
        if (d.refused) {
          setRefusedKind(typeof d.kind === "string" ? d.kind : "");
          setPhase("refused");
          return;
        }
        setErr(d.error || String(r.status));
        setPhase("error");
        return;
      }
      setInfo((p) => ({ ...p, latestVersion: d.toVersion || p.latestVersion }));
      setPhase(d.status === "staged" ? "staged" : "installed");
    } catch (e) {
      setErr(String(e));
      setPhase("error");
    }
  };

  const dismiss = () => {
    setPhase("idle");
    setErr("");
    setLatest(false);
  };
  return { phase, dismiss, info, install, err, refusedKind, check, checking, latest };
}

export function CheckUpdateButton({ desktop = false }: { desktop?: boolean }) {
  const { t } = useTranslation("update");
  const update = useUpdate(desktop);
  const { phase, dismiss, info, install, err, refusedKind } = update;

  if (phase === "idle") return <ManualCheck desktop={desktop} update={update} />;
  if (phase === "staged") return <RestartButton version={info.latestVersion} />;

  // 结果卡片：absolute 浮在按钮下方，复用 .notice + .notice--popover——
  // 浮层必须不透明，半透明底会透出页面文字（#10）。
  const card = (content: React.ReactNode, testid: string) => (
    <div
      className="notice notice--popover"
      data-testid={testid}
      style={{
        position: "absolute",
        right: 0,
        top: "calc(100% + 0.5rem)",
        width: "22rem",
        zIndex: 20,
        textAlign: "left",
      }}
    >
      {content}
    </div>
  );

  return (
    <span style={{ position: "relative", display: "inline-block" }}>
      {phase === "available" && (
        <Button size="sm" data-testid="update-now-button" onClick={install}>
          {t("installButton")} · v{info.latestVersion}
        </Button>
      )}
      {phase === "available" && info.htmlUrl && (
        <a
          className="muted"
          data-testid="update-changelog-link"
          href={info.htmlUrl}
          target="_blank"
          rel="noreferrer"
          style={{ marginLeft: "0.5rem", fontSize: "0.8rem" }}
        >
          {t("changelog")}
        </a>
      )}
      {phase === "installing" && (
        <Button size="sm" disabled data-testid="update-installing">
          {t("installing")}
        </Button>
      )}
      {["installed", "refused", "error"].includes(phase) && (
        <Button size="sm" variant="secondary" data-testid="update-dismiss-button" onClick={dismiss}>
          {phase === "installed" ? `✓ v${info.latestVersion}` : t("badge")}
        </Button>
      )}
      {phase === "installed" &&
        card(
          <>
            <strong>{t("installed", { version: info.latestVersion })}</strong>
            <div className="muted">{t("restartHint")}</div>
            {info.htmlUrl && (
              <a
                data-testid="update-changelog-link"
                href={info.htmlUrl}
                target="_blank"
                rel="noreferrer"
              >
                {t("changelog")}
              </a>
            )}
          </>,
          "update-installed-card",
        )}
      {phase === "refused" &&
        card(<div className="muted">{t(refusalMessage(refusedKind))}</div>, "update-refused-card")}
      {phase === "error" &&
        card(
          <div className="muted" role="alert" style={{ color: "var(--danger)" }}>
            {t("error", { error: err })}
          </div>,
          "update-error-card",
        )}
    </span>
  );
}

function RestartButton({ version }: { version?: string }) {
  const { t } = useTranslation("update");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const restart = async () => {
    setError("");
    setBusy(true);
    try {
      const r = await fetch(`${API_BASE}/update/restart`, { method: "POST" });
      if (!r.ok) {
        const d = await r.json().catch(() => ({}));
        throw new Error(d.error || String(r.status));
      }
    } catch (e) {
      setError(String(e));
      setBusy(false);
    }
  };
  return (
    <span style={{ position: "relative" }}>
      <Button size="sm" onClick={restart} disabled={busy}>
        {t("restartAndApply", { version })}
      </Button>
      {error && (
        <div
          role="alert"
          className="notice notice--popover"
          style={{ position: "absolute", right: 0, zIndex: 20 }}
        >
          {t("error", { error })}
        </div>
      )}
    </span>
  );
}

function refusalMessage(refusedKind: string) {
  switch (refusedKind) {
    case "homebrew":
      return "managedHomebrew";
    case "scoop":
      return "managedScoop";
    case "notWritable":
      return "notWritable";
    default:
      return "devBuild";
  }
}

function ManualCheck({
  desktop,
  update,
}: {
  desktop: boolean;
  update: ReturnType<typeof useUpdate>;
}) {
  const { t } = useTranslation("update");
  const { check, checking, latest, err, info } = update;
  if (!desktop) return null;
  return (
    <span className="relative">
      <Button size="sm" variant="secondary" disabled={checking} onClick={() => void check(true)}>
        {t(checking ? "checking" : "checkButton")}
      </Button>
      {err && (
        <span role="alert" className="notice notice--popover absolute right-0 top-full w-64">
          {t("error", { error: err })}
        </span>
      )}
      {latest && (
        <span role="status" className="notice notice--popover absolute right-0 top-full w-64">
          {t("upToDate", { version: info.currentVersion })}
        </span>
      )}
    </span>
  );
}
