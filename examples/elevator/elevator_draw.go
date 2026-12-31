package main

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const (
	elevatorWorldWidth  = 10.0
	elevatorWorldHeight = 7.0

	elevatorFloorSpacing = 1.0
	elevatorBottomFloorY = 6.0

	elevatorBuildingLeft   = 1.2
	elevatorBuildingRight  = 5.6
	elevatorBuildingTop    = 0.35
	elevatorBuildingBottom = 6.65

	elevatorShaftLeft         = 1.8
	elevatorShaftRight        = 3.8
	elevatorCabinCenterX      = 2.8
	elevatorCabinWidth        = 1.4
	elevatorCabinHeight       = 0.62
	elevatorCabinInset        = 0.07
	elevatorCallButtonX       = 4.72
	elevatorCallButtonRadius  = 0.25
	elevatorCallHitHalfWidth  = 0.40
	elevatorCallHitHalfHeight = 0.32
)

type vec2 struct {
	X, Y float64
}

type elevatorViewport struct {
	scale  float64
	offset vec2
	valid  bool
}

func fitElevatorViewport(size image.Point) elevatorViewport {
	if size.X <= 0 || size.Y <= 0 {
		return elevatorViewport{}
	}
	scale := math.Min(
		float64(size.X)/elevatorWorldWidth,
		float64(size.Y)/elevatorWorldHeight,
	)
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return elevatorViewport{}
	}
	return elevatorViewport{
		scale: scale,
		offset: vec2{
			X: (float64(size.X) - elevatorWorldWidth*scale) / 2,
			Y: (float64(size.Y) - elevatorWorldHeight*scale) / 2,
		},
		valid: true,
	}
}

func (vp elevatorViewport) toContent(p vec2) f32.Point {
	return f32.Pt(
		float32(p.X*vp.scale+vp.offset.X),
		float32(p.Y*vp.scale+vp.offset.Y),
	)
}

func (vp elevatorViewport) toWorld(p f32.Point) vec2 {
	if !vp.valid || vp.scale == 0 {
		return vec2{}
	}
	return vec2{
		X: (float64(p.X) - vp.offset.X) / vp.scale,
		Y: (float64(p.Y) - vp.offset.Y) / vp.scale,
	}
}

func (vp elevatorViewport) px(world float64) float32 {
	return float32(world * vp.scale)
}

func (vp elevatorViewport) rect(x0, y0, x1, y1 float64) image.Rectangle {
	a := vp.toContent(vec2{X: x0, Y: y0})
	b := vp.toContent(vec2{X: x1, Y: y1})
	return image.Rect(
		int(math.Round(float64(a.X))),
		int(math.Round(float64(a.Y))),
		int(math.Round(float64(b.X))),
		int(math.Round(float64(b.Y))),
	)
}

func elevatorFloorY(floor int) float64 {
	return elevatorBottomFloorY - float64(floor)*elevatorFloorSpacing
}

func elevatorPositionY(position float64) float64 {
	return elevatorBottomFloorY - position*elevatorFloorSpacing
}

func elevatorCallButtonPos(floor int) vec2 {
	return vec2{X: elevatorCallButtonX, Y: elevatorFloorY(floor)}
}

type elevatorPalette struct {
	frame          color.NRGBA
	shaft          color.NRGBA
	cabin          color.NRGBA
	door           color.NRGBA
	request        color.NRGBA
	hover          color.NRGBA
	callBg         color.NRGBA
	callText       color.NRGBA
	callTextActive color.NRGBA
}

var (
	lightElevatorPalette = elevatorPalette{
		frame:          color.NRGBA{R: 0x64, G: 0x74, B: 0x8B, A: 0xFF},
		shaft:          color.NRGBA{R: 0xE2, G: 0xE8, B: 0xF0, A: 0xFF},
		cabin:          color.NRGBA{R: 0x25, G: 0x63, B: 0xEB, A: 0xFF},
		door:           color.NRGBA{R: 0xBF, G: 0xDB, B: 0xFE, A: 0xFF},
		request:        color.NRGBA{R: 0xF5, G: 0x9E, B: 0x0B, A: 0xFF},
		hover:          color.NRGBA{R: 0x0E, G: 0xA5, B: 0xE9, A: 0xFF},
		callBg:         color.NRGBA{R: 0xCB, G: 0xD5, B: 0xE1, A: 0xFF},
		callText:       color.NRGBA{R: 0x0F, G: 0x17, B: 0x2A, A: 0xFF},
		callTextActive: color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF},
	}
	darkElevatorPalette = elevatorPalette{
		frame:          color.NRGBA{R: 0x94, G: 0xA3, B: 0xB8, A: 0xFF},
		shaft:          color.NRGBA{R: 0x1E, G: 0x29, B: 0x3B, A: 0xFF},
		cabin:          color.NRGBA{R: 0x60, G: 0xA5, B: 0xFA, A: 0xFF},
		door:           color.NRGBA{R: 0xBF, G: 0xDB, B: 0xFE, A: 0xFF},
		request:        color.NRGBA{R: 0xFB, G: 0xBF, B: 0x24, A: 0xFF},
		hover:          color.NRGBA{R: 0x38, G: 0xBD, B: 0xF8, A: 0xFF},
		callBg:         color.NRGBA{R: 0x33, G: 0x41, B: 0x55, A: 0xFF},
		callText:       color.NRGBA{R: 0xE2, G: 0xE8, B: 0xF0, A: 0xFF},
		callTextActive: color.NRGBA{R: 0x0F, G: 0x17, B: 0x2A, A: 0xFF},
	}
)

func elevatorPaletteFor(th *style.Theme) elevatorPalette {
	if th != nil && th.Palette.IsDark() {
		return darkElevatorPalette
	}
	return lightElevatorPalette
}

func elevatorLegendItems(pal elevatorPalette) []primitive.LegendItem {
	return []primitive.LegendItem{
		{Color: pal.cabin, Label: "轿厢"},
		{Color: pal.door, Label: "厅门"},
		{Color: pal.request, Label: "呼叫请求"},
	}
}

func drawElevator(
	gtx layout.Context,
	th *style.Theme,
	pal elevatorPalette,
	machine *elevatorMachine,
	hovered int,
	vp elevatorViewport,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	if machine == nil || !vp.valid || size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	shaftRect := vp.rect(
		elevatorShaftLeft,
		elevatorBuildingTop,
		elevatorShaftRight,
		elevatorBuildingBottom,
	)
	draw.FillRect(gtx.Ops, shaftRect, pal.shaft)

	floorLineWidth := max(float32(1), vp.px(0.03))
	for f := 0; f < elevatorFloorCount; f++ {
		if f < elevatorFloorCount-1 {
			y := elevatorFloorY(f) - elevatorFloorSpacing/2
			draw.StrokeLine(
				gtx.Ops,
				vp.toContent(vec2{X: elevatorBuildingLeft, Y: y}),
				vp.toContent(vec2{X: elevatorBuildingRight, Y: y}),
				floorLineWidth,
				pal.frame,
			)
		}
		center := vp.toContent(elevatorCallButtonPos(f))
		radius := vp.px(elevatorCallButtonRadius)
		col := pal.callBg
		textCol := pal.callText
		if machine.requests[f] {
			col = pal.request
			textCol = pal.callTextActive
		}
		draw.FillCircle(gtx.Ops, center, radius, col)
		if hovered == f {
			draw.StrokeCircle(
				gtx.Ops,
				center,
				radius+max(float32(2), vp.px(0.05)),
				max(float32(1.5), vp.px(0.03)),
				pal.hover,
			)
		}
		drawElevatorLabel(gtx, th, center, fmt.Sprintf("%dF", f+1), 10, textCol)
	}

	draw.StrokeRect(
		gtx.Ops,
		vp.rect(
			elevatorBuildingLeft,
			elevatorBuildingTop,
			elevatorBuildingRight,
			elevatorBuildingBottom,
		),
		max(1, int(math.Round(float64(vp.px(0.04))))),
		pal.frame,
	)

	cabinY := elevatorPositionY(machine.position)
	halfW := elevatorCabinWidth / 2
	halfH := elevatorCabinHeight / 2
	cabinRect := vp.rect(
		elevatorCabinCenterX-halfW,
		cabinY-halfH,
		elevatorCabinCenterX+halfW,
		cabinY+halfH,
	)
	draw.FillRect(gtx.Ops, cabinRect, pal.cabin)

	innerLeft := elevatorCabinCenterX - halfW + elevatorCabinInset
	innerRight := elevatorCabinCenterX + halfW - elevatorCabinInset
	innerTop := cabinY - halfH + elevatorCabinInset
	innerBottom := cabinY + halfH - elevatorCabinInset
	draw.FillRect(gtx.Ops, vp.rect(innerLeft, innerTop, innerRight, innerBottom), pal.shaft)

	innerWidth := innerRight - innerLeft
	gap := machine.door * innerWidth * 0.62
	doorWidth := (innerWidth - gap) / 2
	if doorWidth > 0.001 {
		draw.FillRect(
			gtx.Ops,
			vp.rect(innerLeft, innerTop, innerLeft+doorWidth, innerBottom),
			pal.door,
		)
		draw.FillRect(
			gtx.Ops,
			vp.rect(innerRight-doorWidth, innerTop, innerRight, innerBottom),
			pal.door,
		)
	}

	draw.StrokeRect(
		gtx.Ops,
		cabinRect,
		max(1, int(math.Round(float64(vp.px(0.035))))),
		pal.frame,
	)

	return layout.Dimensions{Size: size}
}

func drawElevatorLabel(
	gtx layout.Context,
	th *style.Theme,
	center f32.Point,
	text string,
	size unit.Sp,
	col color.NRGBA,
) {
	if th == nil {
		return
	}
	label := material.Label(th.Material, size, text)
	label.Color = col
	label.MaxLines = 1

	measureGtx := gtx
	measureGtx.Constraints = layout.Constraints{
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}
	macro := op.Record(gtx.Ops)
	dims := label.Layout(measureGtx)
	call := macro.Stop()

	x := int(math.Round(float64(center.X))) - dims.Size.X/2
	y := int(math.Round(float64(center.Y))) - dims.Size.Y/2
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
