package main

import (
	// embed 让前端构建产物直接编进二进制，交付时只需要一个可执行文件。
	"embed"
	// log 用于在应用启动失败时打印错误。
	"log"

	// application 是 Wails v3 的核心包，负责创建应用、窗口和服务。
	"github.com/wailsapp/wails/v3/pkg/application"
)

// assets 把 frontend/dist 下的所有文件（含子目录）嵌入二进制。
// 前端 pnpm build 之后 dist 才会被填充，所以第一次构建前要先装依赖并打包前端。
//
//go:embed all:frontend/dist
var assets embed.FS

func main() {
	// 创建一个 Wails 应用：名字、描述只影响系统层面的应用信息。
	app := application.New(application.Options{
		Name:        "Textarea 演示",
		Description: "textarea 的内容实时发给 Go 统计",
		// Services 里注册的实例，其导出方法会同时暴露给前端调用。
		Services: []application.Service{
			application.NewService(&TextService{}),
		},
		// Assets 告诉 Wails 前端文件从哪里读：这里用嵌入的 dist 目录。
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			// 关掉唯一窗口就等于退出应用，符合这种小工具的习惯。
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// 主窗口：URL "/" 表示加载前端入口 index.html。
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Wails · Textarea",
		Width:            760,
		Height:           540,
		URL:              "/",
		BackgroundColour: application.NewRGB(255, 255, 255),
	})

	// Run 会阻塞在当前线程，直到应用退出。
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}