package canvas

import "image"

// NoCell 表示未命中任何网格单元的下标。
const NoCell = -1

// GridViewport 将规则网格映射到屏幕像素。
//
// 所有参数均为像素，DPI 换算由调用方在构造前完成。
type GridViewport struct {
	Bounds   image.Rectangle
	CellSize int
	Gap      int
	Cols     int
	Rows     int
}

// FitGrid 在可用区域内计算居中的正方形网格视口。
//
// 单元与间距无法容纳至少 1px 单元时返回 false。
func FitGrid(bounds image.Rectangle, cols, rows, gap int) (GridViewport, bool) {
	if cols <= 0 || rows <= 0 || bounds.Dx() <= 0 || bounds.Dy() <= 0 {
		return GridViewport{}, false
	}
	if gap < 0 {
		gap = 0
	}

	cell := min(
		(bounds.Dx()-gap*(cols-1))/cols,
		(bounds.Dy()-gap*(rows-1))/rows,
	)
	if cell < 1 {
		gap = 0
		cell = min(bounds.Dx()/cols, bounds.Dy()/rows)
	}
	if cell < 1 {
		return GridViewport{}, false
	}

	width := cell*cols + gap*(cols-1)
	height := cell*rows + gap*(rows-1)
	minX := bounds.Min.X + (bounds.Dx()-width)/2
	minY := bounds.Min.Y + (bounds.Dy()-height)/2

	return GridViewport{
		Bounds:   image.Rect(minX, minY, minX+width, minY+height),
		CellSize: cell,
		Gap:      gap,
		Cols:     cols,
		Rows:     rows,
	}, true
}

// Valid 返回视口是否可用于绘制与命中测试。
func (vp GridViewport) Valid() bool {
	return vp.Cols > 0 && vp.Rows > 0 && vp.CellSize > 0
}

// ValidCell 返回单元下标是否在当前网格内。
func (vp GridViewport) ValidCell(index int) bool {
	return vp.Valid() && index >= 0 && index < vp.Cols*vp.Rows
}

// CellRect 返回指定行列单元的屏幕矩形。
func (vp GridViewport) CellRect(col, row int) image.Rectangle {
	if !vp.Valid() || col < 0 || col >= vp.Cols || row < 0 || row >= vp.Rows {
		return image.Rectangle{}
	}
	x := vp.Bounds.Min.X + col*(vp.CellSize+vp.Gap)
	y := vp.Bounds.Min.Y + row*(vp.CellSize+vp.Gap)
	return image.Rect(x, y, x+vp.CellSize, y+vp.CellSize)
}

// CellRectAt 返回线性下标对应单元的屏幕矩形。
func (vp GridViewport) CellRectAt(index int) image.Rectangle {
	if !vp.ValidCell(index) {
		return image.Rectangle{}
	}
	return vp.CellRect(index%vp.Cols, index/vp.Cols)
}

// HitTest 返回屏幕点命中的单元下标；未命中返回 NoCell。
func (vp GridViewport) HitTest(p image.Point) int {
	if !vp.Valid() || !p.In(vp.Bounds) {
		return NoCell
	}

	stride := vp.CellSize + vp.Gap
	dx := p.X - vp.Bounds.Min.X
	dy := p.Y - vp.Bounds.Min.Y
	col := dx / stride
	row := dy / stride
	if col < 0 || col >= vp.Cols || row < 0 || row >= vp.Rows {
		return NoCell
	}
	if dx-col*stride >= vp.CellSize || dy-row*stride >= vp.CellSize {
		return NoCell
	}

	return row*vp.Cols + col
}
