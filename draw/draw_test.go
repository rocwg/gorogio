package draw

import (
	"image"
	"image/color"
	"testing"

	"gioui.org/op"
)

func TestFillRect(t *testing.T) {
	var ops op.Ops
	FillRect(&ops, image.Rect(0, 0, 10, 10), color.NRGBA{R: 0xFF, A: 0xFF})
	FillRect(&ops, image.Rect(0, 0, 0, 0), color.NRGBA{})
}
