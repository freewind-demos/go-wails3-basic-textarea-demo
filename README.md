# Go + Wails v3 基础 Textarea 演示

## 简介

用最小的代码量演示 Wails v3 的一次完整往返：前端 `textarea` 里的文字，每次输入都通过 IPC 交给 Go 统计，Go 把结果返回给 React 渲染成底部那排数字。

界面里没有说明文字，只有一个输入框和四个统计项（字符 / 行 / 单词 / 字节），数字全部来自 Go，前端不做任何本地计算。

## 快速开始

### 环境要求

- Go 1.26+
- Node.js 18+ 与 pnpm
- macOS 需要 Xcode Command Line Tools（Wails 依赖 WebKit 与 cgo）

### 运行

```bash
# 安装前端依赖
pnpm --dir frontend install

# 打包前端 + 编译并运行桌面应用
pnpm start
```

只想调界面时可以单独起 Vite：

```bash
pnpm run dev
```

此时页面能显示，但调用 Go 的那一步会失败，统计数字停在 0。

## 注意事项

- 窗口标题以「Wails · 」开头，多个框架的 demo 同时打开时也不会认错。
- `frontend/dist` 被 `//go:embed` 嵌入二进制，所以直接 `go run .` 之前必须先 `pnpm run build`，否则应用会加载到空白页。
- 服务方法的返回值通过 JSON 序列化，字段名由结构体上的 `json` tag 决定，两边必须保持一致。
- 端口用 Vite 默认值 5173，没有额外配置。

## 教程

1. **Wails v3 的分工**

   Wails 只做三件事：起一个系统原生窗口、在窗口里放一个 WebView、在 Go 和 JS 之间搭一条消息通道。页面本身仍然是普通网页，所以这里能直接用 React + Vite 那一套。

2. **把 Go 服务暴露给前端**

   `application.New` 的 `Services` 里注册的实例，其导出方法会自动成为前端可调用的接口：

   ```go
   Services: []application.Service{
       application.NewService(&TextService{}),
   }
   ```

   在 JS 里用「包名.服务名.方法名」定位，参数和返回值都是 JSON：

   ```js
   const result = await Call.ByName("main.TextService.Analyze", value);
   ```

   没有代码生成、没有手写 binding 文件，改了 Go 方法签名只要重新编译就行。

3. **前端文件怎么进到窗口里**

   `//go:embed all:frontend/dist` 把打包好的静态文件塞进二进制，`application.AssetFileServerFS(assets)` 把它们挂成一个文件服务器，窗口的 `URL: "/"` 就落到 `index.html`。所以发布时只有一个可执行文件，不需要额外带前端目录。

4. **为什么统计放在 Go 里**

   这个 demo 里的计算本身很简单，用 JS 写更短。放在 Go 里是为了把一条完整链路走通：受控输入 → `Call.ByName` → Go 方法 → JSON 回传 → `setState`。真实项目里，这一层通常会换成读写文件、访问数据库或调用系统 API —— 那些是 JS 做不到的部分。

5. **窗口的收尾设置**

   `ApplicationShouldTerminateAfterLastWindowClosed: true` 让关闭窗口等价于退出应用，符合小工具的使用习惯；否则 Wails 会继续留在后台，窗口却再也点不出来。