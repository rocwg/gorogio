// Package canvas 提供画布坐标变换与命中测试等与具体 UI 无关的几何能力。
package canvas

import (
	"image"
	"math"
)

// NoBar 表示未命中任何柱子的下标。
const NoBar = -1

// Viewport 将柱下标与数值映射到屏幕像素。
//
// 世界坐标：x 为柱下标（浮点以支持交换动画），y 为数值 0..MaxValue。
// 所有参数均为像素，DPI 换算由调用方在构造前完成。
type Viewport struct {
	Bounds   image.Rectangle
	Gap      int
	BarWidth int
	MaxValue int
}

// FitViewport 根据可用像素区域与柱子数量、最大值计算视口。
func FitViewport(
	bounds image.Rectangle,
	barCount int,
	maxValue int,
	gap int,
) Viewport {

	vp := Viewport{
		Bounds:   bounds,
		MaxValue: maxValue,
	}
	if maxValue <= 0 {
		vp.MaxValue = 1
	}
	if barCount <= 0 || bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return vp
	}
	if gap < 0 {
		gap = 0
	}

	barWidth := (bounds.Dx() - gap*(barCount-1)) / barCount
	if barWidth < 1 {
		gap = 0
		barWidth = bounds.Dx() / barCount
	}
	if barWidth < 1 {
		barWidth = 1
	}

	vp.Gap = gap
	vp.BarWidth = barWidth
	return vp
}

// XAt 返回柱位置对应的左边界像素 x。
func (vp Viewport) XAt(pos float32) int {
	return vp.Bounds.Min.X + int(math.Round(float64(pos)*float64(vp.BarWidth+vp.Gap)))
}

// Height 返回数值对应的像素高度。
func (vp Viewport) Height(value int) int {
	if value <= 0 || vp.MaxValue <= 0 {
		return 0
	}

	h := value * vp.Bounds.Dy() / vp.MaxValue
	if h < 1 {
		h = 1
	}
	if h > vp.Bounds.Dy() {
		h = vp.Bounds.Dy()
	}
	return h
}

// BarRectAt 返回柱子在世界位置 pos、数值 value 下的屏幕矩形。
func (vp Viewport) BarRectAt(pos float32, value int) image.Rectangle {
	h := vp.Height(value)
	x := vp.XAt(pos)
	return image.Rect(
		x,
		vp.Bounds.Max.Y-h,
		x+vp.BarWidth,
		vp.Bounds.Max.Y,
	)
}

// WorldToScreen 将世界坐标（柱位置、数值）映射为屏幕像素。
func (vp Viewport) WorldToScreen(pos, value float32) (x, y float32) {
	step := float32(vp.BarWidth + vp.Gap)
	x = float32(vp.Bounds.Min.X) + pos*step
	y = float32(vp.Bounds.Max.Y)
	if vp.MaxValue > 0 {
		y -= value / float32(vp.MaxValue) * float32(vp.Bounds.Dy())
	}
	return x, y
}

// ScreenToWorld 将屏幕像素逆映射为世界坐标（柱位置、数值）。
func (vp Viewport) ScreenToWorld(x, y float32) (pos, value float32) {
	if step := float32(vp.BarWidth + vp.Gap); step != 0 {
		pos = (x - float32(vp.Bounds.Min.X)) / step
	}
	if vp.MaxValue > 0 && vp.Bounds.Dy() > 0 {
		value = (float32(vp.Bounds.Max.Y) - y) / float32(vp.Bounds.Dy()) * float32(vp.MaxValue)
	}
	return pos, value
}

// HitTestBar 返回屏幕点命中的柱子下标；未命中返回 NoBar。
func (vp Viewport) HitTestBar(p image.Point, values []int) int {
	if !p.In(vp.Bounds) {
		return NoBar
	}
	for i, v := range values {
		if p.In(vp.BarRectAt(float32(i), v)) {
			return i
		}
	}
	return NoBar
}
