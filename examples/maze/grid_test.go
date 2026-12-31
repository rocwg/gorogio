package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/style"
)

func TestDefaultMazeLayout(t *testing.T) {
	if len(initialMaze) != mazeRows {
		t.Fatalf("rows = %d, want %d", len(initialMaze), mazeRows)
	}
	for row, line := range initialMaze {
		if len(line) != mazeCols {
			t.Fatalf("row %d length = %d, want %d", row, len(line), mazeCols)
		}
	}

	walls, start, end := defaultMaze()
	if len(walls) != mazeCols*mazeRows {
		t.Fatalf("len(walls) = %d, want %d", len(walls), mazeCols*mazeRows)
	}
	if start != 1*mazeCols+1 {
		t.Fatalf("start = %d, want (1,1) index %d", start, 1*mazeCols+1)
	}
	if end != 8*mazeCols+13 {
		t.Fatalf("end = %d, want (13,8) index %d", end, 8*mazeCols+13)
	}
	if walls[start] || walls[end] {
		t.Fatal("start and end must not be walls")
	}
}

func fitMazeTestViewport(gtx layout.Context, cols, rows int) (canvas.GridViewport, bool) {
	return canvas.FitGrid(
		image.Rectangle{Max: gtx.Constraints.Max},
		cols,
		rows,
		gtx.Dp(mazeGapDp),
	)
}

func TestFitGridViewportCenteredAndSquare(t *testing.T) {
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	vp, ok := fitMazeTestViewport(gtx, mazeCols, mazeRows)
	if !ok {
		t.Fatal("viewport should be valid")
	}
	if vp.CellSize <= 0 || vp.Gap != 2 || vp.Cols != mazeCols || vp.Rows != mazeRows {
		t.Fatalf("viewport = %+v", vp)
	}

	rect := vp.CellRect(0, 0)
	if rect.Dx() != vp.CellSize || rect.Dy() != vp.CellSize {
		t.Fatalf("cell rect = %v, want square %d", rect, vp.CellSize)
	}
	if left, right := vp.Bounds.Min.X, 800-vp.Bounds.Max.X; left-right > 1 || right-left > 1 {
		t.Fatalf("horizontal margins = %d/%d, want centered", left, right)
	}
	if top, bottom := vp.Bounds.Min.Y, 600-vp.Bounds.Max.Y; top-bottom > 1 || bottom-top > 1 {
		t.Fatalf("vertical margins = %d/%d, want centered", top, bottom)
	}
	if !vp.Bounds.In(image.Rect(0, 0, 800, 600)) {
		t.Fatalf("bounds %v exceed canvas", vp.Bounds)
	}

	if _, ok := fitMazeTestViewport(layout.Context{}, mazeCols, mazeRows); ok {
		t.Fatal("zero size viewport should be invalid")
	}
	gtx.Constraints = layout.Exact(image.Pt(10, 10))
	if _, ok := fitMazeTestViewport(gtx, mazeCols, mazeRows); ok {
		t.Fatal("tiny canvas should be invalid for 15x10 grid")
	}
}

func TestGridViewportHitTest(t *testing.T) {
	for _, tc := range []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(560, 320), scale: 1},
	} {
		gtx := layout.Context{
			Constraints: layout.Exact(tc.size),
			Metric:      unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			Ops:         new(op.Ops),
		}
		vp, ok := fitMazeTestViewport(gtx, mazeCols, mazeRows)
		if !ok {
			t.Fatalf("size %v scale %v: viewport invalid", tc.size, tc.scale)
		}

		for _, index := range []int{0, 16, 77, 133, mazeCols*mazeRows - 1} {
			rect := vp.CellRectAt(index)
			center := image.Pt((rect.Min.X+rect.Max.X)/2, (rect.Min.Y+rect.Max.Y)/2)
			if got := vp.HitTest(center); got != index {
				t.Fatalf("size %v scale %v: hit center of %d = %d", tc.size, tc.scale, index, got)
			}
		}

		if got := vp.HitTest(image.Pt(0, 0)); got != canvas.NoCell {
			t.Fatalf("size %v scale %v: hit outside grid = %d, want NoCell", tc.size, tc.scale, got)
		}

		if vp.Gap > 0 {
			rect := vp.CellRect(1, 1)
			gapPoint := image.Pt(rect.Max.X, (rect.Min.Y+rect.Max.Y)/2)
			if got := vp.HitTest(gapPoint); got != canvas.NoCell {
				t.Fatalf("size %v scale %v: hit gap = %d, want NoCell", tc.size, tc.scale, got)
			}
		}
	}
}

func TestCellColorAtPriority(t *testing.T) {
	view := mazeView{
		walls:    make([]bool, 10),
		visited:  make([]bool, 10),
		frontier: make([]bool, 10),
		path:     make([]bool, 10),
		start:    0,
		end:      1,
		hovered:  canvas.NoCell,
	}
	view.walls[4] = true
	view.visited[4] = true
	view.visited[2] = true
	view.frontier[2] = true
	view.frontier[3] = true
	view.path[2] = true
	view.path[3] = true

	cases := []struct {
		index int
		want  interface {
			RGBA() (uint32, uint32, uint32, uint32)
		}
	}{
		{index: 0, want: mazeStartColor},
		{index: 1, want: mazeEndColor},
		{index: 4, want: mazeWallColor},
		{index: 2, want: mazePathColor},
		{index: 3, want: mazePathColor},
		{index: 5, want: mazeEmptyColor},
	}
	for _, tc := range cases {
		r, g, b, a := cellColorAt(tc.index, view, lightMazePalette).RGBA()
		wr, wg, wb, wa := tc.want.RGBA()
		if r != wr || g != wg || b != wb || a != wa {
			t.Fatalf("cellColorAt(%d) = (%d,%d,%d,%d), want (%d,%d,%d,%d)", tc.index, r, g, b, a, wr, wg, wb, wa)
		}
	}

	view.path = make([]bool, 10)
	view.visited = make([]bool, 10)
	view.frontier[3] = true
	if cellColorAt(3, view, lightMazePalette) != mazeFrontierColor {
		t.Fatal("frontier cell color mismatch")
	}
	view.frontier[3] = false
	view.visited[3] = true
	if cellColorAt(3, view, lightMazePalette) != mazeVisitedColor {
		t.Fatal("visited cell color mismatch")
	}
}

func TestMazePaletteFollowsTheme(t *testing.T) {
	th := style.NewTheme()
	if got := mazePaletteFor(th); got != lightMazePalette {
		t.Fatalf("light maze palette = %+v, want lightMazePalette", got)
	}

	th.SetPalette(style.DarkPalette())
	if got := mazePaletteFor(th); got != darkMazePalette {
		t.Fatalf("dark maze palette = %+v, want darkMazePalette", got)
	}
	if darkMazePalette == lightMazePalette {
		t.Fatal("dark maze palette should differ from light palette")
	}

	view := mazeView{
		start: 0,
		end:   1,
	}
	if got := cellColorAt(0, view, darkMazePalette); got != darkMazePalette.start {
		t.Fatalf("dark start color = %v, want %v", got, darkMazePalette.start)
	}
	if got := cellColorAt(2, view, darkMazePalette); got != darkMazePalette.empty {
		t.Fatalf("dark empty color = %v, want %v", got, darkMazePalette.empty)
	}
}

func TestMazeLegendItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  mazePalette
	}{
		{name: "light", pal: lightMazePalette},
		{name: "dark", pal: darkMazePalette},
	} {
		items := mazeLegendItems(tc.pal)
		want := []struct {
			label string
			col   color.NRGBA
		}{
			{label: "起点", col: tc.pal.start},
			{label: "终点", col: tc.pal.end},
			{label: "墙壁", col: tc.pal.wall},
			{label: "边界", col: tc.pal.frontier},
			{label: "已访问", col: tc.pal.visited},
			{label: "路径", col: tc.pal.path},
			{label: "空地", col: tc.pal.empty},
		}
		if len(items) != len(want) {
			t.Fatalf("%s legend items = %d, want %d", tc.name, len(items), len(want))
		}
		for i, wantItem := range want {
			if items[i].Label != wantItem.label || items[i].Color != wantItem.col {
				t.Fatalf("%s legend[%d] = %q/%v, want %q/%v", tc.name, i, items[i].Label, items[i].Color, wantItem.label, wantItem.col)
			}
		}
	}
}

func TestDrawMazeRenders(t *testing.T) {
	for _, pal := range []struct {
		name string
		pal  mazePalette
	}{
		{name: "light", pal: lightMazePalette},
		{name: "dark", pal: darkMazePalette},
	} {
		for _, scale := range []float32{1, 2} {
			gtx := layout.Context{
				Constraints: layout.Exact(image.Pt(int(800*scale), int(600*scale))),
				Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
				Ops:         new(op.Ops),
			}
			view := mazeView{
				walls:    make([]bool, mazeCols*mazeRows),
				visited:  make([]bool, mazeCols*mazeRows),
				frontier: make([]bool, mazeCols*mazeRows),
				path:     make([]bool, mazeCols*mazeRows),
				start:    0,
				end:      mazeCols*mazeRows - 1,
				hovered:  5,
				pulse: &pulseAnimation{
					start:    time.Unix(100, 0),
					duration: basePulseDuration,
					index:    5,
				},
			}
			dims := drawMaze(gtx, pal.pal, view, canvas.NewCamera())
			if dims.Size != gtx.Constraints.Max {
				t.Fatalf("%s scale %v: dims = %v, want %v", pal.name, scale, dims.Size, gtx.Constraints.Max)
			}
		}
	}
}
