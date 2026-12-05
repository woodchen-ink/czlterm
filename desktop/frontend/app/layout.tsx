import type { Metadata } from "next";

import { LanguageProvider } from "@/components/language-provider";
import { Toaster } from "@/components/ui/sonner";
import { TooltipProvider } from "@/components/ui/tooltip";

import "./globals.css";

export const metadata: Metadata = {
  title: "czlterm",
  description: "SSH / RDP / VNC 连接管理",
};

// 赶在首帧前跟随系统深浅色并标记平台 (mac / win), 避免闪白, 顶行首帧就给窗口按钮让好位置。
// Wails 把 ipc.js 插在 head 最前面, 这里已能看到 WailsInvoke: 有它就是客户端, 打上 data-app-shell 收紧文字选择。
const bootScript = `(function(){var d=document.documentElement;var m=window.matchMedia("(prefers-color-scheme: dark)");function a(){d.classList.toggle("dark",m.matches);d.style.colorScheme=m.matches?"dark":"light"}a();m.addEventListener("change",a);if(/Mac/.test(navigator.platform))d.classList.add("mac");else if(/Win/.test(navigator.platform))d.classList.add("win");if(window.WailsInvoke)d.setAttribute("data-app-shell","")})()`;

export default function RootLayout({ children }: { children: React.ReactNode }) {
  return (
    <html lang="zh-CN" className="h-full antialiased" suppressHydrationWarning>
      <head>
        <script dangerouslySetInnerHTML={{ __html: bootScript }} />
      </head>
      {/* 主壳锁死视口高度: 侧栏与右侧面板各自内部滚动。 */}
      <body className="h-full overflow-hidden">
        <LanguageProvider>
          <TooltipProvider delayDuration={300}>
            {children}
            <Toaster position="bottom-right" />
          </TooltipProvider>
        </LanguageProvider>
      </body>
    </html>
  );
}
