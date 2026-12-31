package component

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/widget"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/style"
)

// ButtonVariant 按钮主次样式。
type ButtonVariant int

const (
	// ButtonPrimary 强调按钮，使用主题强调色。
	ButtonPrimary ButtonVariant = iota
	// ButtonSecondary 次要按钮，使用浅色底。
	ButtonSecondary
)

// Button
//
// 一个有状态 UI Component。
//
// state: Clickable、text、disabled、active
// event: onClick
// render: Element()
//
// 对应:
//
// Compose: Button()
// SwiftUI: Button
// Flutter: ElevatedButton
type Button struct {
	click widget.Clickable

	text string

	onClick func()

	disabled bool
	active   bool
	variant  ButtonVariant
	compact  bool
}

// 编译期检查
var _ Component = (*Button)(nil)

// NewButton
//
// 创建 Button。
func NewButton(
	text string,
) *Button {

	return &Button{
		text: text,
	}
}

// OnClick
//
// 注册点击行为。
func (b *Button) OnClick(
	handler func(),
) *Button {

	b.onClick = handler
	return b
}

// SetText 更新按钮文案。
func (b *Button) SetText(text string) *Button {
	b.text = text
	return b
}

// Text 返回当前按钮文案。
func (b *Button) Text() string {
	return b.text
}

// SetDisabled 设置禁用态；禁用时忽略点击并降低视觉对比度。
func (b *Button) SetDisabled(disabled bool) *Button {
	b.disabled = disabled
	return b
}

// Disabled 返回是否处于禁用态。
func (b *Button) Disabled() bool {
	return b.disabled
}

// SetActive 设置高亮态；用于当前模式、当前选项等。
func (b *Button) SetActive(active bool) *Button {
	b.active = active
	return b
}

// Active 返回是否处于高亮态。
func (b *Button) Active() bool {
	return b.active
}

// SetVariant 设置主次样式。
func (b *Button) SetVariant(variant ButtonVariant) *Button {
	b.variant = variant
	return b
}

// Variant 返回当前主次样式。
func (b *Button) Variant() ButtonVariant {
	return b.variant
}

// SetCompact 设置紧凑尺寸，用于工具栏（统一最小 48×32dp）。
func (b *Button) SetCompact(compact bool) *Button {
	b.compact = compact
	return b
}

// Compact 返回是否为紧凑尺寸。
func (b *Button) Compact() bool {
	return b.compact
}

// Update
//
// 处理输入事件。
//
// 每一帧调用。
func (b *Button) Update(
	gtx layout.Context,
) {

	for b.click.Clicked(gtx) {

		if b.disabled || b.onClick == nil {
			continue
		}

		b.onClick()
	}
}

// Element
//
// 构建 UI Element。
func (b *Button) Element(
	th *style.Theme,
) layout.Widget {

	return func(
		gtx layout.Context,
	) layout.Dimensions {

		bs := material.Button(
			th.Material,
			&b.click,
			b.text,
		)
		bs.Background, bs.Color = buttonColors(b, th)
		if b.compact {
			bs.Inset = layout.Inset{
				Top:    6,
				Bottom: 6,
				Left:   8,
				Right:  8,
			}
			minWidth := gtx.Dp(48)
			minHeight := gtx.Dp(32)
			if gtx.Constraints.Max.X >= minWidth && gtx.Constraints.Min.X < minWidth {
				gtx.Constraints.Min.X = minWidth
			}
			if gtx.Constraints.Max.Y >= minHeight && gtx.Constraints.Min.Y < minHeight {
				gtx.Constraints.Min.Y = minHeight
			}
		}
		if b.disabled {
			gtx = gtx.Disabled()
		}
		return bs.Layout(gtx)
	}
}

func buttonColors(b *Button, th *style.Theme) (background, foreground color.NRGBA) {
	palette := th.Material.Palette
	if b.variant == ButtonPrimary || b.active {
		background = palette.ContrastBg
		foreground = palette.ContrastFg
	} else {
		background = mixColor(palette.Bg, palette.ContrastBg, 0.12)
		foreground = palette.ContrastBg
	}
	if b.disabled {
		foreground.A = uint8(uint32(foreground.A) * 38 / 100)
	}
	return background, foreground
}

func mixColor(a, b color.NRGBA, t float32) color.NRGBA {
	inv := 1 - t
	return color.NRGBA{
		R: uint8(float32(a.R)*inv + float32(b.R)*t + 0.5),
		G: uint8(float32(a.G)*inv + float32(b.G)*t + 0.5),
		B: uint8(float32(a.B)*inv + float32(b.B)*t + 0.5),
		A: uint8(float32(a.A)*inv + float32(b.A)*t + 0.5),
	}
}
