package primitive

import (
	"gioui.org/layout"
	"gioui.org/widget/material"
	"github.com/rocwg/gorogio/style"
)

// Text 最基础文本元素

func H3(
	th *style.Theme,
	value string,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		label := material.H3(
			th.Material,
			value,
		)
		label.Color = th.Palette.Text
		return label.Layout(gtx)
	}
}

func Body(
	th *style.Theme,
	value string,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		label := material.Body1(
			th.Material,
			value,
		)
		label.Color = th.Palette.Text
		return label.Layout(gtx)
	}
}

func Caption(
	th *style.Theme,
	value string,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		label := material.Caption(
			th.Material,
			value,
		)
		label.Color = th.Palette.TextMuted
		return label.Layout(gtx)
	}
}
