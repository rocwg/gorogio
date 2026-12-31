package main

import (
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/examples/internal/scene"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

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
	vp scene.Viewport,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	if sim == nil || !vp.Valid || size.X <= 0 || size.Y <= 0 {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	springWidth := max(float32(1.5), vp.Px(0.045))
	coilAmp := vp.Px(0.075)

	prev := vp.ToContent(sim.anchor)
	for _, body := range sim.bodies {
		cur := vp.ToContent(body.pos)
		drawSpringCoil(gtx.Ops, prev, cur, coilAmp, springWidth, pal.spring)
		prev = cur
	}

	anchor := vp.ToContent(sim.anchor)
	barHalf := vp.Px(0.28)
	draw.StrokeLine(
		gtx.Ops,
		f32.Pt(anchor.X-barHalf, anchor.Y),
		f32.Pt(anchor.X+barHalf, anchor.Y),
		max(float32(2), vp.Px(0.065)),
		pal.anchor,
	)
	draw.FillCircle(gtx.Ops, anchor, vp.Px(springAnchorRadius), pal.anchor)

	for i, body := range sim.bodies {
		center := vp.ToContent(body.pos)
		radius := vp.Px(springBodyRadius)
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
				radius+max(float32(2), vp.Px(0.05)),
				max(float32(1.5), vp.Px(0.025)),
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
