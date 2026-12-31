package primitive

import (
	"image"
	"image/color"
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

func TestVerticalDivider(t *testing.T) {
	th := style.NewTheme()

	dims := VerticalDivider(th)(testGtx(120, 40, 1))
	want := image.Pt(1, 20)
	if dims.Size != want {
		t.Fatalf("VerticalDivider size = %v, want %v", dims.Size, want)
	}

	dims = VerticalDivider(th)(testGtx(120, 40, 2))
	want = image.Pt(2, 40)
	if dims.Size != want {
		t.Fatalf("VerticalDivider size at 2x = %v, want %v", dims.Size, want)
	}

	dims = VerticalDivider(th)(testGtx(120, 12, 1))
	want = image.Pt(1, 12)
	if dims.Size != want {
		t.Fatalf("clamped VerticalDivider size = %v, want %v", dims.Size, want)
	}
}

func TestSwatch(t *testing.T) {
	th := style.NewTheme()

	dims := Swatch(th, color.NRGBA{R: 1, G: 2, B: 3, A: 255})(testGtx(40, 40, 1))
	if want := image.Pt(10, 10); dims.Size != want {
		t.Fatalf("Swatch size = %v, want %v", dims.Size, want)
	}

	dims = Swatch(th, color.NRGBA{R: 1, G: 2, B: 3, A: 255})(testGtx(40, 40, 2))
	if want := image.Pt(20, 20); dims.Size != want {
		t.Fatalf("Swatch size at 2x = %v, want %v", dims.Size, want)
	}
}

func TestLegend(t *testing.T) {
	th := style.NewTheme()

	dims := Legend(th, []LegendItem{
		{Color: color.NRGBA{R: 0, G: 0x89, B: 0x7B, A: 255}, Label: "起点"},
		{Color: color.NRGBA{R: 0xE5, G: 0x39, B: 0x35, A: 255}, Label: "终点"},
	})(testGtx(300, 40, 1))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("Legend size = %v, want positive", dims.Size)
	}
}

func TestChip(t *testing.T) {
	th := style.NewTheme()

	dims := Chip(th, "比较 12")(testGtx(200, 40, 1))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("Chip size = %v, want positive", dims.Size)
	}

	row := Chips(th, "比较 12", "交换 3")(testGtx(300, 40, 1))
	if row.Size.X <= dims.Size.X || row.Size.Y <= 0 {
		t.Fatalf("Chips size = %v, want wider than single chip %v", row.Size, dims.Size)
	}

	scaled := Chip(th, "比较 12")(testGtx(400, 80, 2))
	if scaled.Size.X <= dims.Size.X || scaled.Size.Y <= dims.Size.Y {
		t.Fatalf("Chip size at 2x = %v, want larger than %v", scaled.Size, dims.Size)
	}
}

func TestTextElements(t *testing.T) {
	th := style.NewTheme()

	for name, w := range map[string]layout.Widget{
		"H3":      H3(th, "Hello"),
		"Body":    Body(th, "Hello"),
		"Caption": Caption(th, "Hello"),
	} {
		dims := w(testGtx(400, 100, 1))
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("%s size = %v, want positive", name, dims.Size)
		}
	}
}
