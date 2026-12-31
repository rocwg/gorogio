package modifier

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
)

func TestPaddingTightensChildConstraints(t *testing.T) {
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(100, 100)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}

	var childMax image.Point
	child := func(gtx layout.Context) layout.Dimensions {
		childMax = gtx.Constraints.Max
		return layout.Dimensions{Size: gtx.Constraints.Max}
	}

	dims := Padding(10, child)(gtx)

	wantChildMax := image.Pt(80, 80)
	if childMax != wantChildMax {
		t.Fatalf("child max constraints = %v, want %v", childMax, wantChildMax)
	}
	if dims.Size != image.Pt(100, 100) {
		t.Fatalf("padding size = %v, want (100,100)", dims.Size)
	}
}
