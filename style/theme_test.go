package style

import (
	"image/color"
	"testing"

	"gioui.org/unit"
)

func TestNewTheme(t *testing.T) {
	th := NewTheme()

	if th.Material == nil {
		t.Fatal("Material is nil")
	}
	if th.Material.Shaper == nil {
		t.Fatal("Material.Shaper is nil")
	}

	wantSpacing := Spacing{
		Small:  unit.Dp(4),
		Medium: unit.Dp(8),
		Large:  unit.Dp(16),
	}
	if th.Spacing != wantSpacing {
		t.Fatalf("Spacing = %+v, want %+v", th.Spacing, wantSpacing)
	}

	wantPalette := Palette{
		Surface:           color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		SurfaceMuted:      color.NRGBA{R: 242, G: 244, B: 247, A: 255},
		Border:            color.NRGBA{R: 217, G: 222, B: 230, A: 255},
		Text:              color.NRGBA{R: 31, G: 36, B: 48, A: 255},
		TextMuted:         color.NRGBA{R: 98, G: 108, B: 122, A: 255},
		TextDisabled:      color.NRGBA{R: 154, G: 163, B: 176, A: 255},
		Primary:           color.NRGBA{R: 63, G: 81, B: 181, A: 255},
		PrimaryForeground: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		PrimaryTint:       color.NRGBA{R: 231, G: 234, B: 248, A: 255},
	}
	if th.Palette != wantPalette {
		t.Fatalf("Palette = %+v, want %+v", th.Palette, wantPalette)
	}
	if th.Palette != LightPalette() {
		t.Fatalf("default Palette = %+v, want LightPalette", th.Palette)
	}
	if th.Palette.IsDark() {
		t.Fatal("default palette should not be dark")
	}
	assertMaterialPalette(t, th, wantPalette)
}

func TestDarkTheme(t *testing.T) {
	th := NewDarkTheme()

	wantPalette := Palette{
		Surface:           color.NRGBA{R: 18, G: 21, B: 28, A: 255},
		SurfaceMuted:      color.NRGBA{R: 31, G: 36, B: 48, A: 255},
		Border:            color.NRGBA{R: 52, G: 60, B: 76, A: 255},
		Text:              color.NRGBA{R: 240, G: 243, B: 248, A: 255},
		TextMuted:         color.NRGBA{R: 167, G: 176, B: 192, A: 255},
		TextDisabled:      color.NRGBA{R: 107, G: 117, B: 135, A: 255},
		Primary:           color.NRGBA{R: 140, G: 158, B: 255, A: 255},
		PrimaryForeground: color.NRGBA{R: 17, G: 21, B: 31, A: 255},
		PrimaryTint:       color.NRGBA{R: 37, G: 44, B: 74, A: 255},
	}
	if th.Palette != wantPalette {
		t.Fatalf("Palette = %+v, want %+v", th.Palette, wantPalette)
	}
	if th.Palette != DarkPalette() {
		t.Fatalf("dark Palette = %+v, want DarkPalette", th.Palette)
	}
	if !th.Palette.IsDark() {
		t.Fatal("dark palette should be dark")
	}
	assertMaterialPalette(t, th, wantPalette)
}

func TestSetPaletteAndToggle(t *testing.T) {
	th := NewTheme()

	th.SetPalette(DarkPalette())
	if th.Palette != DarkPalette() || !th.Palette.IsDark() {
		t.Fatalf("Palette after SetPalette(DarkPalette) = %+v", th.Palette)
	}
	assertMaterialPalette(t, th, DarkPalette())

	th.TogglePalette()
	if th.Palette != LightPalette() || th.Palette.IsDark() {
		t.Fatalf("Palette after first TogglePalette = %+v", th.Palette)
	}
	assertMaterialPalette(t, th, LightPalette())

	th.TogglePalette()
	if th.Palette != DarkPalette() || !th.Palette.IsDark() {
		t.Fatalf("Palette after second TogglePalette = %+v", th.Palette)
	}
	assertMaterialPalette(t, th, DarkPalette())
}

func assertMaterialPalette(t *testing.T, th *Theme, p Palette) {
	t.Helper()
	if th.Material.Palette.Bg != p.Surface {
		t.Fatalf("Material Bg = %+v, want Surface %+v", th.Material.Palette.Bg, p.Surface)
	}
	if th.Material.Palette.Fg != p.Text {
		t.Fatalf("Material Fg = %+v, want Text %+v", th.Material.Palette.Fg, p.Text)
	}
	if th.Material.Palette.ContrastBg != p.Primary {
		t.Fatalf("Material ContrastBg = %+v, want Primary %+v", th.Material.Palette.ContrastBg, p.Primary)
	}
	if th.Material.Palette.ContrastFg != p.PrimaryForeground {
		t.Fatalf("Material ContrastFg = %+v, want PrimaryForeground %+v", th.Material.Palette.ContrastFg, p.PrimaryForeground)
	}
}
