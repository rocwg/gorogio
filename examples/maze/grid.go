package main

import (
	"image"
	"image/color"
	"math"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/style"
)

const (
	mazeCols = 15
	mazeRows = 10
	noCell   = -1

	mazeGapDp         = unit.Dp(2)
	mazeHoverBorderDp = unit.Dp(2)
	mazePulseWidthDp  = unit.Dp(3)
)

var initialMaze = []string{
	"###############",
	"#S............#",
	"#.#####.#####.#",
	"#.#...#...#...#",
	"#.#.#.#.#.#.#.#",
	"#...#...#...#.#",
	"#.#####.#####.#",
	"#.............#",
	"#.###########E#",
	"###############",
}

var (
	mazeWallColor     = color.NRGBA{R: 0x37, G: 0x47, B: 0x4F, A: 0xFF}
	mazeEmptyColor    = color.NRGBA{R: 0xEC, G: 0xEF, B: 0xF1, A: 0xFF}
	mazeFrontierColor = color.NRGBA{R: 0xFF, G: 0xB3, B: 0x00, A: 0xFF}
	mazeVisitedColor  = color.NRGBA{R: 0x90, G: 0xCA, B: 0xF9, A: 0xFF}
	mazePathColor     = color.NRGBA{R: 0x4C, G: 0xAF, B: 0x50, A: 0xFF}
	mazeStartColor    = color.NRGBA{R: 0x00, G: 0x89, B: 0x7B, A: 0xFF}
	mazeEndColor      = color.NRGBA{R: 0xE5, G: 0x39, B: 0x35, A: 0xFF}
	mazeHoverColor    = color.NRGBA{R: 0x0D, G: 0x47, B: 0xA1, A: 0xFF}
	mazePulseColor    = color.NRGBA{R: 0xFF, G: 0x70, B: 0x43, A: 0xFF}
)

type mazePalette struct {
	wall     color.NRGBA
	empty    color.NRGBA
	frontier color.NRGBA
	visited  color.NRGBA
	path     color.NRGBA
	start    color.NRGBA
	end      color.NRGBA
	hover    color.NRGBA
	pulse    color.NRGBA
}

var (
	lightMazePalette = mazePalette{
		wall:     mazeWallColor,
		empty:    mazeEmptyColor,
		frontier: mazeFrontierColor,
		visited:  mazeVisitedColor,
		path:     mazePathColor,
		start:    mazeStartColor,
		end:      mazeEndColor,
		hover:    mazeHoverColor,
		pulse:    mazePulseColor,
	}
	darkMazePalette = mazePalette{
		wall:     color.NRGBA{R: 0x54, G: 0x6E, B: 0x7A, A: 0xFF},
		empty:    color.NRGBA{R: 0x1E, G: 0x26, B: 0x33, A: 0xFF},
		frontier: color.NRGBA{R: 0xFF, G: 0xB7, B: 0x4D, A: 0xFF},
		visited:  color.NRGBA{R: 0x4F, G: 0xC3, B: 0xF7, A: 0xFF},
		path:     color.NRGBA{R: 0x66, G: 0xBB, B: 0x6A, A: 0xFF},
		start:    color.NRGBA{R: 0x26, G: 0xA6, B: 0x9A, A: 0xFF},
		end:      color.NRGBA{R: 0xEF, G: 0x53, B: 0x50, A: 0xFF},
		hover:    color.NRGBA{R: 0x90, G: 0xCA, B: 0xF9, A: 0xFF},
		pulse:    color.NRGBA{R: 0xFF, G: 0x8A, B: 0x65, A: 0xFF},
	}
)

func mazePaletteFor(th *style.Theme) mazePalette {
	if th.Palette.IsDark() {
		return darkMazePalette
	}
	return lightMazePalette
}

type mazeView struct {
	walls    []bool
	visited  []bool
	frontier []bool
	path     []bool
	start    int
	end      int
	hovered  int
	pulse    *pulseAnimation
}

// defaultMaze 解析内置迷宫布局，返回墙体和起点、终点下标。
func defaultMaze() (walls []bool, start, end int) {
	start, end = noCell, noCell
	walls = make([]bool, mazeCols*mazeRows)

	for row, line := range initialMaze {
		for col := 0; col < len(line) && col < mazeCols; col++ {
			index := row*mazeCols + col
			switch line[col] {
			case '#':
				walls[index] = true
			case 'S':
				start = index
			case 'E':
				end = index
			}
		}
	}

	return walls, start, end
}

type gridViewport struct {
	Bounds   image.Rectangle
	CellSize int
	Gap      int
	Cols     int
	Rows     int
}

func fitGridViewport(gtx layout.Context, cols, rows int) (gridViewport, bool) {
	if cols <= 0 || rows <= 0 {
		return gridViewport{}, false
	}
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return gridViewport{}, false
	}

	gap := gtx.Dp(mazeGapDp)
	cell := min(
		(size.X-gap*(cols-1))/cols,
		(size.Y-gap*(rows-1))/rows,
	)
	if cell < 1 {
		gap = 0
		cell = min(size.X/cols, size.Y/rows)
	}
	if cell < 1 {
		return gridViewport{}, false
	}

	width := cell*cols + gap*(cols-1)
	height := cell*rows + gap*(rows-1)
	minX := (size.X - width) / 2
	minY := (size.Y - height) / 2

	return gridViewport{
		Bounds:   image.Rect(minX, minY, minX+width, minY+height),
		CellSize: cell,
		Gap:      gap,
		Cols:     cols,
		Rows:     rows,
	}, true
}

func (vp gridViewport) valid() bool {
	return vp.Cols > 0 && vp.Rows > 0 && vp.CellSize > 0
}

func (vp gridViewport) validCell(index int) bool {
	return index >= 0 && index < vp.Cols*vp.Rows
}

func (vp gridViewport) CellRect(col, row int) image.Rectangle {
	x := vp.Bounds.Min.X + col*(vp.CellSize+vp.Gap)
	y := vp.Bounds.Min.Y + row*(vp.CellSize+vp.Gap)
	return image.Rect(x, y, x+vp.CellSize, y+vp.CellSize)
}

func (vp gridViewport) CellRectAt(index int) image.Rectangle {
	return vp.CellRect(index%vp.Cols, index/vp.Cols)
}

func (vp gridViewport) HitTest(p image.Point) int {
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

func cellColorAt(index int, view mazeView, pal mazePalette) color.NRGBA {
	switch {
	case index == view.start:
		return pal.start
	case index == view.end:
		return pal.end
	case index >= 0 && index < len(view.walls) && view.walls[index]:
		return pal.wall
	case index >= 0 && index < len(view.path) && view.path[index]:
		return pal.path
	case index >= 0 && index < len(view.visited) && view.visited[index]:
		return pal.visited
	case index >= 0 && index < len(view.frontier) && view.frontier[index]:
		return pal.frontier
	default:
		return pal.empty
	}
}

func drawMaze(
	gtx layout.Context,
	pal mazePalette,
	view mazeView,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	vp, ok := fitGridViewport(gtx, mazeCols, mazeRows)
	if !ok {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	for row := 0; row < mazeRows; row++ {
		for col := 0; col < mazeCols; col++ {
			index := row*mazeCols + col
			draw.FillRect(gtx.Ops, vp.CellRect(col, row), cellColorAt(index, view, pal))
		}
	}

	if vp.validCell(view.hovered) {
		drawFrame(
			gtx.Ops,
			vp.CellRectAt(view.hovered),
			gtx.Dp(mazeHoverBorderDp),
			pal.hover,
		)
	}

	if view.pulse != nil && vp.validCell(view.pulse.index) {
		raw := anim.Progress(gtx.Now, view.pulse.start, view.pulse.duration)
		if raw < 1 {
			t := anim.EaseInOutCubic(raw)
			thickness := int(math.Round(float64(gtx.Dp(mazePulseWidthDp)) * (1 - t)))
			if thickness > 0 {
				drawFrame(
					gtx.Ops,
					vp.CellRectAt(view.pulse.index),
					thickness,
					pal.pulse,
				)
			}
		}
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
