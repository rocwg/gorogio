package canvas

import (
	"image"
	"math"
	"testing"

	"gioui.org/f32"
)

func almostEqual(a, b float32) bool {
	return math.Abs(float64(a-b)) < 1e-3
}

func TestCameraIdentityAndRoundTrip(t *testing.T) {
	var zero Camera
	if zero.ZoomValue() != 1 || !zero.IsDefault() {
		t.Fatalf("zero camera: zoom=%v default=%v", zero.ZoomValue(), zero.IsDefault())
	}

	cam := NewCamera()
	if !cam.IsDefault() {
		t.Fatal("new camera should be default")
	}
	if got := cam.WorldToScreen(f32.Pt(12, 34)); got != f32.Pt(12, 34) {
		t.Fatalf("identity WorldToScreen = %v", got)
	}
	if got := cam.ScreenToWorld(f32.Pt(12, 34)); got != f32.Pt(12, 34) {
		t.Fatalf("identity ScreenToWorld = %v", got)
	}

	cam.Zoom = 2.5
	cam.Pan(f32.Pt(-30, 14))
	for _, p := range []f32.Point{f32.Pt(0, 0), f32.Pt(1, 2), f32.Pt(-40, 85), f32.Pt(123.5, -7.25)} {
		world := cam.ScreenToWorld(p)
		back := cam.WorldToScreen(world)
		if !almostEqual(back.X, p.X) || !almostEqual(back.Y, p.Y) {
			t.Fatalf("roundtrip %v -> %v -> %v", p, world, back)
		}
	}
}

func TestCameraZoomAtPreservesAnchor(t *testing.T) {
	cam := NewCamera()
	anchor := f32.Pt(140, 90)
	before := cam.ScreenToWorld(anchor)

	cam.ZoomAt(anchor, 2)
	if cam.ZoomValue() != 2 {
		t.Fatalf("zoom = %v, want 2", cam.ZoomValue())
	}
	after := cam.ScreenToWorld(anchor)
	if !almostEqual(after.X, before.X) || !almostEqual(after.Y, before.Y) {
		t.Fatalf("anchor moved: %v -> %v", before, after)
	}

	before = cam.ScreenToWorld(anchor)
	cam.ZoomAt(anchor, 1.5)
	after = cam.ScreenToWorld(anchor)
	if cam.ZoomValue() != 3 {
		t.Fatalf("zoom = %v, want 3", cam.ZoomValue())
	}
	if !almostEqual(after.X, before.X) || !almostEqual(after.Y, before.Y) {
		t.Fatalf("anchor moved after second zoom: %v -> %v", before, after)
	}
}

func TestCameraZoomClampsAndIgnoresInvalidFactor(t *testing.T) {
	cam := NewCamera()

	cam.ZoomAt(f32.Pt(50, 50), 100)
	if cam.ZoomValue() != DefaultMaxZoom {
		t.Fatalf("max zoom = %v, want %v", cam.ZoomValue(), DefaultMaxZoom)
	}

	cam.ZoomAt(f32.Pt(50, 50), 0.001)
	if cam.ZoomValue() != DefaultMinZoom {
		t.Fatalf("min zoom = %v, want %v", cam.ZoomValue(), DefaultMinZoom)
	}

	offset := cam.Offset
	cam.ZoomAt(f32.Pt(50, 50), 0)
	cam.ZoomAt(f32.Pt(50, 50), -1)
	cam.ZoomAt(f32.Pt(50, 50), float32(math.NaN()))
	if cam.ZoomValue() != DefaultMinZoom || cam.Offset != offset {
		t.Fatalf("invalid factor changed camera: zoom=%v offset=%v", cam.ZoomValue(), cam.Offset)
	}
}

func TestCameraClampCentersAndCoversViewport(t *testing.T) {
	view := image.Rect(0, 0, 200, 100)
	content := image.Rect(50, 25, 150, 75)

	cam := NewCamera()
	cam.Offset = f32.Pt(999, -999)
	cam.Clamp(view, content)
	if cam.Offset != (f32.Point{}) {
		t.Fatalf("centered offset = %v, want 0,0", cam.Offset)
	}

	cam.Zoom = 4
	cam.Offset = f32.Pt(80, -20)
	cam.Clamp(view, content)
	if cam.Offset != f32.Pt(-200, -100) {
		t.Fatalf("cover clamp offset = %v, want (-200, -100)", cam.Offset)
	}

	cam.Offset = f32.Pt(-999, 999)
	cam.Clamp(view, content)
	// 内容放大 4 倍后，水平允许平移 [-400, -200]，垂直允许 [-200, -100]。
	if cam.Offset != f32.Pt(-400, -100) {
		t.Fatalf("clamped offset = %v, want (-400, -100)", cam.Offset)
	}

	cam.Zoom = 0.1
	cam.Offset = f32.Pt(50, 50)
	cam.Clamp(view, content)
	if cam.Zoom != DefaultMinZoom || cam.Offset != (f32.Point{}) {
		t.Fatalf("zoom clamp = %v offset=%v, want %v and centered", cam.Zoom, cam.Offset, DefaultMinZoom)
	}
}

func TestCameraAffineMatchesWorldToScreen(t *testing.T) {
	cam := Camera{
		Zoom:   2,
		Offset: f32.Pt(-15, 24),
	}
	affine := cam.Affine()
	for _, p := range []f32.Point{f32.Pt(0, 0), f32.Pt(10, 20), f32.Pt(-3.5, 7.25)} {
		want := cam.WorldToScreen(p)
		got := affine.Transform(p)
		if !almostEqual(got.X, want.X) || !almostEqual(got.Y, want.Y) {
			t.Fatalf("affine transform(%v) = %v, want %v", p, got, want)
		}
	}
}

func TestCameraReset(t *testing.T) {
	cam := NewCamera()
	cam.ZoomAt(f32.Pt(10, 10), 2)
	cam.Pan(f32.Pt(30, -10))
	cam.Reset()
	if !cam.IsDefault() {
		t.Fatalf("camera after reset = %+v", cam)
	}
}

func TestWheelZoomFactor(t *testing.T) {
	if got := WheelZoomFactor(0); got != 1 {
		t.Fatalf("zero scroll factor = %v, want 1", got)
	}
	if got := WheelZoomFactor(float32(math.NaN())); got != 1 {
		t.Fatalf("NaN scroll factor = %v, want 1", got)
	}
	if up, down := WheelZoomFactor(-120), WheelZoomFactor(120); !(up > 1 && down < 1) {
		t.Fatalf("wheel factors: up=%v down=%v, want zoom in on wheel up", up, down)
	}
}
