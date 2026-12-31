package main

import (
	"image"
	"math"
)

const noBar = -1

// Viewport 将柱子下标与数值映射到屏幕像素。
//
// 世界坐标：x 为柱下标（浮点以支持交换动画），y 为数值 0..MaxValue。
// 所有参数均为像素，DPI 换算由调用方在构造前完成。
type Viewport struct {
	Bounds   image.Rectangle
	Gap      int
	BarWidth int
	MaxValue int
}

func fitViewport(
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

func (vp Viewport) xAt(pos float32) int {
	return vp.Bounds.Min.X + int(math.Round(float64(pos)*float64(vp.BarWidth+vp.Gap)))
}

func (vp Viewport) height(value int) int {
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

func (vp Viewport) barRectAt(pos float32, value int) image.Rectangle {
	h := vp.height(value)
	x := vp.xAt(pos)
	return image.Rect(
		x,
		vp.Bounds.Max.Y-h,
		x+vp.BarWidth,
		vp.Bounds.Max.Y,
	)
}

// worldToScreen 将世界坐标（柱位置、数值）映射为屏幕像素。
func (vp Viewport) worldToScreen(pos, value float32) (x, y float32) {
	step := float32(vp.BarWidth + vp.Gap)
	x = float32(vp.Bounds.Min.X) + pos*step
	y = float32(vp.Bounds.Max.Y)
	if vp.MaxValue > 0 {
		y -= value / float32(vp.MaxValue) * float32(vp.Bounds.Dy())
	}
	return x, y
}

// screenToWorld 将屏幕像素逆映射为世界坐标（柱位置、数值）。
func (vp Viewport) screenToWorld(x, y float32) (pos, value float32) {
	if step := float32(vp.BarWidth + vp.Gap); step != 0 {
		pos = (x - float32(vp.Bounds.Min.X)) / step
	}
	if vp.MaxValue > 0 && vp.Bounds.Dy() > 0 {
		value = (float32(vp.Bounds.Max.Y) - y) / float32(vp.Bounds.Dy()) * float32(vp.MaxValue)
	}
	return pos, value
}

// hitTestBar 返回屏幕点命中的柱子下标；未命中返回 noBar。
func (vp Viewport) hitTestBar(p image.Point, values []int) int {
	if !p.In(vp.Bounds) {
		return noBar
	}
	for i, v := range values {
		if p.In(vp.barRectAt(float32(i), v)) {
			return i
		}
	}
	return noBar
}
