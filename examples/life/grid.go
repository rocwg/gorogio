package main

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/style"
)

const (
	lifeGapDp         = unit.Dp(1)
	lifeHoverBorderDp = unit.Dp(2)
)

var (
	lifeEmptyColor = color.NRGBA{R: 0xEC, G: 0xEF, B: 0xF1, A: 0xFF}
	lifeAliveColor = color.NRGBA{R: 0x00, G: 0x7D, B: 0x6B, A: 0xFF}
	lifeBornColor  = color.NRGBA{R: 0xFB, G: 0x8C, B: 0x00, A: 0xFF}
	lifeDiedColor  = color.NRGBA{R: 0xEF, G: 0x9A, B: 0x9A, A: 0xFF}
	lifeHoverColor = color.NRGBA{R: 0x0D, G: 0x47, B: 0xA1, A: 0xFF}
)

type lifePalette struct {
	empty color.NRGBA
	alive color.NRGBA
	born  color.NRGBA
	died  color.NRGBA
	hover color.NRGBA
}

var (
	lightLifePalette = lifePalette{
		empty: lifeEmptyColor,
		alive: lifeAliveColor,
		born:  lifeBornColor,
		died:  lifeDiedColor,
		hover: lifeHoverColor,
	}
	darkLifePalette = lifePalette{
		empty: color.NRGBA{R: 0x1E, G: 0x26, B: 0x33, A: 0xFF},
		alive: color.NRGBA{R: 0x4D, G: 0xD0, B: 0xE1, A: 0xFF},
		born:  color.NRGBA{R: 0xFF, G: 0xD5, B: 0x4F, A: 0xFF},
		died:  color.NRGBA{R: 0x7A, G: 0x3E, B: 0x48, A: 0xFF},
		hover: color.NRGBA{R: 0x90, G: 0xCA, B: 0xF9, A: 0xFF},
	}
)

func lifePaletteFor(th *style.Theme) lifePalette {
	if th.Palette.IsDark() {
		return darkLifePalette
	}
	return lightLifePalette
}

type lifeView struct {
	cells   []bool
	born    []bool
	died    []bool
	hovered int
}

func lifeCellColorAt(index int, view lifeView, pal lifePalette) color.NRGBA {
	if !validLifeIndex(index, len(view.cells)) {
		return pal.empty
	}
	if view.cells[index] {
		if validLifeIndex(index, len(view.born)) && view.born[index] {
			return pal.born
		}
		return pal.alive
	}
	if validLifeIndex(index, len(view.died)) && view.died[index] {
		return pal.died
	}
	return pal.empty
}

func drawLife(
	gtx layout.Context,
	pal lifePalette,
	view lifeView,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	vp, ok := canvas.FitGrid(
		image.Rectangle{Max: size},
		lifeCols,
		lifeRows,
		gtx.Dp(lifeGapDp),
	)
	if !ok {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	for row := 0; row < lifeRows; row++ {
		for col := 0; col < lifeCols; col++ {
			index := row*lifeCols + col
			draw.FillRect(gtx.Ops, vp.CellRect(col, row), lifeCellColorAt(index, view, pal))
		}
	}

	if vp.ValidCell(view.hovered) {
		draw.StrokeRect(
			gtx.Ops,
			vp.CellRectAt(view.hovered),
			gtx.Dp(lifeHoverBorderDp),
			pal.hover,
		)
	}

	return layout.Dimensions{Size: size}
}
