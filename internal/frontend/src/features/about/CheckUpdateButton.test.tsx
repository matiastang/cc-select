import { describe, it, expect, vi, beforeEach, afterEach } from "vitest";
import { act, render, screen, fireEvent, waitFor } from "@testing-library/react";
import { I18nextProvider } from "react-i18next";
import i18n from "../../i18n";
import { CheckUpdateButton } from "./CheckUpdateButton";

// 组件单测覆盖 CheckUpdateButton 的状态机：
// 无更新隐藏 / 有更新显示按钮 / 安装成功显示重启卡片 / refused 显示精确指引 / 错误显示错误卡片。
// 真实浏览器交互（含 Go embed 后端）由 e2e 覆盖。

// 构造最小 fetch Response 形状（ok + json()）。
function res(body: Record<string, unknown>, ok = true) {
  return { ok, status: ok ? 200 : 409, json: () => Promise.resolve(body) };
}

function renderWithI18n(ui: React.ReactNode) {
  return render(<I18nextProvider i18n={i18n}>{ui}</I18nextProvider>);
}

describe("CheckUpdateButton", () => {
  let fetchMock: ReturnType<typeof vi.fn>;

  beforeEach(async () => {
    fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock as unknown as typeof fetch);
    await i18n.changeLanguage("zh");
  });

  afterEach(() => vi.unstubAllGlobals());

  it("无更新时不渲染任何内容", async () => {
    fetchMock.mockResolvedValue(res({ hasUpdate: false, currentVersion: "1.0.0" }));
    const { container } = renderWithI18n(<CheckUpdateButton />);
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    await waitFor(() => expect(container.querySelector("button")).toBeNull());
  });

  it("检查请求失败时静默隐藏", async () => {
    fetchMock.mockRejectedValue(new Error("network down"));
    const { container } = renderWithI18n(<CheckUpdateButton />);
    await waitFor(() => expect(fetchMock).toHaveBeenCalled());
    expect(container.querySelector("button")).toBeNull();
  });

  it("有更新时显示「立即更新」按钮", async () => {
    fetchMock.mockResolvedValue(
      res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
    );
    renderWithI18n(<CheckUpdateButton />);
    const btn = await screen.findByTestId("update-now-button");
    expect(btn).toHaveTextContent("1.2.0");
  });

  it("点击更新成功后显示重启提示卡片", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
      )
      .mockResolvedValueOnce(
        res({
          status: "installed",
          fromVersion: "1.0.0",
          toVersion: "1.2.0",
          restartRequired: true,
        }),
      );
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    const card = await screen.findByTestId("update-installed-card");
    expect(card).toHaveTextContent("已更新到 v1.2.0");
    expect(card).toHaveTextContent("cc-select gui");
  });

  it("refused(homebrew) 显示 brew 升级指引而非错误", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
      )
      .mockResolvedValueOnce(res({ refused: true, kind: "homebrew", error: "..." }, false));
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    const card = await screen.findByTestId("update-refused-card");
    expect(card).toHaveTextContent("brew upgrade cc-select");
  });

  it("refused(scoop) 显示 scoop 升级指引，且浮层使用不透明背景修饰类（#10）", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
      )
      .mockResolvedValueOnce(res({ refused: true, kind: "scoop", error: "..." }, false));
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    const card = await screen.findByTestId("update-refused-card");
    expect(card).toHaveTextContent("scoop update cc-select");
    // 浮层卡片叠在页面内容上方，.notice 的半透明底会透出底层文字（#10），
    // 必须带不透明浮层修饰类。
    expect(card).toHaveClass("notice--popover");
  });

  it("refused(dev) 显示 dev 构建指引", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
      )
      .mockResolvedValueOnce(res({ refused: true, kind: "dev", error: "..." }, false));
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    expect(await screen.findByTestId("update-refused-card")).toHaveTextContent("dev 构建");
  });

  it("有更新且带 htmlUrl 时显示更新日志链接", async () => {
    fetchMock.mockResolvedValue(
      res({
        hasUpdate: true,
        currentVersion: "1.0.0",
        latestVersion: "1.2.0",
        htmlUrl: "https://github.com/matiastang/cc-select/releases/tag/v1.2.0",
      }),
    );
    renderWithI18n(<CheckUpdateButton />);
    await screen.findByTestId("update-now-button");
    const link = await screen.findByTestId("update-changelog-link");
    expect(link).toHaveAttribute(
      "href",
      "https://github.com/matiastang/cc-select/releases/tag/v1.2.0",
    );
    expect(link).toHaveAttribute("target", "_blank");
  });

  it("无 htmlUrl 时不渲染更新日志链接", async () => {
    fetchMock.mockResolvedValue(
      res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
    );
    renderWithI18n(<CheckUpdateButton />);
    await screen.findByTestId("update-now-button");
    expect(screen.queryByTestId("update-changelog-link")).toBeNull();
  });

  it("更新成功后卡片内含更新日志链接", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({
          hasUpdate: true,
          currentVersion: "1.0.0",
          latestVersion: "1.2.0",
          htmlUrl: "https://github.com/matiastang/cc-select/releases/tag/v1.2.0",
        }),
      )
      .mockResolvedValueOnce(
        res({
          status: "installed",
          fromVersion: "1.0.0",
          toVersion: "1.2.0",
          restartRequired: true,
        }),
      );
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    const card = await screen.findByTestId("update-installed-card");
    const link = await screen.findByTestId("update-changelog-link");
    expect(card).toContainElement(link);
  });

  it("安装失败显示错误卡片", async () => {
    fetchMock
      .mockResolvedValueOnce(
        res({ hasUpdate: true, currentVersion: "1.0.0", latestVersion: "1.2.0" }),
      )
      .mockResolvedValueOnce(res({ error: "boom" }, false));
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    expect(await screen.findByTestId("update-error-card")).toHaveTextContent("boom");
  });

  it("暂存后等待确认，重启失败可重试且无需重新下载", async () => {
    fetchMock
      .mockResolvedValueOnce(res({ hasUpdate: true, latestVersion: "1.2.3" }))
      .mockResolvedValueOnce(res({ status: "staged", toVersion: "1.2.3" }))
      .mockResolvedValueOnce(res({ error: "helper failed" }, false))
      .mockResolvedValueOnce(res({}));
    renderWithI18n(<CheckUpdateButton />);
    fireEvent.click(await screen.findByTestId("update-now-button"));
    const restart = await screen.findByRole("button", { name: /重启并应用/ });
    expect(screen.queryByTestId("update-installed-card")).toBeNull();
    expect(fetchMock).toHaveBeenCalledTimes(2);
    fireEvent.click(restart);
    expect(await screen.findByRole("alert")).toHaveTextContent("helper failed");
    fireEvent.click(screen.getByRole("button", { name: /重启并应用/ }));
    await waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(4));
    expect(
      fetchMock.mock.calls
        .slice(2)
        .every(([url, opts]) => url.endsWith("/update/restart") && opts.method === "POST"),
    ).toBe(true);
  });

  it("关闭自动检查后启动和定时器均不查询，仍可手动查询", async () => {
    fetchMock.mockImplementation(async (url: string) =>
      url.endsWith("/desktop/settings")
        ? res({ autoUpdateCheck: false })
        : res({ hasUpdate: true, latestVersion: "1.2.3" }),
    );
    vi.useFakeTimers();
    try {
      renderWithI18n(<CheckUpdateButton desktop />);
      await act(async () => {
        await vi.advanceTimersByTimeAsync(6 * 3600 * 1000);
      });
      expect(fetchMock.mock.calls.filter(([url]) => url.includes("update/check"))).toHaveLength(0);
    } finally {
      vi.useRealTimers();
    }
    fireEvent.click(screen.getByRole("button", { name: "检查更新" }));
    expect(await screen.findByTestId("update-now-button")).toHaveTextContent("1.2.3");
    expect(fetchMock).toHaveBeenLastCalledWith("/api/v1/update/check");
  });
  it("桌面自动查询显式标识，手动检查失败可以重新查询", async () => {
    fetchMock
      .mockResolvedValueOnce(res({ autoUpdateCheck: true }))
      .mockResolvedValueOnce(res({ hasUpdate: false }))
      .mockRejectedValueOnce(new Error("offline"))
      .mockResolvedValueOnce(res({ currentVersion: "1.2.3", hasUpdate: false }));
    renderWithI18n(<CheckUpdateButton desktop />);
    await waitFor(() => expect(fetchMock).toHaveBeenLastCalledWith("/api/v1/update/check?auto=1"));
    fireEvent.click(screen.getByRole("button", { name: "检查更新" }));
    expect(await screen.findByRole("alert")).toHaveTextContent("offline");
    fireEvent.click(screen.getByRole("button", { name: "检查更新" }));
    expect(await screen.findByText(/已是最新/)).toHaveTextContent("1.2.3");
  });
});
