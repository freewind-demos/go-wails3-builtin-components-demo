package main

import (
	// time 给剪贴板内容加上时间戳，方便看出「刚写进去的是新的」。
	"time"

	// application 提供这里用到的所有内置服务类型。
	"github.com/wailsapp/wails/v3/pkg/application"
)

// ComponentsService 把 Wails 的内置服务包了一层，
// 每个方法对应页面上一张卡片，返回值直接显示在卡片里。
type ComponentsService struct {
	app    *application.App    // 全局应用对象，用来取各种 manager
	window application.Window  // 主窗口，窗口操作要靠它
	pinned bool                // 记录「置顶」状态，因为要来回切换
}

/* ---------------- 窗口 ---------------- */

// ToggleFullscreen 在「全屏」和「普通」之间切换，返回切换后的状态。
func (s *ComponentsService) ToggleFullscreen() bool {
	s.window.ToggleFullscreen()
	return s.window.IsFullscreen()
}

// ToggleAlwaysOnTop 让窗口在「总在最前」和普通之间切换。
func (s *ComponentsService) ToggleAlwaysOnTop() bool {
	s.pinned = !s.pinned
	s.window.SetAlwaysOnTop(s.pinned)
	return s.pinned
}

// CenterWindow 把窗口挪回屏幕正中，并顺手还原成初始尺寸。
func (s *ComponentsService) CenterWindow() string {
	s.window.SetSize(1000, 720)
	s.window.Center()
	return "已居中 1000×720"
}

/* ---------------- 对话框 ---------------- */

// OpenFile 打开系统「选择文件」对话框，返回选中的路径。
func (s *ComponentsService) OpenFile() string {
	path, err := s.app.Dialog.OpenFile().
		SetTitle("选择一个文件").
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "已取消"
	}
	return path
}

// SaveFile 打开系统「保存文件」对话框，返回选中的目标路径。
func (s *ComponentsService) SaveFile() string {
	path, err := s.app.Dialog.SaveFile().
		SetFilename("wails-demo.txt").
		SetMessage("另存为").
		PromptForSingleSelection()
	if err != nil || path == "" {
		return "已取消"
	}
	return path
}

// AskQuestion 弹一个带「要 / 不要」两个按钮的询问框。
// 用户点哪个按钮，通过 dialog 事件异步送回前端。
func (s *ComponentsService) AskQuestion() string {
	dialog := s.app.Dialog.Question()
	dialog.SetTitle("询问")
	dialog.SetMessage("这个 demo 值得留一份吗？")
	dialog.AddButton("不要").
		OnClick(func() { s.app.Event.Emit("dialog", "不要") }).SetAsCancel()
	dialog.AddButton("要").
		OnClick(func() { s.app.Event.Emit("dialog", "要") }).SetAsDefault()
	dialog.Show()
	return "已弹出，等你的选择…"
}

/* ---------------- 剪贴板 ---------------- */

// WriteClipboard 往系统剪贴板写一段带时间戳的文字。
func (s *ComponentsService) WriteClipboard() string {
	text := "来自 Wails 的问候 " + time.Now().Format("15:04:05")
	if !s.app.Clipboard.SetText(text) {
		return "写入失败"
	}
	return text
}

// ReadClipboard 读系统剪贴板的纯文本。
func (s *ComponentsService) ReadClipboard() string {
	text, ok := s.app.Clipboard.Text()
	if !ok {
		return "剪贴板里没有文本"
	}
	return text
}

/* ---------------- 屏幕 ---------------- */

// ScreenInfo 是给前端看的精简屏幕信息（原始 Screen 结构字段太多）。
type ScreenInfo struct {
	Name    string  `json:"name"`
	Width   int     `json:"width"`
	Height  int     `json:"height"`
	Scale   float32 `json:"scale"`
	Primary bool    `json:"primary"`
}

// Screens 列出所有显示器，主屏排在最前。
func (s *ComponentsService) Screens() []ScreenInfo {
	var result []ScreenInfo
	for _, screen := range s.app.Screen.GetAll() {
		result = append(result, ScreenInfo{
			Name:    screen.Name,
			Width:   screen.Size.Width,
			Height:  screen.Size.Height,
			Scale:   screen.ScaleFactor,
			Primary: screen.IsPrimary,
		})
	}
	return result
}

/* ---------------- 运行环境 ---------------- */

// EnvInfo 运行时环境信息。
type EnvInfo struct {
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	DarkMode bool   `json:"darkMode"`
	Accent   string `json:"accent"`
}

// Environment 返回系统、架构、是否深色模式、系统强调色。
func (s *ComponentsService) Environment() EnvInfo {
	info := s.app.Env.Info()
	return EnvInfo{
		OS:       info.OS,
		Arch:     info.Arch,
		DarkMode: s.app.Env.IsDarkMode(),
		Accent:   s.app.Env.GetAccentColor(),
	}
}

/* ---------------- 系统浏览器 ---------------- */

// OpenHomepage 用系统默认浏览器打开 Wails 文档站。
func (s *ComponentsService) OpenHomepage() string {
	if err := s.app.Browser.OpenURL("https://v3.wails.io"); err != nil {
		return "打开失败：" + err.Error()
	}
	return "已交给系统浏览器"
}
