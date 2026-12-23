package container

import (
	"gioui.org/layout"
)

// Stack 层叠布局。
//
// 对应:
//
// Compose: Box
// SwiftUI: ZStack
// Flutter: Stack
//
// 用于: 背景、浮层、Badge、Floating Button
func Stack(
	children ...layout.Widget,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		items := make(
			[]layout.StackChild,
			0,
			len(children),
		)

		for _, child := range children {
			items = append(
				items,
				layout.Stacked(child),
			)
		}

		return layout.Stack{}.Layout(
			gtx,
			items...,
		)
	}
}
