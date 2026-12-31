package main

import (
	"image"
	"image/color"
	"strconv"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/style"
)

const (
	barGapDp            = unit.Dp(2)
	labelSpaceDp        = unit.Dp(22)
	barLabelSize        = unit.Sp(10)
	barLabelFullWidthDp = unit.Dp(24)
	barLabelPitchDp     = unit.Dp(22)
)

var (
	barColor         = color.NRGBA{R: 0x90, G: 0xA4, B: 0xAE, A: 0xFF}
	barCompareColor  = color.NRGBA{R: 0xFF, G: 0xB3, B: 0x00, A: 0xFF}
	barSwapColor     = color.NRGBA{R: 0xF4, G: 0x43, B: 0x36, A: 0xFF}
	barSortedColor   = color.NRGBA{R: 0x4C, G: 0xAF, B: 0x50, A: 0xFF}
	barHoverColor    = color.NRGBA{R: 0x00, G: 0xAC, B: 0xC1, A: 0xFF}
	barSelectedColor = color.NRGBA{R: 0x7B, G: 0x1F, B: 0xA2, A: 0xFF}
)

type barView struct {
	values   []int
	sorted   []bool
	last     Step
	hasLast  bool
	anim     *swapAnimation
	hovered  int
	selected int
}

func fitBarsViewport(gtx layout.Context, values []int) (canvas.Viewport, bool) {
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 || len(values) == 0 {
		return canvas.Viewport{}, false
	}

	maxValue := 0
	for _, v := range values {
		if v > maxValue {
			maxValue = v
		}
	}
	if maxValue <= 0 {
		return canvas.Viewport{}, false
	}

	labelSpace := gtx.Dp(labelSpaceDp)
	if labelSpace > size.Y/3 {
		labelSpace = size.Y / 3
	}

	bounds := image.Rect(0, labelSpace, size.X, size.Y)
	if bounds.Dy() <= 0 {
		return canvas.Viewport{}, false
	}

	return canvas.FitViewport(
		bounds,
		len(values),
		maxValue,
		gtx.Dp(barGapDp),
	), true
}

func drawBars(
	gtx layout.Context,
	th *style.Theme,
	view barView,
) layout.Dimensions {

	size := gtx.Constraints.Max
	vp, ok := fitBarsViewport(gtx, view.values)
	if !ok {
		return layout.Dimensions{Size: size}
	}

	swap := view.anim
	animating := false
	swapT := 0.0
	if swap != nil {
		raw := anim.Progress(gtx.Now, swap.start, swap.duration)
		swapT = anim.EaseInOutCubic(raw)
		animating = raw < 1 &&
			swap.i >= 0 && swap.i < len(view.values) &&
			swap.j >= 0 && swap.j < len(view.values) &&
			swap.i != swap.j
	}

	stride := labelStride(gtx, vp, len(view.values))
	for i, v := range view.values {
		if animating && (i == swap.i || i == swap.j) {
			continue
		}
		rect := vp.BarRectAt(float32(i), v)
		draw.FillRect(gtx.Ops, rect, barColorAt(i, view))
		if shouldDrawBarLabel(i, stride, view) {
			drawBarLabel(gtx, th, v, rect)
		}
	}

	if animating {
		// 交换后 values[swap.j] 是原 swap.i 处的柱子，反之亦然。
		posToJ := float32(anim.Lerp(float64(swap.i), float64(swap.j), swapT))
		posToI := float32(anim.Lerp(float64(swap.j), float64(swap.i), swapT))

		rectA := vp.BarRectAt(posToJ, view.values[swap.j])
		draw.FillRect(gtx.Ops, rectA, barColorAt(swap.j, view))
		drawBarLabel(gtx, th, view.values[swap.j], rectA)

		rectB := vp.BarRectAt(posToI, view.values[swap.i])
		draw.FillRect(gtx.Ops, rectB, barColorAt(swap.i, view))
		drawBarLabel(gtx, th, view.values[swap.i], rectB)
	}

	return layout.Dimensions{Size: size}
}

func labelStride(gtx layout.Context, vp canvas.Viewport, barCount int) int {
	if barCount <= 0 {
		return 0
	}
	if vp.BarWidth >= gtx.Dp(barLabelFullWidthDp) {
		return 1
	}

	pitch := vp.BarWidth + vp.Gap
	if pitch <= 0 {
		return 0
	}

	minPitch := gtx.Dp(barLabelPitchDp)
	stride := 1
	for stride < barCount && stride*pitch < minPitch {
		stride++
	}
	return stride
}

func shouldDrawBarLabel(index, stride int, view barView) bool {
	if stride > 0 && index%stride == 0 {
		return true
	}
	if index == view.selected || index == view.hovered {
		return true
	}
	if view.hasLast && (view.last.Kind == Compare || view.last.Kind == Swap) {
		return index == view.last.I || index == view.last.J
	}
	return false
}

func barColorAt(
	index int,
	view barView,
) color.NRGBA {

	col := barColor

	if index < len(view.sorted) && view.sorted[index] {
		col = barSortedColor
	}

	if view.hasLast {
		switch view.last.Kind {
		case Compare:
			if index == view.last.I || index == view.last.J {
				col = barCompareColor
			}
		case Swap:
			if index == view.last.I || index == view.last.J {
				col = barSwapColor
			}
		}
	}

	if index == view.selected {
		col = barSelectedColor
	}
	if index == view.hovered {
		col = barHoverColor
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
