package main

import (
	"image"
	"image/color"
	"time"

	"gioui.org/io/system"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/modifier"
)

const (
	contentMargin    = unit.Dp(10)
	progressHeight   = unit.Dp(20)
	progressRadius   = unit.Dp(5)
	rowTextSize      = unit.Sp(14)
	rowLineHeight    = unit.Sp(17)
	barLabelTextSize = unit.Sp(11)
)

var (
	widgetBackground = color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}
	labelGreen       = color.NRGBA{R: 0x00, G: 0xb0, B: 0x50, A: 0xff}
	labelRed         = color.NRGBA{R: 0xf2, G: 0x36, B: 0x45, A: 0xff}
	labelFlat        = color.NRGBA{R: 0xcc, G: 0xcc, B: 0xcc, A: 0xff}
	labelError       = color.NRGBA{R: 0xff, G: 0x6b, B: 0x6b, A: 0xff}
	barBackground    = color.NRGBA{R: 0x2c, G: 0x2c, B: 0x2c, A: 0xff}
	barActive        = color.NRGBA{R: 0x1e, G: 0x88, B: 0xe5, A: 0xff}
	barInactive      = color.NRGBA{R: 0x80, G: 0x80, B: 0x80, A: 0xff}
	barTextColor     = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
)

func (w *stockWidget) draw(gtx layout.Context, now time.Time) {
	draw.FillRect(gtx.Ops, image.Rectangle{Max: gtx.Constraints.Max}, widgetBackground)

	defer clip.Rect{Max: gtx.Constraints.Max}.Push(gtx.Ops).Pop()
	system.ActionInputOp(system.ActionMove).Add(gtx.Ops)

	content := modifier.Padding(contentMargin, func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		barHeight := gtx.Dp(progressHeight)

		contentHeight := size.Y - barHeight
		if contentHeight < 0 {
			contentHeight = 0
		}
		rowsArea := clip.Rect{Max: image.Pt(size.X, contentHeight)}.Push(gtx.Ops)
		y := 0
		for _, row := range w.labelRows() {
			labelGtx := gtx
			labelGtx.Constraints.Min = image.Point{}
			label := material.Label(w.theme, rowTextSize, row.text)
			label.Color = row.color
			label.Alignment = text.Start
			label.LineHeight = rowLineHeight
			offset := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
			dims := label.Layout(labelGtx)
			offset.Pop()
			y += dims.Size.Y
		}
		rowsArea.Pop()

		if size.Y >= barHeight {
			barGtx := gtx
			barGtx.Constraints = layout.Exact(image.Pt(size.X, barHeight))
			offset := op.Offset(image.Pt(0, size.Y-barHeight)).Push(gtx.Ops)
			w.layoutProgressBar(barGtx, now)
			offset.Pop()
		}
		return layout.Dimensions{Size: size}
	})
	content(gtx)

	if !w.nextFrame.IsZero() {
		gtx.Execute(op.InvalidateCmd{At: w.nextFrame})
	}
}

func (w *stockWidget) layoutProgressBar(gtx layout.Context, now time.Time) layout.Dimensions {
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}

	status := tradingStatusAt(now)
	radius := gtx.Dp(progressRadius)

	area := clip.UniformRRect(image.Rectangle{Max: size}, radius).Push(gtx.Ops)
	paint.Fill(gtx.Ops, barBackground)
	area.Pop()

	fillWidth := size.X * status.Percent / 100
	if fillWidth > size.X {
		fillWidth = size.X
	}
	if fillWidth > 0 {
		fillColor := barInactive
		if status.Trading {
			fillColor = barActive
		}
		fillArea := clip.UniformRRect(image.Rectangle{Max: image.Pt(fillWidth, size.Y)}, radius).Push(gtx.Ops)
		paint.Fill(gtx.Ops, fillColor)
		fillArea.Pop()
	}

	label := material.Label(w.theme, barLabelTextSize, status.BarText())
	label.Color = barTextColor
	label.Alignment = text.Middle
	label.MaxLines = 1
	label.Truncator = ""
	return container.Center(func(gtx layout.Context) layout.Dimensions {
		return label.Layout(gtx)
	})(gtx)
}
