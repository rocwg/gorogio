package scene

import (
	"image"
	"math"
	"testing"

	"gioui.org/f32"
)

func TestFitViewportAndTransforms(t *testing.T) {
	vp := FitViewport(image.Pt(800, 600), 10, 7)
	if !vp.Valid {
		t.Fatal("viewport for 800x600 should be valid")
	}
	if !almostEqual(vp.Scale, 80) || !almostEqual(vp.Offset.X, 0) || !almostEqual(vp.Offset.Y, 20) {
		t.Fatalf("viewport = %+v, want scale 80 offset (0,20)", vp)
	}
	if got := vp.Px(0.5); !almostEqual(float64(got), 40) {
		t.Fatalf("px(0.5) = %v, want 40", got)
	}
	point := vp.ToContent(Vec2{X: 5, Y: 1})
	if !almostEqual(float64(point.X), 400) || !almostEqual(float64(point.Y), 100) {
		t.Fatalf("ToContent(5,1) = %v, want (400,100)", point)
	}
	back := vp.ToWorld(point)
	if !almostEqual(back.X, 5) || !almostEqual(back.Y, 1) {
		t.Fatalf("ToWorld roundtrip = %+v, want (5,1)", back)
	}
	if got := vp.Rect(1, 2, 3, 4); got != image.Rect(80, 180, 240, 340) {
		t.Fatalf("Rect(1,2,3,4) = %v, want (80,180)-(240,340)", got)
	}
}

func TestFitViewportLetterboxAndInvalidInputs(t *testing.T) {
	vp := FitViewport(image.Pt(800, 600), 10, 4)
	if !vp.Valid || !almostEqual(vp.Scale, 80) || !almostEqual(vp.Offset.Y, 140) {
		t.Fatalf("letterbox viewport = %+v, want scale 80 offsetY 140", vp)
	}

	for _, tc := range []struct {
		name        string
		size        image.Point
		worldWidth  float64
		worldHeight float64
	}{
		{name: "zero width", size: image.Pt(0, 600), worldWidth: 10, worldHeight: 7},
		{name: "negative width", size: image.Pt(-1, 600), worldWidth: 10, worldHeight: 7},
		{name: "zero height", size: image.Pt(800, 0), worldWidth: 10, worldHeight: 7},
		{name: "zero world width", size: image.Pt(800, 600), worldWidth: 0, worldHeight: 7},
		{name: "negative world height", size: image.Pt(800, 600), worldWidth: 10, worldHeight: -7},
		{name: "nan world width", size: image.Pt(800, 600), worldWidth: math.NaN(), worldHeight: 7},
		{name: "inf world height", size: image.Pt(800, 600), worldWidth: 10, worldHeight: math.Inf(1)},
	} {
		if got := FitViewport(tc.size, tc.worldWidth, tc.worldHeight); got.Valid {
			t.Fatalf("%s: viewport should be invalid: %+v", tc.name, got)
		}
	}
}

func TestViewportInvalidToWorldReturnsZero(t *testing.T) {
	if got := (Viewport{}).ToWorld(f32.Pt(10, 20)); got != (Vec2{}) {
		t.Fatalf("invalid ToWorld = %+v, want zero", got)
	}
	if got := (Viewport{Scale: 2, Valid: false}).ToWorld(f32.Pt(10, 20)); got != (Vec2{}) {
		t.Fatalf("invalid scaled ToWorld = %+v, want zero", got)
	}
}

func TestVec2Operations(t *testing.T) {
	a := Vec2{X: 1, Y: 2}
	b := Vec2{X: 3, Y: -4}
	if got := a.Add(b); got != (Vec2{X: 4, Y: -2}) {
		t.Fatalf("Add = %+v", got)
	}
	if got := a.Sub(b); got != (Vec2{X: -2, Y: 6}) {
		t.Fatalf("Sub = %+v", got)
	}
	if got := a.Mul(3); got != (Vec2{X: 3, Y: 6}) {
		t.Fatalf("Mul = %+v", got)
	}
	if got := a.Dot(b); got != -5 {
		t.Fatalf("Dot = %v, want -5", got)
	}
	if got := (Vec2{X: 3, Y: 4}).Length(); got != 5 {
		t.Fatalf("Length = %v, want 5", got)
	}
}
