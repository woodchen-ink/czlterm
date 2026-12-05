package main

import (
	"embed"
	"log"
	"os"
	"runtime"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/mac"
	"github.com/wailsapp/wails/v2/pkg/options/windows"

	"github.com/woodchen-ink/czlterm/desktop/internal/askpass"
	"github.com/woodchen-ink/czlterm/desktop/internal/autostart"
	"github.com/woodchen-ink/czlterm/desktop/internal/launch"
	"github.com/woodchen-ink/czlterm/desktop/internal/mcpbridge"
	"github.com/woodchen-ink/czlterm/desktop/internal/paths"
	"github.com/woodchen-ink/czlterm/desktop/internal/platform"
)

// all: 前缀是必须的: Next.js 导出产物里有 _next 目录, 默认 embed 规则会跳过下划线开头的目录。
//
//go:embed all:frontend/out
var assets embed.FS

func main() {
	// SSH 代理 helper 直接保留标准流, 不能初始化 GUI、日志或单实例锁。
	if len(os.Args) > 1 && os.Args[1] == "ssh-proxy" {
		os.Exit(launch.RunSSHProxy(os.Args[2:]))
	}
	// 被 ssh 当作 SSH_ASKPASS 调起: ssh 以提示语为参数调用, 只能靠环境变量识别。见 internal/askpass。
	if askpass.Active() {
		os.Exit(askpass.Run(os.Args[1:]))
	}
	// 主程序弹出的独立 VNC 窗口, 见 vnc_window.go。
	if len(os.Args) > 1 && os.Args[1] == vncWindowArg {
		os.Exit(runVNCWindow())
	}
	// `czlterm mcp` 作为 MCP stdio 桥运行, 不启动窗口。
	if len(os.Args) > 1 && os.Args[1] == "mcp" {
		os.Exit(mcpbridge.Run(version))
	}

	platform.ImportLoginPath()
	app := NewApp()

	// WebView2 默认把数据目录放在 %APPDATA% (Roaming), 改到安装根目录的 cache 下。
	webviewDir, err := paths.Cache("webview")
	if err != nil {
		log.Fatalf("1 resolve app dir: %v", err)
	}

	err = wails.Run(&options.App{
		Title:     "czlterm",
		Width:     1100,
		Height:    720,
		MinWidth:  760,
		MinHeight: 480,
		// Windows 不要系统标题栏: 窗口按钮由前端画在顶行里 (components/window-controls.tsx); macOS 用 TitleBarHiddenInset 保留红绿灯。
		Frameless: runtime.GOOS == "windows",
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		// 两个实例会各开一套 agent 与 MCP 端点并争写 mcp.json; 再次启动时唤出已有窗口。
		SingleInstanceLock: &options.SingleInstanceLock{
			UniqueId: paths.InstanceID(),
			OnSecondInstanceLaunch: func(d options.SecondInstanceData) {
				// 协议链接 (登录回调、加入团队、结账回跳) 在 Windows 上由第二个进程带着命令行转来。
				for _, arg := range d.Args {
					if app.handleLink(arg) {
						return
					}
				}
				// 自启拉起时已有实例在运行, 保持原状不弹窗。
				if !autostart.FromArgs(d.Args) {
					app.showWindow()
				}
			},
		},
		Menu:       appMenu(app),
		OnStartup:  app.startup,
		OnShutdown: app.shutdown,
		// 退出前确认是否结束仍在运行的内置终端。
		OnBeforeClose: app.beforeClose,
		// 点 X 只隐藏到后台继续运行, 靠托盘图标 (macOS 为菜单栏图标) 或 Dock 唤回; 退出走托盘菜单 / ⌘Q。
		HideWindowOnClose: runtime.GOOS == "windows" || runtime.GOOS == "darwin",
		// 登录自启时只留托盘 / 菜单栏图标; 仅在有托盘的平台登记自启, 见 internal/autostart。
		StartHidden: autostart.Launched(),
		// VNCWindow 在主窗口里为空, 只为生成独立 VNC 窗口用的前端绑定。
		Bind: []any{app, &VNCWindow{}},
		Windows: &windows.Options{
			WebviewUserDataPath: webviewDir,
		},
		Mac: &mac.Options{
			TitleBar: mac.TitleBarHiddenInset(),
			// macOS 不起第二个进程, 协议链接经系统 URL 事件直接送到本进程。
			OnUrlOpen: func(u string) { app.handleLink(u) },
		},
	})
	if err != nil {
		log.Fatalf("1 run application: %v", err)
	}
}
