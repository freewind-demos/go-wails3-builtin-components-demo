import React from "react";
import ReactDOM from "react-dom/client";

// 无 class 主题，负责排版和按钮的默认外观。
import "sakura.css/css/sakura.css";
// 卡片网格等布局样式。
import "./app.css";

import App from "./App.jsx";

ReactDOM.createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);