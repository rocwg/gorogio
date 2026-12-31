// Package draw 提供与具体业务无关的基础绘制图元。
package draw

import (
	"image"
	"image/color"

	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
)

// FillRect 使用纯色填充矩形区域。
func FillRect(ops *op.Ops, r image.Rectangle, col color.NRGBA) {
	defer clip.Rect{Min: r.Min, Max: r.Max}.Push(ops).Pop()
	paint.Fill(ops, col)
}
