package scene

import (
	"image"
	"math"

	"gioui.org/f32"
)

// Vec2 表示二维世界坐标或向量。
type Vec2 struct {
	X float64
	Y float64
}

func (v Vec2) Add(o Vec2) Vec2 {
	return Vec2{X: v.X + o.X, Y: v.Y + o.Y}
}

func (v Vec2) Sub(o Vec2) Vec2 {
	return Vec2{X: v.X - o.X, Y: v.Y - o.Y}
}

func (v Vec2) Mul(s float64) Vec2 {
	return Vec2{X: v.X * s, Y: v.Y * s}
}

func (v Vec2) Dot(o Vec2) float64 {
	return v.X*o.X + v.Y*o.Y
}

func (v Vec2) Length() float64 {
	return math.Hypot(v.X, v.Y)
}

// Viewport 将固定尺寸的世界坐标等比适配并居中到内容区域。
type Viewport struct {
	Scale  float64
	Offset Vec2
	Valid  bool
}

// FitViewport 根据内容尺寸与世界宽高计算适配视口，尺寸无效时返回零值。
func FitViewport(size image.Point, worldWidth, worldHeight float64) Viewport {
	if size.X <= 0 || size.Y <= 0 || worldWidth <= 0 || worldHeight <= 0 {
		return Viewport{}
	}
	scale := math.Min(float64(size.X)/worldWidth, float64(size.Y)/worldHeight)
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return Viewport{}
	}
	return Viewport{
		Scale: scale,
		Offset: Vec2{
			X: (float64(size.X) - worldWidth*scale) / 2,
			Y: (float64(size.Y) - worldHeight*scale) / 2,
		},
		Valid: true,
	}
}

// ToContent 将世界坐标转换为内容本地像素坐标。
func (vp Viewport) ToContent(p Vec2) f32.Point {
	return f32.Pt(
		float32(p.X*vp.Scale+vp.Offset.X),
		float32(p.Y*vp.Scale+vp.Offset.Y),
	)
}

// ToWorld 将内容本地像素坐标转换为世界坐标，无效视口返回零值。
func (vp Viewport) ToWorld(p f32.Point) Vec2 {
	if !vp.Valid || vp.Scale == 0 {
		return Vec2{}
	}
	return Vec2{
		X: (float64(p.X) - vp.Offset.X) / vp.Scale,
		Y: (float64(p.Y) - vp.Offset.Y) / vp.Scale,
	}
}

// Px 将世界长度换算为像素长度。
func (vp Viewport) Px(world float64) float32 {
	return float32(world * vp.Scale)
}

// Rect 将世界坐标矩形换算为取整后的像素矩形。
func (vp Viewport) Rect(x0, y0, x1, y1 float64) image.Rectangle {
	a := vp.ToContent(Vec2{X: x0, Y: y0})
	b := vp.ToContent(Vec2{X: x1, Y: y1})
	return image.Rect(
		int(math.Round(float64(a.X))),
		int(math.Round(float64(a.Y))),
		int(math.Round(float64(b.X))),
		int(math.Round(float64(b.Y))),
	)
}
