import { useEffect, useState } from "react";
import { Call, Events } from "@wailsio/runtime";

// 所有 Go 方法都在 main.ComponentsService 下，这里统一拼一次前缀。
const call = (method, ...args) =>
  Call.ByName(`main.ComponentsService.${method}`, ...args);

export default function App() {
  // 每张卡片最后一行显示的结果，按卡片 id 存。
  const [result, setResult] = useState({});
  // 事件卡片显示的当前时间。
  const [tick, setTick] = useState("--:--:--");

  // 写一条结果到指定卡片。
  const show = (id, value) =>
    setResult((prev) => ({ ...prev, [id]: String(value) }));

  useEffect(() => {
    // Go 推过来的三类事件：每秒时间、右键菜单点击、对话框选择。
    const offs = [
      Events.On("tick", (event) => setTick(event.data)),
      Events.On("menu", (event) => show("menu", `点了「${event.data}」`)),
      Events.On("dialog", (event) => show("dialog", `你选了「${event.data}」`)),
    ];
    // 组件卸载时取消订阅，避免重复绑定。
    return () => offs.forEach((off) => off());
  }, []);

  return (
    <main className="grid">
      <Card id="window" title="窗口" result={result.window}>
        <button
          onClick={async () =>
            show("window", (await call("ToggleFullscreen")) ? "全屏中" : "已退出全屏")
          }
        >
          全屏
        </button>
        <button
          onClick={async () =>
            show("window", (await call("ToggleAlwaysOnTop")) ? "已置顶" : "已取消置顶")
          }
        >
          置顶
        </button>
        <button onClick={async () => show("window", await call("CenterWindow"))}>
          居中
        </button>
      </Card>

      <Card id="dialog" title="对话框" result={result.dialog}>
        <button onClick={async () => show("dialog", await call("OpenFile"))}>
          选文件
        </button>
        <button onClick={async () => show("dialog", await call("SaveFile"))}>
          存文件
        </button>
        <button onClick={async () => show("dialog", await call("AskQuestion"))}>
          询问
        </button>
      </Card>

      <Card id="clipboard" title="剪贴板" result={result.clipboard}>
        <button onClick={async () => show("clipboard", await call("WriteClipboard"))}>
          写入
        </button>
        <button onClick={async () => show("clipboard", await call("ReadClipboard"))}>
          读取
        </button>
      </Card>

      <Card id="screen" title="屏幕" result={result.screen}>
        <button
          onClick={async () => {
            const screens = await call("Screens");
            show(
              "screen",
              screens
                .map(
                  (s) =>
                    `${s.primary ? "主屏" : "副屏"} ${s.width}×${s.height}@${s.scale}x`
                )
                .join(" · ")
            );
          }}
        >
          读取
        </button>
      </Card>

      <Card id="env" title="运行环境" result={result.env}>
        <button
          onClick={async () => {
            const env = await call("Environment");
            show(
              "env",
              `${env.os} / ${env.arch} / ${env.darkMode ? "深色" : "浅色"} / ${env.accent}`
            );
          }}
        >
          读取
        </button>
      </Card>

      <Card id="browser" title="系统浏览器" result={result.browser}>
        <button onClick={async () => show("browser", await call("OpenHomepage"))}>
          打开官网
        </button>
      </Card>

      <Card id="menu" title="右键菜单" result={result.menu}>
        {/* 这个 div 上挂了 CSS 变量 --custom-contextmenu，右键就会弹 Go 里注册的菜单 */}
        <div className="menu-zone">在这里右键</div>
      </Card>

      <Card id="event" title="事件" result={result.event}>
        <time className="tick">{tick}</time>
      </Card>
    </main>
  );
}

// 卡片外壳：标题 + 按钮区 + 底部结果行。
function Card({ title, result, children }) {
  return (
    <section className="card">
      <h3>{title}</h3>
      <div className="actions">{children}</div>
      <p className="result">{result ?? ""}</p>
    </section>
  );
}