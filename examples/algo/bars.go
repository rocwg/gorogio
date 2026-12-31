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

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/style"
)

const (
	barGapDp            = unit.Dp(2)
	labelSpaceDp        = unit.Dp(22)
	markerBandDp        = unit.Dp(16)
	barLabelSize        = unit.Sp(10)
	barMarkerSize       = unit.Sp(9)
	barMarkerPadDp      = unit.Dp(2)
	barMarkerFallbackDp = unit.Dp(4)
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

	markerBand := gtx.Dp(markerBandDp)
	if markerBand > size.Y/4 {
		markerBand = size.Y / 4
	}
	bottom := size.Y - markerBand
	if bottom <= 0 {
		return canvas.Viewport{}, false
	}

	labelSpace := gtx.Dp(labelSpaceDp)
	if labelSpace > bottom/3 {
		labelSpace = bottom / 3
	}

	bounds := image.Rect(0, labelSpace, size.X, bottom)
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

		if label := barMarkerLabel(swap.i, view); label != "" {
			drawBarMarker(gtx, th, vp, rectCenterX(rectA), label, view.last.Kind)
		}
		if label := barMarkerLabel(swap.j, view); label != "" && swap.j != swap.i {
			drawBarMarker(gtx, th, vp, rectCenterX(rectB), label, view.last.Kind)
		}
	} else if view.hasLast {
		i, j := view.last.I, view.last.J
		if label := barMarkerLabel(i, view); label != "" {
			rect := vp.BarRectAt(float32(i), view.values[i])
			drawBarMarker(gtx, th, vp, rectCenterX(rect), label, view.last.Kind)
		}
		if label := barMarkerLabel(j, view); label != "" && j != i {
			rect := vp.BarRectAt(float32(j), view.values[j])
			drawBarMarker(gtx, th, vp, rectCenterX(rect), label, view.last.Kind)
		}
	}

	return layout.Dimensions{Size: size}
}

func rectCenterX(rect image.Rectangle) int {
	return rect.Min.X + rect.Dx()/2
}

func barMarkerLabel(index int, view barView) string {
	if !view.hasLast || index < 0 || index >= len(view.values) {
		return ""
	}
	if index != view.last.I && index != view.last.J {
		return ""
	}
	switch view.last.Kind {
	case Compare:
		return "比较"
	case Swap:
		return "交换"
	default:
		return ""
	}
}

func barMarkerColors(th *style.Theme, kind StepKind) (background, foreground color.NRGBA) {
	switch kind {
	case Compare:
		return barCompareColor, th.Palette.Text
	case Swap:
		return barSwapColor, th.Palette.PrimaryForeground
	default:
		return barColor, th.Palette.Text
	}
}

func drawBarMarker(
	gtx layout.Context,
	th *style.Theme,
	vp canvas.Viewport,
	centerX int,
	label string,
	kind StepKind,
) {
	band := gtx.Constraints.Max.Y - vp.Bounds.Max.Y
	if band <= 0 {
		return
	}

	background, foreground := barMarkerColors(th, kind)
	text := material.Label(th.Material, barMarkerSize, label)
	text.MaxLines = 1
	text.Color = foreground

	measureGtx := gtx
	measureGtx.Constraints = layout.Constraints{
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}

	macro := op.Record(gtx.Ops)
	dims := text.Layout(measureGtx)
	call := macro.Stop()

	padX := gtx.Dp(barMarkerPadDp)
	pillWidth := dims.Size.X + 2*padX
	pillHeight := dims.Size.Y + gtx.Dp(unit.Dp(2))
	pitch := vp.BarWidth + vp.Gap

	if pillWidth <= pitch && pillHeight <= band {
		x := centerX - pillWidth/2
		y := vp.Bounds.Max.Y + (band-pillHeight)/2
		pill := clip.UniformRRect(image.Rect(x, y, x+pillWidth, y+pillHeight), pillHeight/2).Push(gtx.Ops)
		paint.Fill(gtx.Ops, background)
		offset := op.Offset(image.Pt(x+padX, y+(pillHeight-dims.Size.Y)/2)).Push(gtx.Ops)
		call.Add(gtx.Ops)
		offset.Pop()
		pill.Pop()
		return
	}

	dotSize := gtx.Dp(barMarkerFallbackDp)
	if dotSize > band {
		dotSize = band
	}
	if pitch > 0 && dotSize > pitch {
		dotSize = pitch
	}
	if dotSize < 1 {
		return
	}
	x := centerX - dotSize/2
	y := vp.Bounds.Max.Y + (band-dotSize)/2
	draw.FillRect(
		gtx.Ops,
		image.Rect(x, y, x+dotSize, y+dotSize),
		background,
	)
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
