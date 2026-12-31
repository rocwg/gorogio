package container

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func looseGtx(w, h int) layout.Context {
	return layout.Context{
		Constraints: layout.Constraints{Max: image.Pt(w, h)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
}

func exactGtx(w, h int) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(w, h)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
}

func fixed(w, h int) layout.Widget {
	return func(layout.Context) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}

func TestColumnSpacing(t *testing.T) {
	dims := Column(
		Options{Spacing: 8},
		fixed(20, 10),
		fixed(30, 15),
	)(looseGtx(200, 200))

	want := image.Pt(30, 10+8+15)
	if dims.Size != want {
		t.Fatalf("Column size = %v, want %v", dims.Size, want)
	}
}

func TestRowSpacing(t *testing.T) {
	dims := Row(
		Options{Spacing: 8},
		fixed(10, 20),
		fixed(15, 25),
	)(looseGtx(200, 200))

	want := image.Pt(10+8+15, 25)
	if dims.Size != want {
		t.Fatalf("Row size = %v, want %v", dims.Size, want)
	}
}

func TestColumnWithoutSpacing(t *testing.T) {
	dims := Column(
		Options{},
		fixed(10, 10),
		fixed(10, 10),
	)(looseGtx(200, 200))

	want := image.Pt(10, 20)
	if dims.Size != want {
		t.Fatalf("Column size = %v, want %v", dims.Size, want)
	}
}

func TestSpaces(t *testing.T) {
	if got := VerticalSpace(12)(looseGtx(200, 200)).Size; got != image.Pt(0, 12) {
		t.Fatalf("VerticalSpace size = %v, want (0,12)", got)
	}
	if got := HorizontalSpace(12)(looseGtx(200, 200)).Size; got != image.Pt(12, 0) {
		t.Fatalf("HorizontalSpace size = %v, want (12,0)", got)
	}
}

func TestStackTakesMaxSize(t *testing.T) {
	dims := Stack(
		fixed(40, 30),
		fixed(20, 50),
	)(looseGtx(200, 200))

	want := image.Pt(40, 50)
	if dims.Size != want {
		t.Fatalf("Stack size = %v, want %v", dims.Size, want)
	}
}

func TestCenter(t *testing.T) {
	if got := Center(fixed(20, 10))(looseGtx(100, 100)).Size; got != image.Pt(20, 10) {
		t.Fatalf("Center loose size = %v, want (20,10)", got)
	}
	if got := Center(fixed(20, 10))(exactGtx(100, 100)).Size; got != image.Pt(100, 100) {
		t.Fatalf("Center exact size = %v, want (100,100)", got)
	}
}

func TestExpandTakesRemainingSpace(t *testing.T) {
	var got image.Point
	measure := func(gtx layout.Context) layout.Dimensions {
		got = gtx.Constraints.Max
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}

	dims := layout.Flex{Axis: layout.Horizontal}.Layout(
		exactGtx(100, 20),
		layout.Rigid(fixed(30, 20)),
		Expand(measure),
	)

	if got != image.Pt(70, 20) {
		t.Fatalf("expanded child max constraints = %v, want (70,20)", got)
	}
	if dims.Size != image.Pt(100, 20) {
		t.Fatalf("flex size = %v, want (100,20)", dims.Size)
	}
}
