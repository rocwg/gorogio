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

	wantColor := color.NRGBA{R: 200, G: 200, B: 200, A: 255}
	if th.DividerColor != wantColor {
		t.Fatalf("DividerColor = %+v, want %+v", th.DividerColor, wantColor)
	}
}
