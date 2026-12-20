import { afterEach, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import "../../i18n";
import { RoutesPanel } from "./RoutesPanel";

afterEach(() => vi.unstubAllGlobals());

it("启动路由失败保留安装提示和网络错误，成功重试后清除", async () => {
  const state = { router: { running: false, addr: "", version: "" }, routes: [] };
  const fetch = vi
    .fn(async () => Response.json(state))
    .mockResolvedValueOnce(Response.json(state))
    .mockResolvedValueOnce(Response.json({ error: "Install CLI" }, { status: 503 }))
    .mockRejectedValueOnce(new Error("offline"))
    .mockResolvedValueOnce(Response.json({ running: true }));
  vi.stubGlobal("fetch", fetch);

  render(<RoutesPanel />);
  const user = userEvent.setup();
  const button = screen.getByTestId("router-ensure-button");
  await user.click(button);
  expect(screen.getByRole("alert")).toHaveTextContent("Install CLI");
  await user.click(button);
  expect(screen.getByRole("alert")).toHaveTextContent("offline");
  await user.click(button);
  expect(screen.queryByRole("alert")).toBeNull();
  expect(fetch).toHaveBeenLastCalledWith("./api/v1/routes");
});
