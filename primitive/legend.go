package primitive

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/style"
)

const legendSwatchDp = unit.Dp(10)

// LegendItem 图例项：色块与说明文字。
type LegendItem struct {
	Color color.NRGBA
	Label string
}

// Swatch 颜色色块。
func Swatch(
	th *style.Theme,
	col color.NRGBA,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		size := gtx.Dp(legendSwatchDp)
		rect := image.Rect(0, 0, size, size)
		radius := max(1, size/4)

		area := clip.UniformRRect(rect, radius).Push(gtx.Ops)

		border := gtx.Dp(unit.Dp(1))
		if size <= border*2 {
			paint.Fill(gtx.Ops, col)
			area.Pop()
			return layout.Dimensions{Size: image.Pt(size, size)}
		}

		paint.Fill(gtx.Ops, th.Palette.Border)
		inner := clip.UniformRRect(rect.Inset(border), max(1, radius-border)).Push(gtx.Ops)
		paint.Fill(gtx.Ops, col)
		inner.Pop()
		area.Pop()

		return layout.Dimensions{Size: image.Pt(size, size)}
	}
}

// Legend 横向排列的图例。
func Legend(
	th *style.Theme,
	items []LegendItem,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		children := make([]layout.Widget, 0, len(items))
		for _, item := range items {
			item := item
			children = append(
				children,
				container.Row(
					container.Options{
						Spacing:   th.Spacing.Small,
						Alignment: layout.Middle,
					},
					Swatch(th, item.Color),
					Caption(th, item.Label),
				),
			)
		}

		return container.Row(
			container.Options{
				Spacing:   th.Spacing.Medium,
				Alignment: layout.Middle,
			},
			children...,
		)(gtx)
	}
}
