package main

import (
	"image"
	"math"
)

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
