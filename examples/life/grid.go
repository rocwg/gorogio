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

type lifeViewport struct {
	Bounds   image.Rectangle
	CellSize int
	Gap      int
	Cols     int
	Rows     int
}

func fitLifeViewport(gtx layout.Context, cols, rows int) (lifeViewport, bool) {
	if cols <= 0 || rows <= 0 {
		return lifeViewport{}, false
	}
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return lifeViewport{}, false
	}

	gap := gtx.Dp(lifeGapDp)
	cell := min(
		(size.X-gap*(cols-1))/cols,
		(size.Y-gap*(rows-1))/rows,
	)
	if cell < 1 {
		gap = 0
		cell = min(size.X/cols, size.Y/rows)
	}
	if cell < 1 {
		return lifeViewport{}, false
	}

	width := cell*cols + gap*(cols-1)
	height := cell*rows + gap*(rows-1)
	minX := (size.X - width) / 2
	minY := (size.Y - height) / 2

	return lifeViewport{
		Bounds:   image.Rect(minX, minY, minX+width, minY+height),
		CellSize: cell,
		Gap:      gap,
		Cols:     cols,
		Rows:     rows,
	}, true
}

func (vp lifeViewport) valid() bool {
	return vp.Cols > 0 && vp.Rows > 0 && vp.CellSize > 0
}

func (vp lifeViewport) validCell(index int) bool {
	return index >= 0 && index < vp.Cols*vp.Rows
}

func (vp lifeViewport) CellRect(col, row int) image.Rectangle {
	x := vp.Bounds.Min.X + col*(vp.CellSize+vp.Gap)
	y := vp.Bounds.Min.Y + row*(vp.CellSize+vp.Gap)
	return image.Rect(x, y, x+vp.CellSize, y+vp.CellSize)
}

func (vp lifeViewport) CellRectAt(index int) image.Rectangle {
	return vp.CellRect(index%vp.Cols, index/vp.Cols)
}

func (vp lifeViewport) HitTest(p image.Point) int {
	if !vp.valid() || !p.In(vp.Bounds) {
		return noCell
	}

	stride := vp.CellSize + vp.Gap
	dx := p.X - vp.Bounds.Min.X
	dy := p.Y - vp.Bounds.Min.Y
	col := dx / stride
	row := dy / stride
	if col < 0 || col >= vp.Cols || row < 0 || row >= vp.Rows {
		return noCell
	}
	if dx-col*stride >= vp.CellSize || dy-row*stride >= vp.CellSize {
		return noCell
	}

	return row*vp.Cols + col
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
	vp, ok := fitLifeViewport(gtx, lifeCols, lifeRows)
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

	if vp.validCell(view.hovered) {
		drawFrame(
			gtx.Ops,
			vp.CellRectAt(view.hovered),
			gtx.Dp(lifeHoverBorderDp),
			pal.hover,
		)
	}

	return layout.Dimensions{Size: size}
}

func drawFrame(
	ops *op.Ops,
	rect image.Rectangle,
	thickness int,
	col color.NRGBA,
) {
	if thickness <= 0 || rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	if thickness*2 >= rect.Dx() || thickness*2 >= rect.Dy() {
		draw.FillRect(ops, rect, col)
		return
	}

	draw.FillRect(ops, image.Rect(rect.Min.X, rect.Min.Y, rect.Max.X, rect.Min.Y+thickness), col)
	draw.FillRect(ops, image.Rect(rect.Min.X, rect.Max.Y-thickness, rect.Max.X, rect.Max.Y), col)
	draw.FillRect(ops, image.Rect(rect.Min.X, rect.Min.Y+thickness, rect.Min.X+thickness, rect.Max.Y-thickness), col)
	draw.FillRect(ops, image.Rect(rect.Max.X-thickness, rect.Min.Y+thickness, rect.Max.X, rect.Max.Y-thickness), col)
}
