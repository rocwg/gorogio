package main

import (
	"image"
	"math"
	"testing"
)

func TestFitViewport(t *testing.T) {
	bounds := image.Rect(0, 20, 200, 120)
	vp := fitViewport(bounds, 4, 10, 4)

	if vp.BarWidth != 47 {
		t.Fatalf("BarWidth = %d, want 47", vp.BarWidth)
	}
	if vp.Gap != 4 {
		t.Fatalf("Gap = %d, want 4", vp.Gap)
	}
	if vp.MaxValue != 10 {
		t.Fatalf("MaxValue = %d, want 10", vp.MaxValue)
	}

	if got, want := vp.barRectAt(0, 10), image.Rect(0, 20, 47, 120); got != want {
		t.Fatalf("barRectAt(0,10) = %v, want %v", got, want)
	}
	if got, want := vp.barRectAt(2, 5), image.Rect(102, 70, 149, 120); got != want {
		t.Fatalf("barRectAt(2,5) = %v, want %v", got, want)
	}
	if got := vp.xAt(1); got != 51 {
		t.Fatalf("xAt(1) = %d, want 51", got)
	}
	if got := vp.xAt(3); got != 153 {
		t.Fatalf("xAt(3) = %d, want 153", got)
	}
}

func TestFitViewportNarrowAndDefaults(t *testing.T) {
	vp := fitViewport(image.Rect(0, 0, 10, 20), 20, 0, 4)

	if vp.MaxValue != 1 {
		t.Fatalf("MaxValue = %d, want 1", vp.MaxValue)
	}
	if vp.Gap != 0 {
		t.Fatalf("Gap = %d, want 0 when bars do not fit", vp.Gap)
	}
	if vp.BarWidth != 1 {
		t.Fatalf("BarWidth = %d, want 1 minimum", vp.BarWidth)
	}

	if vp := fitViewport(image.Rect(0, 0, 0, 20), 4, 10, 4); vp.BarWidth != 0 {
		t.Fatalf("empty bounds BarWidth = %d, want 0", vp.BarWidth)
	}
}

func TestViewportHeightClamps(t *testing.T) {
	vp := fitViewport(image.Rect(0, 0, 100, 100), 2, 10, 0)

	if got := vp.barRectAt(0, 0); got.Min.Y != 100 || got.Max.Y != 100 {
		t.Fatalf("zero value rect = %v, want zero height at baseline", got)
	}
	if got := vp.barRectAt(0, 15); got.Min.Y != 0 || got.Max.Y != 100 {
		t.Fatalf("overflow value rect = %v, want clamped to bounds", got)
	}
	if got := vp.height(1); got < 1 {
		t.Fatalf("positive value height = %d, want at least 1", got)
	}
}

func TestViewportTransformRoundTrip(t *testing.T) {
	viewports := []Viewport{
		fitViewport(image.Rect(0, 20, 200, 120), 4, 10, 4),
		fitViewport(image.Rect(0, 40, 400, 240), 4, 10, 8),
	}

	for _, vp := range viewports {
		for _, pos := range []float32{0, 0.5, 1, 2.25, 3} {
			for _, value := range []float32{0, 2.5, 5, 10} {
				x, y := vp.worldToScreen(pos, value)
				gotPos, gotValue := vp.screenToWorld(x, y)
				if math.Abs(float64(gotPos-pos)) > 1e-3 ||
					math.Abs(float64(gotValue-value)) > 1e-3 {
					t.Fatalf(
						"vp %+v: roundtrip(%v, %v) -> (%v, %v) -> (%v, %v)",
						vp, pos, value, x, y, gotPos, gotValue,
					)
				}
			}
		}

		x0, y0 := vp.worldToScreen(0, 0)
		if x0 != float32(vp.Bounds.Min.X) || y0 != float32(vp.Bounds.Max.Y) {
			t.Fatalf("worldToScreen(0,0) = (%v,%v), want (%d,%d)", x0, y0, vp.Bounds.Min.X, vp.Bounds.Max.Y)
		}

		xMax, yMax := vp.worldToScreen(3, float32(vp.MaxValue))
		if math.Abs(float64(xMax+float32(vp.BarWidth)-float32(vp.Bounds.Max.X))) > 1e-3 ||
			yMax != float32(vp.Bounds.Min.Y) {
			t.Fatalf("worldToScreen(max) = (%v,%v), want bar right edge %d and top %d", xMax, yMax, vp.Bounds.Max.X, vp.Bounds.Min.Y)
		}

		for i := range 4 {
			x, _ := vp.worldToScreen(float32(i), 0)
			if got, want := int(math.Round(float64(x))), vp.xAt(float32(i)); got != want {
				t.Fatalf("vp %+v: worldToScreen x for %d = %d, want xAt %d", vp, i, got, want)
			}
		}
	}
}

func TestViewportHitTestBar(t *testing.T) {
	vp := fitViewport(image.Rect(0, 20, 200, 120), 4, 10, 4)
	values := []int{10, 5, 8, 2}

	for i, v := range values {
		r := vp.barRectAt(float32(i), v)
		center := image.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)
		if got := vp.hitTestBar(center, values); got != i {
			t.Fatalf("hitTestBar(center of bar %d) = %d, want %d", i, got, i)
		}
		if r.Min.Y > vp.Bounds.Min.Y {
			above := image.Pt(center.X, r.Min.Y-1)
			if got := vp.hitTestBar(above, values); got != noBar {
				t.Fatalf("hitTestBar(above bar %d) = %d, want noBar", i, got)
			}
		}

		x, y := vp.worldToScreen(float32(i), float32(v)*0.5)
		cx := x + float32(vp.BarWidth)/2
		p := image.Pt(int(math.Round(float64(cx))), int(math.Round(float64(y))))
		if got := vp.hitTestBar(p, values); got != i {
			t.Fatalf("hitTestBar(worldToScreen bar %d) = %d, want %d", i, got, i)
		}
	}

	for _, tc := range []struct {
		name string
		p    image.Point
	}{
		{name: "label area", p: image.Pt(10, 10)},
		{name: "gap", p: image.Pt(49, 110)},
		{name: "baseline", p: image.Pt(10, 120)},
		{name: "outside left", p: image.Pt(-1, 100)},
	} {
		if got := vp.hitTestBar(tc.p, values); got != noBar {
			t.Fatalf("hitTestBar(%s %v) = %d, want noBar", tc.name, tc.p, got)
		}
	}
}
