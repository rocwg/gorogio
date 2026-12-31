package main

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

type springViewport struct {
	scale  float64
	offset vec2
	valid  bool
}

func fitSpringViewport(size image.Point) springViewport {
	if size.X <= 0 || size.Y <= 0 {
		return springViewport{}
	}
	scale := math.Min(
		float64(size.X)/springWorldWidth,
		float64(size.Y)/springWorldHeight,
	)
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return springViewport{}
	}
	return springViewport{
		scale: scale,
		offset: vec2{
			X: (float64(size.X) - springWorldWidth*scale) / 2,
			Y: (float64(size.Y) - springWorldHeight*scale) / 2,
		},
		valid: true,
	}
}

func (vp springViewport) toContent(p vec2) f32.Point {
	return f32.Pt(
		float32(p.X*vp.scale+vp.offset.X),
		float32(p.Y*vp.scale+vp.offset.Y),
	)
}

func (vp springViewport) toWorld(p f32.Point) vec2 {
	if !vp.valid || vp.scale == 0 {
		return vec2{}
	}
	return vec2{
		X: (float64(p.X) - vp.offset.X) / vp.scale,
		Y: (float64(p.Y) - vp.offset.Y) / vp.scale,
	}
}

func (vp springViewport) px(world float64) float32 {
	return float32(world * vp.scale)
}

type springPalette struct {
	spring color.NRGBA
	mass   color.NRGBA
	hover  color.NRGBA
	anchor color.NRGBA
}

var (
	lightSpringPalette = springPalette{
		spring: color.NRGBA{R: 0x64, G: 0x74, B: 0x8B, A: 0xFF},
		mass:   color.NRGBA{R: 0x25, G: 0x63, B: 0xEB, A: 0xFF},
		hover:  color.NRGBA{R: 0xF5, G: 0x9E, B: 0x0B, A: 0xFF},
		anchor: color.NRGBA{R: 0x0F, G: 0x17, B: 0x2A, A: 0xFF},
	}
	darkSpringPalette = springPalette{
		spring: color.NRGBA{R: 0x94, G: 0xA3, B: 0xB8, A: 0xFF},
		mass:   color.NRGBA{R: 0x60, G: 0xA5, B: 0xFA, A: 0xFF},
		hover:  color.NRGBA{R: 0xFB, G: 0xBF, B: 0x24, A: 0xFF},
		anchor: color.NRGBA{R: 0xE2, G: 0xE8, B: 0xF0, A: 0xFF},
	}
)

func springPaletteFor(th *style.Theme) springPalette {
	if th != nil && th.Palette.IsDark() {
		return darkSpringPalette
	}
	return lightSpringPalette
}

func springLegendItems(pal springPalette) []primitive.LegendItem {
	return []primitive.LegendItem{
		{Color: pal.spring, Label: "弹簧"},
		{Color: pal.mass, Label: "质点"},
		{Color: pal.anchor, Label: "固定端"},
	}
}

func drawSpringChain(
	gtx layout.Context,
	pal springPalette,
	sim *springSimulation,
	hovered, dragging int,
	vp springViewport,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	if sim == nil || !vp.valid || size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	springWidth := max(float32(1.5), vp.px(0.045))
	coilAmp := vp.px(0.075)

	prev := vp.toContent(sim.anchor)
	for _, body := range sim.bodies {
		cur := vp.toContent(body.pos)
		drawSpringCoil(gtx.Ops, prev, cur, coilAmp, springWidth, pal.spring)
		prev = cur
	}

	anchor := vp.toContent(sim.anchor)
	barHalf := vp.px(0.28)
	draw.StrokeLine(
		gtx.Ops,
		f32.Pt(anchor.X-barHalf, anchor.Y),
		f32.Pt(anchor.X+barHalf, anchor.Y),
		max(float32(2), vp.px(0.065)),
		pal.anchor,
	)
	draw.FillCircle(gtx.Ops, anchor, vp.px(springAnchorRadius), pal.anchor)

	for i, body := range sim.bodies {
		center := vp.toContent(body.pos)
		radius := vp.px(springBodyRadius)
		active := i == hovered || i == dragging
		col := pal.mass
		if active {
			col = pal.hover
		}
		draw.FillCircle(gtx.Ops, center, radius, col)
		if active {
			draw.StrokeCircle(
				gtx.Ops,
				center,
				radius+max(float32(2), vp.px(0.05)),
				max(float32(1.5), vp.px(0.025)),
				pal.hover,
			)
		}
	}

	return layout.Dimensions{Size: size}
}

func drawSpringCoil(
	ops *op.Ops,
	from, to f32.Point,
	amplitude, width float32,
	col color.NRGBA,
) {
	if width <= 0 {
		return
	}
	delta := to.Sub(from)
	length := math.Hypot(float64(delta.X), float64(delta.Y))
	if length < 1e-3 || amplitude <= 0 {
		draw.StrokeLine(ops, from, to, width, col)
		return
	}

	const segments = 14
	dir := f32.Pt(float32(float64(delta.X)/length), float32(float64(delta.Y)/length))
	normal := f32.Pt(-dir.Y, dir.X)

	var path clip.Path
	path.Begin(ops)
	path.MoveTo(from)
	for i := 1; i < segments; i++ {
		t := float32(i) / segments
		point := from.Add(delta.Mul(t))
		side := float32(1)
		if i%2 == 0 {
			side = -1
		}
		path.LineTo(point.Add(normal.Mul(amplitude * side)))
	}
	path.LineTo(to)
	paint.FillShape(ops, col, clip.Stroke{
		Path:  path.End(),
		Width: width,
	}.Op())
}
