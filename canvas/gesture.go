package canvas

import "gioui.org/f32"

// DefaultDragThreshold 判定进入拖动状态的最小位移（像素）。
const DefaultDragThreshold = 4

// DragGesture 区分画布上的点击与拖动。
//
// Press 记录起点；Move 超过阈值后返回平移增量；Release 返回是否为未拖动的点击。
type DragGesture struct {
	Threshold float32

	pressPos f32.Point
	lastPos  f32.Point
	pressed  bool
	dragging bool
}

// Press 开始一次按下手势。
func (g *DragGesture) Press(pos f32.Point) {
	g.pressed = true
	g.dragging = false
	g.pressPos = pos
	g.lastPos = pos
}

// Move 更新指针位置。进入拖动后返回本次应平移的屏幕像素增量。
func (g *DragGesture) Move(pos f32.Point) (delta f32.Point, dragging bool) {
	if !g.pressed {
		return f32.Point{}, false
	}
	if !g.dragging {
		threshold := g.Threshold
		if threshold <= 0 {
			threshold = DefaultDragThreshold
		}
		total := pos.Sub(g.pressPos)
		if total.X*total.X+total.Y*total.Y < threshold*threshold {
			return f32.Point{}, false
		}
		g.dragging = true
		g.lastPos = pos
		return total, true
	}

	delta = pos.Sub(g.lastPos)
	g.lastPos = pos
	return delta, true
}

// Release 结束手势，并返回是否应作为点击处理。
func (g *DragGesture) Release() (clicked bool) {
	clicked = g.pressed && !g.dragging
	g.pressed = false
	g.dragging = false
	return clicked
}

// Cancel 取消当前手势。
func (g *DragGesture) Cancel() {
	g.pressed = false
	g.dragging = false
}

// Dragging 是否处于拖动中。
func (g DragGesture) Dragging() bool {
	return g.dragging
}
