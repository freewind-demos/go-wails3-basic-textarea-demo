import React from "react";
import ReactDOM from "react-dom/client";

// sakura.css 是一个「无 class」主题：只靠标签名就能拿到完整排版。
import "sakura.css/css/sakura.css";
// 本 demo 自己的布局样式。
import "./app.css";

import App from "./App.jsx";

// 把 App 挂到 index.html 里的 #root 上。
ReactDOM.createRoot(document.getElementById("root")).render(
  <React.StrictMode>
    <App />
  </React.StrictMode>
);