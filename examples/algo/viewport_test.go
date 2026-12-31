package main

import (
	"image"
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
