package main

import "gioui.org/app"

// windowPlatform 封装平台相关的窗口外壳能力：窗口定位、形状裁剪与原生右键菜单。
// 行情调度、交易时段与绘制逻辑保持平台无关；非 Windows 平台使用空实现。
type windowPlatform interface {
	// Attach 在窗口创建后调用，负责启动平台相关的窗口处理。
	Attach(ev app.ViewEvent, w *app.Window)
	// ShapeChanged 在窗口尺寸变化后调用，用于同步平台侧的窗口形状。
	ShapeChanged()
}
