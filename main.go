package main

import (
	// embed 用于把前端构建产物编进二进制。
	"embed"
	// log 在启动失败时打印原因。
	"log"
	// time 用来给事件推送和剪贴板内容加时间戳。
	"time"

	// application 提供 Wails v3 的全部内置能力：窗口、对话框、剪贴板、托盘等。
	"github.com/wailsapp/wails/v3/pkg/application"
)

// assets 把 frontend/dist 整个目录嵌入二进制。
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 服务实例先创建，窗口创建后再补上引用（服务里的方法要用到窗口）。
	service := &ComponentsService{}

	app := application.New(application.Options{
		Name:        "内置组件演示",
		Description: "逐个展示 Wails v3 自带的能力",
		Services: []application.Service{
			application.NewService(service),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// 服务里的方法需要 app 才能调对话框、剪贴板、事件等，这里把引用递进去。
	service.app = app

	// 主窗口：宽度够放下两列卡片。
	window := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Wails · 内置组件",
		Width:            1000,
		Height:           640,
		URL:              "/",
		BackgroundColour: application.NewRGB(247, 247, 248),
	})

	// 窗口创建完再交给服务，之后每个按钮都能操作这个窗口。
	service.window = window

	// 注册右键菜单：前端只要用 CSS 变量 --custom-contextmenu 指到名字即可。
	registerContextMenu(app)

	// 每秒往前端推一个事件，演示 Go 主动通知页面的通道。
	go func() {
		for {
			app.Event.Emit("tick", time.Now().Format("15:04:05"))
			time.Sleep(time.Second)
		}
	}()

	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}

// registerContextMenu 注册一个具名右键菜单。
// NewContextMenu 会按名字自动登记，前端用 CSS 变量引用这个名字。
func registerContextMenu(app *application.App) {
	menu := application.NewContextMenu("builtin-menu")

	// 每一项点击后都往前端发一个事件，页面据此显示「点了哪一项」。
	emit := func(label string) func(*application.Context) {
		return func(_ *application.Context) {
			app.Event.Emit("menu", label)
		}
	}

	menu.Add("复制").OnClick(emit("复制"))
	menu.Add("粘贴").OnClick(emit("粘贴"))
	// 分隔线属于菜单组件的一部分，顺手演示。
	menu.AddSeparator()
	menu.Add("删除").OnClick(emit("删除"))
	menu.Add("重命名").OnClick(emit("重命名"))
}