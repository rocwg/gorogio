package primitive

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/style"
)

const (
	chipPaddingX = unit.Dp(7)
	chipPaddingY = unit.Dp(2)
)

// Chip 浅色底的轻量标签，用于统计信息等次要文本。
func Chip(
	th *style.Theme,
	label string,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		text := material.Caption(th.Material, label)
		text.Color = th.Palette.TextMuted
		text.MaxLines = 1

		padX := gtx.Dp(chipPaddingX)
		padY := gtx.Dp(chipPaddingY)

		measureGtx := gtx
		measureGtx.Constraints.Min = image.Point{}
		if measureGtx.Constraints.Max.X > 2*padX {
			measureGtx.Constraints.Max.X -= 2 * padX
		}

		macro := op.Record(gtx.Ops)
		dims := text.Layout(measureGtx)
		call := macro.Stop()

		size := image.Pt(
			dims.Size.X+2*padX,
			dims.Size.Y+2*padY,
		)
		radius := min(size.X, size.Y) / 2

		area := clip.UniformRRect(image.Rectangle{Max: size}, radius).Push(gtx.Ops)
		paint.Fill(gtx.Ops, th.Palette.SurfaceMuted)
		offset := op.Offset(image.Pt(padX, padY)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		offset.Pop()
		area.Pop()

		return layout.Dimensions{Size: size}
	}
}

// Chips 横向排列的一组轻量标签。
func Chips(
	th *style.Theme,
	labels ...string,
) layout.Widget {

	children := make([]layout.Widget, 0, len(labels))
	for _, label := range labels {
		label := label
		children = append(children, Chip(th, label))
	}

	return container.Row(
		container.Options{
			Spacing:   th.Spacing.Small,
			Alignment: layout.Middle,
		},
		children...,
	)
}
