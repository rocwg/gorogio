package main

import (
	"gioui.org/app"
	"gioui.org/unit"
)

const (
	windowWidth     = unit.Dp(150)
	windowHeight    = unit.Dp(140)
	maxWindowWidth  = unit.Dp(600)
	maxWindowHeight = unit.Dp(480)
)

// windowPlatform 封装平台相关的窗口外壳能力：窗口配置、定位、形状裁剪与原生右键菜单。
// 行情调度、交易时段与绘制逻辑保持平台无关；非 Windows 平台回退为系统装饰窗口。
type windowPlatform interface {
	// Configure 在窗口创建后、进入事件循环前设置平台适配的窗口选项。
	Configure(w *app.Window)
	// Attach 在窗口创建后调用，负责启动平台相关的窗口处理。
	Attach(ev app.ViewEvent, w *app.Window)
	// ShapeChanged 在窗口尺寸变化后调用，用于同步平台侧的窗口形状。
	ShapeChanged()
	// Close 在窗口销毁后停止平台侧的后台处理。
	Close()
}

func commonWindowOptions() []app.Option {
	return []app.Option{
		app.Title("实时股票价格"),
		app.Size(windowWidth, windowHeight),
		app.MinSize(windowWidth, windowHeight),
		app.MaxSize(maxWindowWidth, maxWindowHeight),
	}
}
