// Package draw 提供与具体业务无关的基础绘制图元。
package draw

import (
	"image"
	"image/color"
	"math"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// FillRect 使用纯色填充矩形区域。
func FillRect(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	defer clip.Rect{Min: r.Min, Max: r.Max}.Push(ops).Pop()
	paint.Fill(ops, col)
}

// StrokeLine 绘制一条带线宽的线段。
func StrokeLine(ops *op.Ops, from, to f32.Point, width float32, col color.NRGBA) {
	if width <= 0 || from == to {
		return
	}
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(from)
	path.LineTo(to)
	paint.FillShape(ops, col, clip.Stroke{
		Path:  path.End(),
		Width: width,
	}.Op())
}

// FillCircle 使用纯色填充圆形。
func FillCircle(ops *op.Ops, center f32.Point, radius float32, col color.NRGBA) {
	if radius <= 0 {
		return
	}
	rect := circleRect(center, radius)
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	paint.FillShape(ops, col, clip.Ellipse(rect).Op(ops))
}

// StrokeCircle 绘制圆形描边。
func StrokeCircle(ops *op.Ops, center f32.Point, radius, width float32, col color.NRGBA) {
	if radius <= 0 || width <= 0 {
		return
	}
	rect := circleRect(center, radius)
	if rect.Dx() <= 0 || rect.Dy() <= 0 {
		return
	}
	paint.FillShape(ops, col, clip.Stroke{
		Path:  clip.Ellipse(rect).Path(ops),
		Width: width,
	}.Op())
}

func circleRect(center f32.Point, radius float32) image.Rectangle {
	return image.Rect(
		int(math.Round(float64(center.X-radius))),
		int(math.Round(float64(center.Y-radius))),
		int(math.Round(float64(center.X+radius))),
		int(math.Round(float64(center.Y+radius))),
	)
}
