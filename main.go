package main

import (
	_ "embed"
	"log"
	"os"

	"github.com/egoist/mygo"
)

//go:embed resources/icon.png
var appIcon []byte

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return // 已有实例在运行，由它接管
	}

	svc := NewApp()
	mygo.Bind(svc)

	mygo.App.OnSecondInstance(func(args []string, workingDir string) {
		svc.showWindow()
	})

	mygo.App.WhenReady(func() {
		svc.startup()

		startHidden := mygo.App.WasOpenedAtLogin() || hasArg("--hidden")

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:           "内网通",
			Width:           1060,
			Height:          760,
			MinWidth:        880,
			MinHeight:       560,
			Hidden:          startHidden,
			BackgroundColor: "light-dark(#eef1f6, #15171c)",
			StateKey:        "main",
			URL:             "/",
		})
		svc.setWindow(win)

		// 关闭按钮：最小化到托盘（设置里可关闭）。
		win.OnClose(func(e *mygo.CloseEvent) {
			if svc.quitting.Load() || !svc.trayEnabled() {
				return
			}
			e.PreventDefault()
			go win.Hide()
		})

		// 系统托盘
		tray, err := mygo.NewTray(mygo.TrayOptions{
			Icon:    appIcon,
			ToolTip: "内网通 · 局域网传输",
			Menu: mygo.NewMenu([]*mygo.MenuItem{
				{Label: "显示主窗口", Click: func(*mygo.MenuItem, *mygo.Window) { svc.showWindow() }},
				mygo.Separator(),
				{Label: "退出", Click: func(*mygo.MenuItem, *mygo.Window) {
					svc.markQuit()
					mygo.App.Quit()
				}},
			}),
		})
		if err != nil {
			log.Printf("[tray] 托盘不可用: %v", err)
		} else {
			tray.OnClick(func() { svc.showWindow() })
			svc.setTray(tray)
		}

		mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
			svc.Stop()
			svc.StopShare()
			svc.destroyTray()
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func hasArg(want string) bool {
	for _, arg := range os.Args[1:] {
		if arg == want {
			return true
		}
	}
	return false
}
