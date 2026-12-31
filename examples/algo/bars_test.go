package main

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/style"
)

func TestDrawBarsAdaptsToSizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	values := []int{5, 1, 4, 2, 3}
	sorted := make([]bool, len(values))
	sorted[4] = true

	for _, scale := range []float32{1, 2} {
		size := image.Pt(int(300*scale), int(200*scale))
		gtx := layout.Context{
			Constraints: layout.Exact(size),
			Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
			Ops:         new(op.Ops),
		}
		dims := drawBars(
			gtx,
			th,
			barView{
				values:   values,
				sorted:   sorted,
				last:     Step{Kind: Compare, I: 0, J: 1},
				hasLast:  true,
				hovered:  canvas.NoBar,
				selected: canvas.NoBar,
			},
			canvas.NewCamera(),
		)
		if dims.Size != size {
			t.Fatalf("scale %v: size = %v, want %v", scale, dims.Size, size)
		}
	}
}

func TestFitBarsViewportReservesMarkerBand(t *testing.T) {
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(300, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
	}
	values := []int{5, 1, 4, 2, 3}
	vp, ok := fitBarsViewport(gtx, values)
	if !ok {
		t.Fatal("viewport should be valid")
	}
	if want := 200 - gtx.Dp(markerBandDp); vp.Bounds.Max.Y != want {
		t.Fatalf("viewport bottom = %d, want %d", vp.Bounds.Max.Y, want)
	}
	if vp.Bounds.Dy() <= 0 {
		t.Fatalf("viewport height = %d, want positive", vp.Bounds.Dy())
	}
}

func TestBarMarkerLabel(t *testing.T) {
	view := barView{
		values:  []int{3, 1, 2},
		hasLast: true,
		last:    Step{Kind: Compare, I: 0, J: 2},
	}
	if got := barMarkerLabel(0, view); got != "比较" {
		t.Fatalf("compare marker = %q, want 比较", got)
	}
	if got := barMarkerLabel(2, view); got != "比较" {
		t.Fatalf("compare marker for J = %q, want 比较", got)
	}
	if got := barMarkerLabel(1, view); got != "" {
		t.Fatalf("uninvolved marker = %q, want empty", got)
	}
	if got := barMarkerLabel(3, view); got != "" {
		t.Fatalf("invalid marker = %q, want empty", got)
	}

	view.last = Step{Kind: Swap, I: 0, J: 1}
	if got := barMarkerLabel(1, view); got != "交换" {
		t.Fatalf("swap marker = %q, want 交换", got)
	}

	view.last = Step{Kind: MarkSorted, I: 0}
	if got := barMarkerLabel(0, view); got != "" {
		t.Fatalf("mark-sorted marker = %q, want empty", got)
	}

	view.hasLast = false
	view.last = Step{Kind: Compare, I: 0, J: 1}
	if got := barMarkerLabel(0, view); got != "" {
		t.Fatalf("marker without last step = %q, want empty", got)
	}
}

func TestDrawBarsMarkersAtNarrowSize(t *testing.T) {
	th := style.NewTheme()
	values := make([]int, 50)
	for i := range values {
		values[i] = i + 1
	}
	sorted := make([]bool, len(values))

	for _, kind := range []StepKind{Compare, Swap} {
		for _, scale := range []float32{1, 2} {
			size := image.Pt(int(300*scale), int(120*scale))
			gtx := layout.Context{
				Constraints: layout.Exact(size),
				Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
				Ops:         new(op.Ops),
			}
			dims := drawBars(
				gtx,
				th,
				barView{
					values:   values,
					sorted:   sorted,
					last:     Step{Kind: kind, I: 0, J: 49},
					hasLast:  true,
					hovered:  canvas.NoBar,
					selected: canvas.NoBar,
				},
				canvas.NewCamera(),
			)
			if dims.Size != size {
				t.Fatalf("kind %v scale %v: size = %v, want %v", kind, scale, dims.Size, size)
			}
		}
	}
}

func TestDrawBarsSwapAnimationRenders(t *testing.T) {
	th := style.NewTheme()
	values := []int{1, 2}
	sorted := make([]bool, len(values))
	last := Step{Kind: Swap, I: 0, J: 1}

	t0 := time.Unix(100, 0)
	anim := &swapAnimation{
		start:    t0,
		duration: baseSwapDuration,
		i:        0,
		j:        1,
	}

	for _, offset := range []time.Duration{0, baseSwapDuration / 2, baseSwapDuration} {
		dims := drawBars(
			testGtxAt(t0.Add(offset)),
			th,
			barView{
				values:   values,
				sorted:   sorted,
				last:     last,
				hasLast:  true,
				anim:     anim,
				hovered:  canvas.NoBar,
				selected: canvas.NoBar,
			},
			canvas.NewCamera(),
		)
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("offset %v: size = %v, want positive", offset, dims.Size)
		}
	}
}

func TestBarColorAtPriority(t *testing.T) {
	view := barView{
		sorted:   []bool{false, true, false, false},
		last:     Step{Kind: Compare, I: 0, J: 2},
		hasLast:  true,
		hovered:  canvas.NoBar,
		selected: canvas.NoBar,
	}

	if got := barColorAt(0, view, lightBarPalette); got != barCompareColor {
		t.Fatalf("compare bar color = %v, want %v", got, barCompareColor)
	}
	if got := barColorAt(1, view, lightBarPalette); got != barSortedColor {
		t.Fatalf("sorted bar color = %v, want %v", got, barSortedColor)
	}
	if got := barColorAt(3, view, lightBarPalette); got != barColor {
		t.Fatalf("default bar color = %v, want %v", got, barColor)
	}

	view.selected = 3
	if got := barColorAt(3, view, lightBarPalette); got != barSelectedColor {
		t.Fatalf("selected bar color = %v, want %v", got, barSelectedColor)
	}

	view.hovered = 2
	if got := barColorAt(2, view, lightBarPalette); got != barHoverColor {
		t.Fatalf("hovered bar color = %v, want %v", got, barHoverColor)
	}
	if got := barColorAt(3, view, lightBarPalette); got != barSelectedColor {
		t.Fatalf("selected bar should remain selected, got %v", got)
	}
}

func TestBarPaletteFollowsTheme(t *testing.T) {
	th := style.NewTheme()
	if got := barPaletteFor(th); got != lightBarPalette {
		t.Fatalf("light bar palette = %+v, want lightBarPalette", got)
	}

	th.SetPalette(style.DarkPalette())
	if got := barPaletteFor(th); got != darkBarPalette {
		t.Fatalf("dark bar palette = %+v, want darkBarPalette", got)
	}
	if darkBarPalette == lightBarPalette {
		t.Fatal("dark bar palette should differ from light palette")
	}

	view := barView{
		sorted:   []bool{false, false},
		last:     Step{Kind: Compare, I: 0, J: 1},
		hasLast:  true,
		hovered:  canvas.NoBar,
		selected: canvas.NoBar,
	}
	if got := barColorAt(0, view, darkBarPalette); got != darkBarPalette.compare {
		t.Fatalf("dark compare color = %v, want %v", got, darkBarPalette.compare)
	}
	background, foreground := barMarkerColors(darkBarPalette, Compare)
	if background != darkBarPalette.compare {
		t.Fatalf("marker background = %v, want %v", background, darkBarPalette.compare)
	}
	if foreground != barMarkerInk {
		t.Fatalf("marker foreground = %v, want ink %v", foreground, barMarkerInk)
	}
}

func TestLabelStrideAdaptsToBarWidth(t *testing.T) {
	cases := []struct {
		name  string
		scale float32
		vp    canvas.Viewport
		count int
		want  int
	}{
		{name: "wide bars", scale: 1, vp: canvas.Viewport{BarWidth: 24, Gap: 2}, count: 10, want: 1},
		{name: "narrow bars", scale: 1, vp: canvas.Viewport{BarWidth: 10, Gap: 4}, count: 20, want: 2},
		{name: "narrow bars high dpi", scale: 2, vp: canvas.Viewport{BarWidth: 10, Gap: 4}, count: 20, want: 4},
		{name: "single bar", scale: 1, vp: canvas.Viewport{BarWidth: 10, Gap: 4}, count: 1, want: 1},
		{name: "no bars", scale: 1, vp: canvas.Viewport{BarWidth: 10, Gap: 4}, count: 0, want: 0},
		{name: "zero pitch", scale: 1, vp: canvas.Viewport{}, count: 10, want: 0},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			gtx := layout.Context{
				Metric: unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			}
			if got := labelStride(gtx, tc.vp, tc.count); got != tc.want {
				t.Fatalf("labelStride = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestShouldDrawBarLabel(t *testing.T) {
	plain := barView{
		last:     Step{Kind: MarkSorted, I: 1},
		hasLast:  true,
		hovered:  canvas.NoBar,
		selected: canvas.NoBar,
	}

	if !shouldDrawBarLabel(0, 2, plain) || shouldDrawBarLabel(1, 2, plain) || !shouldDrawBarLabel(2, 2, plain) {
		t.Fatal("stride labels should be drawn on multiples of stride")
	}
	if shouldDrawBarLabel(3, 2, plain) {
		t.Fatal("non-multiple, non-emphasized index should not be labeled")
	}

	compare := plain
	compare.last = Step{Kind: Compare, I: 1, J: 7}
	if !shouldDrawBarLabel(1, 2, compare) || !shouldDrawBarLabel(7, 2, compare) {
		t.Fatal("compare indices should always be labeled")
	}

	emphasized := plain
	emphasized.selected = 3
	emphasized.hovered = 5
	if shouldDrawBarLabel(1, 2, emphasized) {
		t.Fatal("mark-sorted index should not bypass stride")
	}
	if !shouldDrawBarLabel(3, 2, emphasized) || !shouldDrawBarLabel(5, 2, emphasized) {
		t.Fatal("selected and hovered indices should always be labeled")
	}

	swap := plain
	swap.last = Step{Kind: Swap, I: 3, J: 9}
	if !shouldDrawBarLabel(3, 2, swap) || !shouldDrawBarLabel(9, 2, swap) {
		t.Fatal("swap indices should always be labeled")
	}

	if !shouldDrawBarLabel(3, 0, emphasized) {
		t.Fatal("selected index should be labeled even with zero stride")
	}
	if shouldDrawBarLabel(2, 0, plain) {
		t.Fatal("stride zero should not label regular indices")
	}
}
