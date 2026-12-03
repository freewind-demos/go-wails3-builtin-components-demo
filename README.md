# Go + Wails v3 内置组件演示

## 简介

Wails 本身不带界面组件库（没有按钮、表格、下拉框这些东西），它自带的是**一整套系统级能力**：窗口、原生对话框、剪贴板、屏幕信息、右键菜单、系统托盘等。这个 demo 把它们一屏摆开，每张卡片对应一项能力，点一下就能看到真实效果。

页面一共八张卡片：窗口、对话框、剪贴板、屏幕、运行环境、系统浏览器、右键菜单、事件。

## 快速开始

### 环境要求

- Go 1.26+
- Node.js 18+ 与 pnpm
- macOS 需要 Xcode Command Line Tools

### 运行

```bash
# 安装前端依赖
pnpm --dir frontend install

# 打包前端 + 编译并运行桌面应用
pnpm start
```

## 注意事项

- 窗口标题以「Wails · 」开头，多个框架的 demo 同时打开时也不会认错。
- 「打开官网」会真的调起系统默认浏览器，演示时注意。
- 「选文件 / 存文件」是系统原生对话框，点「取消」时 Go 侧返回空路径，卡片上显示「已取消」。
- 屏幕信息里的 `scale = 2` 表示 2 倍缩放（HiDPI），所以 1920×1080 的逻辑尺寸对应 3840×2160 的物理像素。
- 右键菜单那一格必须真的用鼠标右键点击，浏览器默认右键菜单被 `--default-contextmenu: hide` 关掉了。

## 教程

1. **这些能力都在 `application.App` 上**

   创建应用后拿到的对象，本身就是各个管理器的集合：

   ```go
   app.Window        // 窗口
   app.Dialog        // 原生对话框
   app.Clipboard     // 剪贴板
   app.Screen        // 显示器
   app.Env           // 运行环境
   app.Browser       // 系统浏览器
   app.ContextMenu   // 右键菜单
   app.Event         // 事件通道
   app.SystemTray    // 系统托盘
   ```

   它们都是 Go 侧 API，前端不直接碰这些，而是通过下面这层服务转发。

2. **一个服务，多个方法**

   `ComponentsService` 把上面这些管理器包成了普通方法，比如「居中窗口」：

   ```go
   func (s *ComponentsService) CenterWindow() string {
       s.window.SetSize(1000, 640)
       s.window.Center()
       return "已居中 1000×640"
   }
   ```

   前端一行就能调：

   ```js
   await Call.ByName("main.ComponentsService.CenterWindow");
   ```

   服务里持有 `app` 与 `window` 两个引用，它们是在 `application.New` 之后、窗口创建之后补进去的 —— 因为创建服务时窗口还不存在。

3. **右键菜单是「名字 + CSS 变量」的约定**

   Go 侧注册一个具名菜单：

   ```go
   menu := application.NewContextMenu("builtin-menu")
   menu.Add("复制").OnClick(func(*application.Context) { ... })
   ```

   前端只要在元素上用 CSS 自定义属性指向这个名字，右键就会弹出它：

   ```css
   .menu-zone {
     --custom-contextmenu: builtin-menu;
   }
   ```

   这是 v3 里比较特别的一处：菜单的绑定不在 JS 里，而在样式里。菜单项被点击时通过 `app.Event.Emit` 通知页面，所以卡片上能看到「点了哪一项」。

4. **两个方向的通道**

   - 前端 → Go：`Call.ByName`，一问一答，拿返回值。
   - Go → 前端：`app.Event.Emit("tick", ...)`，前端 `Events.On("tick", ...)` 订阅。

   事件卡片里的时钟走的就是第二条通道；对话框询问框的「要 / 不要」也是用事件回传的，因为原生对话框的按钮回调发生在 Go 侧，没有「返回值」可以等。

5. **为什么要包一层服务**

   直接把 `app` 暴露出去也能用，但把「页面需要的能力」列成几个方法后，前端调什么、返回什么就一目了然；换成别的界面（托盘菜单、快捷键）复用的也是同一批方法。