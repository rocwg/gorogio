package draw

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
)

func TestFillRect(t *testing.T) {
	var ops op.Ops
	FillRect(&ops, image.Rect(0, 0, 10, 10), color.NRGBA{R: 0xFF, A: 0xFF})
	FillRect(&ops, image.Rect(0, 0, 0, 0), color.NRGBA{})
}

func TestStrokeRect(t *testing.T) {
	var ops op.Ops
	StrokeRect(&ops, image.Rect(0, 0, 10, 10), 2, color.NRGBA{R: 0xFF, A: 0xFF})
	StrokeRect(&ops, image.Rect(0, 0, 10, 10), 0, color.NRGBA{})
	StrokeRect(&ops, image.Rect(0, 0, 10, 10), -1, color.NRGBA{})
	StrokeRect(&ops, image.Rect(0, 0, 0, 0), 2, color.NRGBA{})
	StrokeRect(&ops, image.Rect(0, 0, 10, 10), 5, color.NRGBA{})
}

func TestStrokeLine(t *testing.T) {
	var ops op.Ops
	StrokeLine(&ops, f32.Pt(0, 0), f32.Pt(10, 10), 2, color.NRGBA{R: 0xFF, A: 0xFF})
	StrokeLine(&ops, f32.Pt(5, 5), f32.Pt(5, 5), 2, color.NRGBA{})
	StrokeLine(&ops, f32.Pt(0, 0), f32.Pt(10, 10), 0, color.NRGBA{})
	StrokeLine(&ops, f32.Pt(0, 0), f32.Pt(10, 10), -1, color.NRGBA{})
}

func TestFillCircle(t *testing.T) {
	var ops op.Ops
	FillCircle(&ops, f32.Pt(20, 20), 10, color.NRGBA{R: 0xFF, A: 0xFF})
	FillCircle(&ops, f32.Pt(20, 20), 0, color.NRGBA{})
	FillCircle(&ops, f32.Pt(20, 20), -1, color.NRGBA{})
	FillCircle(&ops, f32.Pt(20, 20), 0.01, color.NRGBA{})
}

func TestStrokeCircle(t *testing.T) {
	var ops op.Ops
	StrokeCircle(&ops, f32.Pt(20, 20), 10, 2, color.NRGBA{R: 0xFF, A: 0xFF})
	StrokeCircle(&ops, f32.Pt(20, 20), 10, 0, color.NRGBA{})
	StrokeCircle(&ops, f32.Pt(20, 20), 0, 2, color.NRGBA{})
}
