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

func fitLifeTestViewport(gtx layout.Context, cols, rows int) (canvas.GridViewport, bool) {
	return canvas.FitGrid(
		image.Rectangle{Max: gtx.Constraints.Max},
		cols,
		rows,
		gtx.Dp(lifeGapDp),
	)
}

func TestFitLifeViewportCenteredAndScaled(t *testing.T) {
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	vp, ok := fitLifeTestViewport(gtx, lifeCols, lifeRows)
	if !ok {
		t.Fatal("viewport should be valid")
	}
	if vp.Cols != lifeCols || vp.Rows != lifeRows || vp.CellSize <= 0 || vp.Gap < 0 {
		t.Fatalf("viewport = %+v", vp)
	}
	wantWidth := vp.CellSize*vp.Cols + vp.Gap*(vp.Cols-1)
	wantHeight := vp.CellSize*vp.Rows + vp.Gap*(vp.Rows-1)
	if vp.Bounds.Dx() != wantWidth || vp.Bounds.Dy() != wantHeight {
		t.Fatalf("bounds = %v, want %dx%d", vp.Bounds, wantWidth, wantHeight)
	}
	if vp.Bounds.Min.X < 0 || vp.Bounds.Min.Y < 0 ||
		vp.Bounds.Max.X > 800 || vp.Bounds.Max.Y > 600 {
		t.Fatalf("bounds outside canvas: %v", vp.Bounds)
	}
	if absInt((vp.Bounds.Min.X+vp.Bounds.Max.X)-800) > 1 ||
		absInt((vp.Bounds.Min.Y+vp.Bounds.Max.Y)-600) > 1 {
		t.Fatalf("grid not centered: %v", vp.Bounds)
	}

	if _, ok := fitLifeTestViewport(layout.Context{}, lifeCols, lifeRows); ok {
		t.Fatal("zero canvas should be invalid")
	}
	if _, ok := fitLifeTestViewport(gtx, 0, lifeRows); ok {
		t.Fatal("zero cols should be invalid")
	}
	if _, ok := fitLifeTestViewport(gtx, lifeCols, 0); ok {
		t.Fatal("zero rows should be invalid")
	}
	tiny := layout.Context{
		Constraints: layout.Exact(image.Pt(20, 20)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	if _, ok := fitLifeTestViewport(tiny, lifeCols, lifeRows); ok {
		t.Fatal("tiny canvas should be invalid")
	}

	scaledGtx := layout.Context{
		Constraints: layout.Exact(image.Pt(1600, 1200)),
		Metric:      unit.Metric{PxPerDp: 2, PxPerSp: 2},
		Ops:         new(op.Ops),
	}
	scaled, ok := fitLifeTestViewport(scaledGtx, lifeCols, lifeRows)
	if !ok || scaled.CellSize <= vp.CellSize {
		t.Fatalf("scaled viewport = %+v, want larger cell than %d", scaled, vp.CellSize)
	}
}

func TestLifeViewportHitTestAndGaps(t *testing.T) {
	for _, tc := range []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(500, 320), scale: 1},
	} {
		gtx := layout.Context{
			Constraints: layout.Exact(tc.size),
			Metric:      unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			Ops:         new(op.Ops),
		}
		vp, ok := fitLifeTestViewport(gtx, lifeCols, lifeRows)
		if !ok {
			t.Fatalf("size %v scale %v: viewport invalid", tc.size, tc.scale)
		}

		for _, index := range []int{0, 7, 43, lifeCols*14 + 20, lifeCols*lifeRows - 1} {
			rect := vp.CellRectAt(index)
			center := image.Pt((rect.Min.X+rect.Max.X)/2, (rect.Min.Y+rect.Max.Y)/2)
			if got := vp.HitTest(center); got != index {
				t.Fatalf("size %v scale %v: hit center of %d = %d", tc.size, tc.scale, index, got)
			}
		}

		rect := vp.CellRect(2, 3)
		if vp.Gap > 0 {
			gapPoint := image.Pt(rect.Max.X, (rect.Min.Y+rect.Max.Y)/2)
			if got := vp.HitTest(gapPoint); got != canvas.NoCell {
				t.Fatalf("size %v scale %v: gap point hit = %d, want NoCell", tc.size, tc.scale, got)
			}
		}
		if got := vp.HitTest(image.Pt(0, 0)); got != canvas.NoCell {
			t.Fatalf("size %v scale %v: outside canvas hit = %d, want NoCell", tc.size, tc.scale, got)
		}
	}

	if got := (canvas.GridViewport{}).HitTest(image.Pt(0, 0)); got != canvas.NoCell {
		t.Fatalf("invalid viewport hit = %d, want NoCell", got)
	}
}

func TestLifeCellColorAt(t *testing.T) {
	view := lifeView{
		cells: []bool{false, true, true, false},
		born:  []bool{false, true, false, true},
		died:  []bool{false, false, true, true},
	}
	cases := []struct {
		index int
		want  color.NRGBA
	}{
		{index: 0, want: lightLifePalette.empty},
		{index: 1, want: lightLifePalette.born},
		{index: 2, want: lightLifePalette.alive},
		{index: 3, want: lightLifePalette.died},
		{index: 99, want: lightLifePalette.empty},
		{index: -1, want: lightLifePalette.empty},
	}
	for _, tc := range cases {
		if got := lifeCellColorAt(tc.index, view, lightLifePalette); got != tc.want {
			t.Fatalf("lifeCellColorAt(%d) = %v, want %v", tc.index, got, tc.want)
		}
	}
}

func TestLifePaletteFollowsTheme(t *testing.T) {
	th := style.NewTheme()
	if got := lifePaletteFor(th); got != lightLifePalette {
		t.Fatalf("light life palette = %+v, want lightLifePalette", got)
	}
	th.SetPalette(style.DarkPalette())
	if got := lifePaletteFor(th); got != darkLifePalette {
		t.Fatalf("dark life palette = %+v, want darkLifePalette", got)
	}
	if darkLifePalette == lightLifePalette {
		t.Fatal("dark life palette should differ from light palette")
	}
}

func TestLifeLegendItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  lifePalette
	}{
		{name: "light", pal: lightLifePalette},
		{name: "dark", pal: darkLifePalette},
	} {
		items := lifeLegendItems(tc.pal)
		want := []struct {
			label string
			col   color.NRGBA
		}{
			{label: "存活", col: tc.pal.alive},
			{label: "新生", col: tc.pal.born},
			{label: "消散", col: tc.pal.died},
			{label: "死亡", col: tc.pal.empty},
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

func TestDrawLifeRenders(t *testing.T) {
	board := defaultLifeBoard()
	steps := LifeSteps(board)
	state := replayLife(board, steps, 1)
	for _, pal := range []struct {
		name string
		pal  lifePalette
	}{
		{name: "light", pal: lightLifePalette},
		{name: "dark", pal: darkLifePalette},
	} {
		for _, scale := range []float32{1, 2} {
			th := style.NewTheme()
			if pal.name == "dark" {
				th.SetPalette(style.DarkPalette())
			}
			gtx := layout.Context{
				Constraints: layout.Exact(image.Pt(int(800*scale), int(600*scale))),
				Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
				Now:         time.Unix(100, 0),
				Ops:         new(op.Ops),
			}
			view := lifeView{
				cells:   state.cells,
				born:    state.born,
				died:    state.died,
				hovered: 5,
			}
			dims := drawLife(gtx, pal.pal, view, canvas.NewCamera())
			if dims.Size != gtx.Constraints.Max {
				t.Fatalf("%s scale %v: dims = %v, want %v", pal.name, scale, dims.Size, gtx.Constraints.Max)
			}
		}
	}

	gtx := layout.Context{Ops: new(op.Ops)}
	if dims := drawLife(gtx, lightLifePalette, lifeView{}, canvas.NewCamera()); dims.Size != (image.Point{}) {
		t.Fatalf("empty constraints dims = %v, want zero", dims.Size)
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}
