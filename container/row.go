package container

import (
	"gioui.org/layout"
)

// Row 水平布局容器。
//
// 对应:
//
// Compose: Row
// SwiftUI: HStack
// Flutter: Row
// Gio: layout.Flex + Horizontal
func Row(
	options Options,
	children ...layout.Widget,
) layout.Widget {

	return flexLayout(
		layout.Horizontal,
		options,
		children,
	)
}
