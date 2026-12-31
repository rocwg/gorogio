package canvas

import (
	"testing"

	"gioui.org/f32"
)

func TestDragGestureClickWithoutDrag(t *testing.T) {
	var g DragGesture
	g.Press(f32.Pt(10, 10))
	if delta, dragging := g.Move(f32.Pt(12, 11)); dragging || delta != (f32.Point{}) {
		t.Fatalf("small move should not drag: delta=%v dragging=%v", delta, dragging)
	}
	if !g.Release() {
		t.Fatal("release without exceeding threshold should click")
	}
	if g.Release() {
		t.Fatal("second release should not click")
	}
}

func TestDragGestureDragIgnoresClick(t *testing.T) {
	var g DragGesture
	g.Press(f32.Pt(10, 10))
	delta, dragging := g.Move(f32.Pt(20, 10))
	if !dragging || delta != f32.Pt(10, 0) {
		t.Fatalf("threshold crossing = delta %v dragging %v", delta, dragging)
	}
	if !g.Dragging() {
		t.Fatal("gesture should be dragging")
	}
	delta, dragging = g.Move(f32.Pt(23, 14))
	if !dragging || delta != f32.Pt(3, 4) {
		t.Fatalf("continued drag = delta %v dragging %v", delta, dragging)
	}
	if g.Release() {
		t.Fatal("drag release should not click")
	}
}

func TestDragGestureCancelAndThreshold(t *testing.T) {
	g := DragGesture{Threshold: 10}
	g.Press(f32.Pt(0, 0))
	if _, dragging := g.Move(f32.Pt(9, 0)); dragging {
		t.Fatal("movement below custom threshold should not drag")
	}
	g.Cancel()
	if _, dragging := g.Move(f32.Pt(50, 50)); dragging {
		t.Fatal("cancelled gesture should ignore moves")
	}
	if g.Release() {
		t.Fatal("cancelled gesture should not click")
	}
}
