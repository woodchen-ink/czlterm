"use client";

import { useEffect, useSyncExternalStore } from "react";

import { AppShell } from "@/components/app-shell";
import { VNCWindowPage } from "@/components/vnc-window";
import { WindowControls } from "@/components/window-controls";
import { isVNCWindow } from "@/lib/api";
import { installSelectAllGuard } from "@/lib/selection";
import { Quit, WindowHide } from "@/wailsjs/runtime/runtime";

const noop = () => () => {};

/**
 * 按所在窗口选页面: 主窗口是连接管理, 弹出的独立 VNC 窗口只有画面。
 * 静态导出时不知道是哪种窗口, 先渲染空, 水合后再选, 免得独立窗口里先挂上 AppShell 去调没有绑定的接口。
 * 窗口按钮按窗口挂一份: 主窗口关闭只隐藏 (与原来点 X 一致, 退出走托盘菜单), VNC 窗口关闭即退出。
 */
export function WindowRoot() {
  const mode = useSyncExternalStore(
    noop,
    () => (isVNCWindow() ? "vnc" : "main"),
    () => null,
  );
  useEffect(() => installSelectAllGuard(), []);
  if (mode === null) return null;
  return mode === "vnc" ? (
    <>
      <VNCWindowPage />
      <WindowControls tone="dark" onClose={Quit} />
    </>
  ) : (
    <>
      <AppShell />
      <WindowControls onClose={WindowHide} />
    </>
  );
}
