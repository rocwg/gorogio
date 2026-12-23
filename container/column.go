package container

import (
	"gioui.org/layout"
)

// Column 垂直布局容器。
//
// 对应:
//
// Compose: Column
// SwiftUI: VStack
// Flutter: Column
// Gio: layout.Flex + Vertical
func Column(
	options Options,
	children ...layout.Widget,
) layout.Widget {

	return flexLayout(
		layout.Vertical,
		options,
		children,
	)
}
