package main

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/style"
)

const (
	barGapDp     = unit.Dp(2)
	labelSpaceDp = unit.Dp(22)
	barLabelSize = unit.Sp(10)
)

var (
	barColor        = color.NRGBA{R: 0x90, G: 0xA4, B: 0xAE, A: 0xFF}
	barCompareColor = color.NRGBA{R: 0xFF, G: 0xB3, B: 0x00, A: 0xFF}
	barSwapColor    = color.NRGBA{R: 0xF4, G: 0x43, B: 0x36, A: 0xFF}
	barSortedColor  = color.NRGBA{R: 0x4C, G: 0xAF, B: 0x50, A: 0xFF}
)

func drawBars(
	gtx layout.Context,
	th *style.Theme,
	values []int,
	sorted []bool,
	last Step,
	hasLast bool,
	anim *swapAnimation,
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

	labelSpace := gtx.Dp(labelSpaceDp)
	if labelSpace > size.Y/3 {
		labelSpace = size.Y / 3
	}

	bounds := image.Rect(0, labelSpace, size.X, size.Y)
	if bounds.Dy() <= 0 {
		return layout.Dimensions{Size: size}
	}

	vp := fitViewport(
		bounds,
		len(values),
		maxValue,
		gtx.Dp(barGapDp),
	)

	animating := false
	swapT := 0.0
	if anim != nil {
		raw := progress(gtx.Now, anim.start, anim.duration)
		swapT = easeInOutCubic(raw)
		animating = raw < 1 &&
			anim.i >= 0 && anim.i < len(values) &&
			anim.j >= 0 && anim.j < len(values) &&
			anim.i != anim.j
	}

	for i, v := range values {
		if animating && (i == anim.i || i == anim.j) {
			continue
		}
		rect := vp.barRectAt(float32(i), v)
		fillRect(gtx.Ops, rect, barColorAt(i, sorted, last, hasLast))
		drawBarLabel(gtx, th, v, rect)
	}

	if animating {
		// 交换后 values[anim.j] 是原 anim.i 处的柱子，反之亦然。
		posToJ := float32(lerp(float64(anim.i), float64(anim.j), swapT))
		posToI := float32(lerp(float64(anim.j), float64(anim.i), swapT))

		rectA := vp.barRectAt(posToJ, values[anim.j])
		fillRect(gtx.Ops, rectA, barColorAt(anim.j, sorted, last, hasLast))
		drawBarLabel(gtx, th, values[anim.j], rectA)

		rectB := vp.barRectAt(posToI, values[anim.i])
		fillRect(gtx.Ops, rectB, barColorAt(anim.i, sorted, last, hasLast))
		drawBarLabel(gtx, th, values[anim.i], rectB)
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

func drawBarLabel(
	gtx layout.Context,
	th *style.Theme,
	value int,
	barRect image.Rectangle,
) {
	if value < 0 {
		value = 0
	}

	label := material.Label(th.Material, barLabelSize, strconv.Itoa(value))
	label.MaxLines = 1

	measureGtx := gtx
	measureGtx.Constraints = layout.Constraints{
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}

	macro := op.Record(gtx.Ops)
	dims := label.Layout(measureGtx)
	call := macro.Stop()

	x := barRect.Min.X + (barRect.Dx()-dims.Size.X)/2
	if x < 0 {
		x = 0
	}
	y := barRect.Min.Y - dims.Size.Y - gtx.Dp(unit.Dp(2))
	if y < 0 {
		y = 0
	}

	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func fillRect(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	defer clip.Rect{Min: r.Min, Max: r.Max}.Push(ops).Pop()
	paint.Fill(ops, col)
}
