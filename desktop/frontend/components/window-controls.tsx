"use client";

import { useEffect, useState } from "react";
import { CopyIcon, MinusIcon, SquareIcon, XIcon } from "lucide-react";

import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { WindowIsFullscreen, WindowIsMaximised, WindowMinimise, WindowToggleMaximise } from "@/wailsjs/runtime/runtime";

/** 客户端运行在哪个平台上; 网页预览 (无 data-app-shell) 返回 null, 不画窗口按钮也不预留位置。 */
function shellPlatform(): "win" | "mac" | null {
  const d = document.documentElement;
  if (!d.hasAttribute("data-app-shell")) return null;
  if (d.classList.contains("win")) return "win";
  if (d.classList.contains("mac")) return "mac";
  return null;
}

/**
 * 窗口没有系统标题栏, 顶行兼作标题栏:
 * - 带 `data-window-drag` 的行可拖动窗口, 双击最大化 / 还原; 行里的按钮、标签、输入框不拖动 (globals.css)。
 * - Windows 在右上角画最小化、最大化、关闭; 按钮透明底、高度等于顶行, 直接融进下面那一行, 顶行按 `--window-inset-right` 让出宽度。
 * - macOS 保留原生红绿灯, 顶行按 `--window-inset-left` 让位; 全屏时红绿灯消失, 让位一并取消。
 * 窗口里只挂一份, 关闭沿用各窗口原有行为 (主窗口隐藏到托盘, VNC 窗口退出)。
 */
export function WindowControls({ tone = "app", onClose }: { tone?: "app" | "dark"; onClose: () => void }) {
  const [platform, setPlatform] = useState<"win" | "mac" | null>(null);
  const [maximised, setMaximised] = useState(false);

  useEffect(() => {
    const p = shellPlatform();
    queueMicrotask(() => setPlatform(p));
    if (!p) return;
    const sync = () => {
      if (p === "win") void WindowIsMaximised().then(setMaximised);
      else void WindowIsFullscreen().then((f) => document.documentElement.classList.toggle("window-fullscreen", f));
    };
    const onDblClick = (e: MouseEvent) => {
      const el = e.target instanceof Element ? e.target : null;
      if (el && getComputedStyle(el).getPropertyValue("--wails-draggable").trim() === "drag") WindowToggleMaximise();
    };
    sync();
    window.addEventListener("resize", sync);
    document.addEventListener("dblclick", onDblClick);
    return () => {
      window.removeEventListener("resize", sync);
      document.removeEventListener("dblclick", onDblClick);
    };
  }, []);

  if (platform !== "win") return null;
  return (
    <div className={cn("window-controls", tone === "dark" && "window-controls-dark")}>
      <button type="button" aria-label={t("最小化")} onClick={() => WindowMinimise()}>
        <MinusIcon />
      </button>
      <button type="button" aria-label={maximised ? t("还原") : t("最大化")} onClick={() => WindowToggleMaximise()}>
        {maximised ? <CopyIcon className="-scale-x-100" /> : <SquareIcon />}
      </button>
      <button type="button" aria-label={t("关闭")} className="window-close" onClick={onClose}>
        <XIcon />
      </button>
    </div>
  );
}
