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
		)
		if dims.Size != size {
			t.Fatalf("scale %v: size = %v, want %v", scale, dims.Size, size)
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

	if got := barColorAt(0, view); got != barCompareColor {
		t.Fatalf("compare bar color = %v, want %v", got, barCompareColor)
	}
	if got := barColorAt(1, view); got != barSortedColor {
		t.Fatalf("sorted bar color = %v, want %v", got, barSortedColor)
	}
	if got := barColorAt(3, view); got != barColor {
		t.Fatalf("default bar color = %v, want %v", got, barColor)
	}

	view.selected = 3
	if got := barColorAt(3, view); got != barSelectedColor {
		t.Fatalf("selected bar color = %v, want %v", got, barSelectedColor)
	}

	view.hovered = 2
	if got := barColorAt(2, view); got != barHoverColor {
		t.Fatalf("hovered bar color = %v, want %v", got, barHoverColor)
	}
	if got := barColorAt(3, view); got != barSelectedColor {
		t.Fatalf("selected bar should remain selected, got %v", got)
	}
}
