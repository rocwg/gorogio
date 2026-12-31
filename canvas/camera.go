package canvas

import (
	"image"
	"math"

	"gioui.org/f32"
)

const (
	// DefaultMinZoom 相机最小缩放，1 表示适应当前画布。
	DefaultMinZoom = 1
	// DefaultMaxZoom 相机最大缩放。
	DefaultMaxZoom = 8
	// wheelZoomSensitivity 滚轮缩放灵敏度；每格滚轮约缩放 1.24 倍。
	wheelZoomSensitivity = 0.0018
)

// WheelZoomFactor 将 Gio 滚轮增量换算为相机缩放因子。
func WheelZoomFactor(scrollY float32) float32 {
	if scrollY == 0 || math.IsNaN(float64(scrollY)) || math.IsInf(float64(scrollY), 0) {
		return 1
	}
	return float32(math.Exp(-float64(scrollY) * wheelZoomSensitivity))
}

// Camera 二维画布相机：将内容坐标缩放并平移到屏幕坐标。
//
// 坐标关系：screen = world*Zoom + Offset。
// 零值等价于 NewCamera() 的默认缩放与范围。
type Camera struct {
	Zoom    float32
	Offset  f32.Point
	MinZoom float32
	MaxZoom float32
}

// NewCamera 创建默认相机（1x 适应视图，最大 8x）。
func NewCamera() Camera {
	return Camera{
		Zoom:    1,
		MinZoom: DefaultMinZoom,
		MaxZoom: DefaultMaxZoom,
	}
}

// ZoomValue 返回实际生效的缩放，零值按 1 处理。
func (c Camera) ZoomValue() float32 {
	if c.Zoom <= 0 || math.IsNaN(float64(c.Zoom)) || math.IsInf(float64(c.Zoom), 0) {
		return 1
	}
	return c.Zoom
}

// IsDefault 相机是否处于未缩放、未平移状态。
func (c Camera) IsDefault() bool {
	return c.ZoomValue() == 1 && c.Offset == (f32.Point{})
}

// Reset 恢复为适应视图。
func (c *Camera) Reset() {
	c.Zoom = 1
	c.Offset = f32.Point{}
}

// WorldToScreen 将内容坐标映射为屏幕坐标。
func (c Camera) WorldToScreen(p f32.Point) f32.Point {
	return p.Mul(c.ZoomValue()).Add(c.Offset)
}

// ScreenToWorld 将屏幕坐标逆映射为内容坐标。
func (c Camera) ScreenToWorld(p f32.Point) f32.Point {
	return p.Sub(c.Offset).Mul(1 / c.ZoomValue())
}

// Affine 返回与相机等效的 Gio 变换。
func (c Camera) Affine() f32.Affine2D {
	z := c.ZoomValue()
	return f32.NewAffine2D(z, 0, c.Offset.X, 0, z, c.Offset.Y)
}

// Pan 按屏幕像素平移相机。
func (c *Camera) Pan(delta f32.Point) {
	c.Offset = c.Offset.Add(delta)
}

// ZoomAt 以屏幕锚点为中心缩放，保持锚点下的内容坐标不动。
func (c *Camera) ZoomAt(anchor f32.Point, factor float32) {
	if factor <= 0 || math.IsNaN(float64(factor)) || math.IsInf(float64(factor), 0) {
		return
	}
	minZoom, maxZoom := c.zoomRange()
	oldZoom := c.ZoomValue()
	nextZoom := clampFloat32(oldZoom*factor, minZoom, maxZoom)
	if nextZoom == oldZoom {
		return
	}

	ratio := nextZoom / oldZoom
	c.Offset = anchor.Sub(anchor.Sub(c.Offset).Mul(ratio))
	c.Zoom = nextZoom
}

// Clamp 约束相机，使内容布局在视口内保持可见。
//
// 内容小于视口时居中；内容大于视口时允许平移但不露出视口外的空白。
func (c *Camera) Clamp(view, content image.Rectangle) {
	if view.Dx() <= 0 || view.Dy() <= 0 || content.Dx() <= 0 || content.Dy() <= 0 {
		return
	}

	minZoom, maxZoom := c.zoomRange()
	zoom := clampFloat32(c.ZoomValue(), minZoom, maxZoom)
	c.Zoom = zoom

	c.Offset.X = clampAxis(
		float64(c.Offset.X),
		float64(content.Min.X)*float64(zoom),
		float64(content.Dx())*float64(zoom),
		float64(view.Min.X),
		float64(view.Dx()),
	)
	c.Offset.Y = clampAxis(
		float64(c.Offset.Y),
		float64(content.Min.Y)*float64(zoom),
		float64(content.Dy())*float64(zoom),
		float64(view.Min.Y),
		float64(view.Dy()),
	)
}

func (c Camera) zoomRange() (minZoom, maxZoom float32) {
	minZoom, maxZoom = c.MinZoom, c.MaxZoom
	if minZoom <= 0 {
		minZoom = DefaultMinZoom
	}
	if maxZoom <= 0 {
		maxZoom = DefaultMaxZoom
	}
	if minZoom > maxZoom {
		minZoom = maxZoom
	}
	return minZoom, maxZoom
}

func clampAxis(offset, contentMin, contentLen, viewMin, viewLen float64) float32 {
	if contentLen <= viewLen {
		return float32(viewMin + (viewLen-contentLen)/2 - contentMin)
	}
	minOffset := viewMin + viewLen - (contentMin + contentLen)
	maxOffset := viewMin - contentMin
	return float32(clampFloat64(offset, minOffset, maxOffset))
}

func clampFloat32(v, minV, maxV float32) float32 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}

func clampFloat64(v, minV, maxV float64) float64 {
	if v < minV {
		return minV
	}
	if v > maxV {
		return maxV
	}
	return v
}
