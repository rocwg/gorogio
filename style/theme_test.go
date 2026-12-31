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

	if th.Material.Palette.Bg != wantPalette.Surface {
		t.Fatalf("Material Bg = %+v, want Surface %+v", th.Material.Palette.Bg, wantPalette.Surface)
	}
	if th.Material.Palette.Fg != wantPalette.Text {
		t.Fatalf("Material Fg = %+v, want Text %+v", th.Material.Palette.Fg, wantPalette.Text)
	}
	if th.Material.Palette.ContrastBg != wantPalette.Primary {
		t.Fatalf("Material ContrastBg = %+v, want Primary %+v", th.Material.Palette.ContrastBg, wantPalette.Primary)
	}
	if th.Material.Palette.ContrastFg != wantPalette.PrimaryForeground {
		t.Fatalf("Material ContrastFg = %+v, want PrimaryForeground %+v", th.Material.Palette.ContrastFg, wantPalette.PrimaryForeground)
	}
}
