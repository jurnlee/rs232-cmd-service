package main

import (
	"context"
	"embed"
	"log"
	"os"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/windows"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	winapi "golang.org/x/sys/windows"
)

// Version is set at build time via -ldflags
var Version = "dev"

//go:embed all:frontend/dist
var assets embed.FS

// isAdmin checks if the current process is running as administrator
func isAdmin() bool {
	var sid *winapi.SID
	err := winapi.AllocateAndInitializeSid(
		&winapi.SECURITY_NT_AUTHORITY,
		2,
		winapi.SECURITY_BUILTIN_DOMAIN_RID,
		winapi.DOMAIN_ALIAS_RID_ADMINS,
		0, 0, 0, 0, 0, 0,
		&sid,
	)
	if err != nil {
		return false
	}
	defer winapi.FreeSid(sid)

	token := winapi.Token(0)
	member, err := token.IsMember(sid)
	if err != nil {
		return false
	}
	return member
}

// runAsAdmin restarts the current executable with admin privileges
func runAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	cwd, err := os.Getwd()
	if err != nil {
		cwd = ""
	}

	// Convert strings to UTF16 pointers for Windows API
	verb := winapi.StringToUTF16Ptr("runas")
	file := winapi.StringToUTF16Ptr(exe)
	var param *uint16
	if len(os.Args) > 1 {
		param = winapi.StringToUTF16Ptr(os.Args[1])
	}
	var cwdPtr *uint16
	if cwd != "" {
		cwdPtr = winapi.StringToUTF16Ptr(cwd)
	}

	return winapi.ShellExecute(0, verb, file, param, cwdPtr, winapi.SW_NORMAL)
}

func main() {
	// Check if running as admin, if not, elevate
	if !isAdmin() {
		log.Println("Not running as administrator, requesting elevation...")
		if err := runAsAdmin(); err != nil {
			log.Printf("Failed to elevate privileges: %v", err)
		}
		// Exit current process, the elevated one will take over
		os.Exit(0)
	}

	app := NewApp()

	// Create application menu
	appMenu := createMenu(app)

	err := wails.Run(&options.App{
		Title:             "RS232 Shutdown Service",
		Width:             900,
		Height:            700,
		MinWidth:          800,
		MinHeight:         600,
		DisableResize:     false,
		Fullscreen:        false,
		Frameless:         false,
		StartHidden:       false,
		HideWindowOnClose: false,
		BackgroundColour:  &options.RGBA{R: 255, G: 255, B: 255, A: 255},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		Menu:              appMenu,
		OnStartup:         app.startup,
		OnShutdown:        app.shutdown,
		OnBeforeClose:     app.onBeforeClose,
		Bind: []interface{}{
			app,
		},
		Windows: &windows.Options{
			WebviewIsTransparent:              false,
			WindowIsTranslucent:               false,
			DisableWindowIcon:                 false,
			DisableFramelessWindowDecorations: false,
			WebviewUserDataPath:               "",
			Theme:                             windows.SystemDefault,
		},
	})

	if err != nil {
		log.Fatalf("Error: %v", err)
	}
}

func createMenu(app *App) *menu.Menu {
	appMenu := menu.NewMenu()

	// File menu
	fileMenu := appMenu.AddSubmenu("文件")
	fileMenu.AddText("重新加载配置", keys.CmdOrCtrl("r"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "config:reload")
	})
	fileMenu.AddSeparator()
	fileMenu.AddText("退出", keys.CmdOrCtrl("q"), func(_ *menu.CallbackData) {
		runtime.Quit(app.ctx)
	})

	// Service menu
	serviceMenu := appMenu.AddSubmenu("服务")
	serviceMenu.AddText("启动服务", nil, func(_ *menu.CallbackData) {
		go func() {
			_ = app.StartService()
			runtime.EventsEmit(app.ctx, "service:status-changed")
		}()
	})
	serviceMenu.AddText("停止服务", nil, func(_ *menu.CallbackData) {
		go func() {
			_ = app.StopService()
			runtime.EventsEmit(app.ctx, "service:status-changed")
		}()
	})
	serviceMenu.AddText("重启服务", nil, func(_ *menu.CallbackData) {
		go func() {
			_ = app.RestartService()
			runtime.EventsEmit(app.ctx, "service:status-changed")
		}()
	})
	serviceMenu.AddSeparator()
	serviceMenu.AddText("安装服务", nil, func(_ *menu.CallbackData) {
		go func() {
			_ = app.InstallService()
			runtime.EventsEmit(app.ctx, "service:status-changed")
		}()
	})
	serviceMenu.AddText("卸载服务", nil, func(_ *menu.CallbackData) {
		go func() {
			_ = app.UninstallService()
			runtime.EventsEmit(app.ctx, "service:status-changed")
		}()
	})

	// View menu
	viewMenu := appMenu.AddSubmenu("视图")
	viewMenu.AddText("配置", keys.CmdOrCtrl("1"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "tab:change", "config")
	})
	viewMenu.AddText("服务控制", keys.CmdOrCtrl("2"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "tab:change", "service")
	})
	viewMenu.AddText("日志", keys.CmdOrCtrl("3"), func(_ *menu.CallbackData) {
		runtime.EventsEmit(app.ctx, "tab:change", "logs")
	})

	// Help menu
	helpMenu := appMenu.AddSubmenu("帮助")
	helpMenu.AddText("关于", nil, func(_ *menu.CallbackData) {
		_, _ = runtime.MessageDialog(app.ctx, runtime.MessageDialogOptions{
			Type:    runtime.InfoDialog,
			Title:   "关于 RS232 Shutdown Service",
			Message: "RS232 Shutdown Service GUI v1.0.0\n\n用于管理 RS232 串口关机服务的图形界面工具。",
		})
	})

	return appMenu
}

func (a *App) onBeforeClose(ctx context.Context) bool {
	// Stop log watcher when closing
	if a.logWatcher != nil {
		a.logWatcher.Stop()
	}
	// Explicitly quit the application to ensure all processes are terminated
	runtime.Quit(ctx)
	// Return false to allow the window to close
	return false
}