package main

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

var (
	barColor        = color.NRGBA{R: 0x90, G: 0xA4, B: 0xAE, A: 0xFF}
	barCompareColor = color.NRGBA{R: 0xFF, G: 0xB3, B: 0x00, A: 0xFF}
	barSwapColor    = color.NRGBA{R: 0xF4, G: 0x43, B: 0x36, A: 0xFF}
	barSortedColor  = color.NRGBA{R: 0x4C, G: 0xAF, B: 0x50, A: 0xFF}
)

func drawBars(
	gtx layout.Context,
	values []int,
	sorted []bool,
	last Step,
	hasLast bool,
) layout.Dimensions {

	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 || len(values) == 0 {
		return layout.Dimensions{Size: size}
	}

	maxValue := 0
	for _, v := range values {
		if v > maxValue {
			maxValue = v
		}
	}
	if maxValue <= 0 {
		return layout.Dimensions{Size: size}
	}

	n := len(values)
	gap := gtx.Dp(unit.Dp(2))
	barWidth := (size.X - gap*(n-1)) / n
	if barWidth < 1 {
		gap = 0
		barWidth = size.X / n
	}
	if barWidth < 1 {
		barWidth = 1
	}

	for i, v := range values {
		if v < 0 {
			v = 0
		}

		h := v * size.Y / maxValue
		if v > 0 && h == 0 {
			h = 1
		}
		if h > size.Y {
			h = size.Y
		}

		x0 := i * (barWidth + gap)
		rect := image.Rect(x0, size.Y-h, x0+barWidth, size.Y)
		fillRect(gtx.Ops, rect, barColorAt(i, sorted, last, hasLast))
	}

	return layout.Dimensions{Size: size}
}

func barColorAt(
	index int,
	sorted []bool,
	last Step,
	hasLast bool,
) color.NRGBA {

	col := barColor

	if index < len(sorted) && sorted[index] {
		col = barSortedColor
	}

	if hasLast {
		switch last.Kind {
		case Compare:
			if index == last.I || index == last.J {
				col = barCompareColor
			}
		case Swap:
			if index == last.I || index == last.J {
				col = barSwapColor
			}
		}
	}

	return col
}

func fillRect(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	defer clip.Rect{Min: r.Min, Max: r.Max}.Push(ops).Pop()
	paint.Fill(ops, col)
}
