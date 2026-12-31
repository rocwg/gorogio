package primitive

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/style"
)

func testGtx(w, h int, pxPerDp float32) layout.Context {
	return layout.Context{
		Constraints: layout.Constraints{Max: image.Pt(w, h)},
		Metric:      unit.Metric{PxPerDp: pxPerDp, PxPerSp: pxPerDp},
		Ops:         new(op.Ops),
	}
}

func TestDivider(t *testing.T) {
	th := style.NewTheme()

	dims := Divider(th)(testGtx(120, 40, 1))
	want := image.Pt(120, 1)
	if dims.Size != want {
		t.Fatalf("Divider size = %v, want %v", dims.Size, want)
	}

	dims = Divider(th)(testGtx(120, 40, 2))
	want = image.Pt(120, 2)
	if dims.Size != want {
		t.Fatalf("Divider size at 2x = %v, want %v", dims.Size, want)
	}
}

func TestTextElements(t *testing.T) {
	th := style.NewTheme()

	for name, w := range map[string]layout.Widget{
		"H3":   H3(th, "Hello"),
		"Body": Body(th, "Hello"),
	} {
		dims := w(testGtx(400, 100, 1))
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("%s size = %v, want positive", name, dims.Size)
		}
	}
}
