package modifier

import (
	"gioui.org/layout"
	"gioui.org/unit"
)

// Padding 给元素增加内边距。
//
// 对应:
//
// Compose: Modifier.padding()
// SwiftUI: padding()
// Flutter: Padding()
// Gio: layout.Inset
func Padding(
	value unit.Dp,
	child layout.Widget,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		return layout.Inset{
			Top:    value,
			Bottom: value,
			Left:   value,
			Right:  value,
		}.Layout(gtx, child)
	}
}
