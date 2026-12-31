package style

import (
	"image/color"

	"gioui.org/font/gofont"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

// Spacing 统一间距尺度。
type Spacing struct {
	Small  unit.Dp
	Medium unit.Dp
	Large  unit.Dp
}

// Palette 语义色板。
//
// 组件和示例按语义取色，不直接散落 RGB。
type Palette struct {
	// Surface 页面与基础表面色。
	Surface color.NRGBA
	// SurfaceMuted 次要按钮、弱背景等中性表面色。
	SurfaceMuted color.NRGBA
	// Border 分隔线与边框色。
	Border color.NRGBA

	// Text 主要文字色。
	Text color.NRGBA
	// TextMuted 次要说明、统计与提示文字色。
	TextMuted color.NRGBA
	// TextDisabled 禁用态文字色。
	TextDisabled color.NRGBA

	// Primary 主要操作与强调色。
	Primary color.NRGBA
	// PrimaryForeground 主色底上的文字色。
	PrimaryForeground color.NRGBA
	// PrimaryTint 当前选项、当前模式等激活态的浅色底。
	PrimaryTint color.NRGBA
}

// Theme Render Environment（渲染环境）。
type Theme struct {

	// 内部复用 Gio material.Theme
	Material *material.Theme

	// 语义色板
	Palette Palette

	// 扩展：自定义尺寸
	Spacing Spacing
}

// NewTheme 创建默认主题
func NewTheme() *Theme {

	// 初始化你自己的主题
	th := &Theme{}

	// 默认 Material 主题
	th.Material = material.NewTheme()

	// ?
	th.Material.Shaper =
		text.NewShaper(
			text.WithCollection(
				gofont.Collection(),
			),
		)

	// 语义色板
	th.Palette = Palette{
		Surface:      color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		SurfaceMuted: color.NRGBA{R: 242, G: 244, B: 247, A: 255},
		Border:       color.NRGBA{R: 217, G: 222, B: 230, A: 255},

		Text:         color.NRGBA{R: 31, G: 36, B: 48, A: 255},
		TextMuted:    color.NRGBA{R: 98, G: 108, B: 122, A: 255},
		TextDisabled: color.NRGBA{R: 154, G: 163, B: 176, A: 255},

		Primary:           color.NRGBA{R: 63, G: 81, B: 181, A: 255},
		PrimaryForeground: color.NRGBA{R: 255, G: 255, B: 255, A: 255},
		PrimaryTint:       color.NRGBA{R: 231, G: 234, B: 248, A: 255},
	}

	// Material 组件与语义色板保持一致
	th.Material.Palette = material.Palette{
		Bg:         th.Palette.Surface,
		Fg:         th.Palette.Text,
		ContrastBg: th.Palette.Primary,
		ContrastFg: th.Palette.PrimaryForeground,
	}

	// 自定义尺寸
	th.Spacing.Small = unit.Dp(4)
	th.Spacing.Medium = unit.Dp(8)
	th.Spacing.Large = unit.Dp(16)

	return th
}
