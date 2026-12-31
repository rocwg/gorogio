package main

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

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
			values,
			sorted,
			Step{Kind: Compare, I: 0, J: 1},
			true,
			nil,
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
			values,
			sorted,
			last,
			true,
			anim,
		)
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("offset %v: size = %v, want positive", offset, dims.Size)
		}
	}
}
