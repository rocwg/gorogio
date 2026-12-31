package canvas

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

func TestCameraControllerScrollZoomAndBounds(t *testing.T) {
	c := NewCameraController()
	bounds := image.Rect(0, 0, 200, 100)
	c.SetBounds(bounds, bounds)
	anchor := f32.Pt(100, 50)

	events := c.HandleEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: anchor,
		Scroll:   f32.Pt(0, -120),
	})
	if len(events) != 1 || events[0].Kind != CameraHover || events[0].Position != anchor {
		t.Fatalf("scroll events = %+v, want hover at %v", events, anchor)
	}
	if c.ZoomValue() <= 1 {
		t.Fatalf("zoom after wheel = %v, want > 1", c.ZoomValue())
	}

	c.HandleEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: anchor,
		Scroll:   f32.Pt(0, -3000),
	})
	if c.ZoomValue() != DefaultMaxZoom {
		t.Fatalf("zoom after huge wheel = %v, want %v", c.ZoomValue(), DefaultMaxZoom)
	}

	c.HandleEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: anchor,
		Scroll:   f32.Pt(0, 3000),
	})
	if !c.IsDefault() {
		t.Fatalf("camera after zooming out = %+v, want default", c)
	}

	events = c.HandleEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: anchor,
		Scroll:   f32.Pt(0, 0),
	})
	if len(events) != 1 || events[0].Kind != CameraHover || !c.IsDefault() {
		t.Fatalf("zero scroll: events=%+v camera=%+v", events, c)
	}
}

func TestCameraControllerClickDragAndCancel(t *testing.T) {
	c := NewCameraController()
	bounds := image.Rect(0, 0, 400, 300)
	c.SetBounds(bounds, bounds)
	start := f32.Pt(150, 120)

	c.HandleEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: start,
		Scroll:   f32.Pt(0, -120),
	})
	if c.ZoomValue() <= 1 {
		t.Fatalf("zoom = %v, want > 1 before drag test", c.ZoomValue())
	}

	if events := c.HandleEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: start,
	}); len(events) != 0 {
		t.Fatalf("press events = %+v, want none", events)
	}
	events := c.HandleEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: start,
	})
	if len(events) != 2 ||
		events[0].Kind != CameraClick || events[0].Position != start ||
		events[1].Kind != CameraHover || events[1].Position != start {
		t.Fatalf("click events = %+v, want click then hover at %v", events, start)
	}

	if events := c.HandleEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: start,
	}); len(events) != 0 {
		t.Fatalf("secondary press events = %+v, want none", events)
	}
	events = c.HandleEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: start,
	})
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("release after ignored press = %+v, want hover only", events)
	}

	before := c.Offset
	c.HandleEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: start,
	})
	moved := start.Add(f32.Pt(24, 12))
	events = c.HandleEvent(pointer.Event{
		Kind:     pointer.Drag,
		Source:   pointer.Mouse,
		Position: moved,
	})
	if len(events) != 1 || events[0].Kind != CameraHover || events[0].Position != moved {
		t.Fatalf("drag events = %+v, want hover at %v", events, moved)
	}
	after := c.Offset
	if !almostEqual(after.X-before.X, 24) || !almostEqual(after.Y-before.Y, 12) {
		t.Fatalf("offset delta = %v, want (24, 12)", after.Sub(before))
	}
	events = c.HandleEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: moved,
	})
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("release after drag = %+v, want hover only", events)
	}

	c.HandleEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: start,
	})
	events = c.HandleEvent(pointer.Event{Kind: pointer.Cancel})
	if len(events) != 1 || events[0].Kind != CameraLeave {
		t.Fatalf("cancel events = %+v, want leave", events)
	}
	events = c.HandleEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: start,
	})
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("release after cancel = %+v, want hover only", events)
	}

	events = c.HandleEvent(pointer.Event{Kind: pointer.Leave})
	if len(events) != 1 || events[0].Kind != CameraLeave {
		t.Fatalf("leave events = %+v, want leave", events)
	}
}

func TestCameraControllerSetBoundsAndReset(t *testing.T) {
	c := NewCameraController()
	view := image.Rect(0, 0, 200, 100)
	content := image.Rect(0, 0, 200, 100)

	c.Zoom = 2
	c.Offset = f32.Pt(30, 30)
	c.SetBounds(view, content)
	if c.Offset != (f32.Point{}) {
		t.Fatalf("clamped offset = %v, want 0,0", c.Offset)
	}

	c.Zoom = 8
	c.Offset = f32.Pt(-9999, -9999)
	c.SetBounds(view, content)
	if c.Offset != f32.Pt(-1400, -700) {
		t.Fatalf("cover clamped offset = %v, want (-1400, -700)", c.Offset)
	}

	c.Reset()
	if !c.IsDefault() {
		t.Fatalf("camera after reset = %+v, want default", c)
	}

	c.Zoom = 1
	c.Offset = f32.Pt(20, -10)
	c.SetBounds(view, image.Rect(50, 25, 150, 75))
	if c.Offset != (f32.Point{}) {
		t.Fatalf("centered offset = %v, want 0,0", c.Offset)
	}
}

func TestCameraControllerUpdateViaRouter(t *testing.T) {
	c := NewCameraController()
	bounds := image.Rect(0, 0, 300, 200)
	c.SetBounds(bounds, bounds)

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(300, 200)}.Push(&ops)
	event.Op(&ops, c.Tag())
	area.Pop()

	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(300, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
		Source:      r.Source(),
	}
	var events []CameraEvent
	collect := func(ev CameraEvent) {
		events = append(events, ev)
	}
	c.Update(gtx, collect)
	r.Frame(&ops)
	events = events[:0]
	c.Update(gtx, collect)
	events = events[:0]

	center := f32.Pt(150, 100)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: center})
	c.Update(gtx, collect)
	if len(events) == 0 {
		t.Fatal("routed Move produced no events")
	}
	for _, ev := range events {
		if ev.Kind != CameraHover || ev.Position != center {
			t.Fatalf("routed Move events = %+v, want hover at %v", events, center)
		}
	}

	events = events[:0]
	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Source:   pointer.Mouse,
		Position: center,
		Scroll:   f32.Pt(0, -120),
	})
	c.Update(gtx, collect)
	if c.ZoomValue() <= 1 {
		t.Fatalf("zoom after routed scroll = %v, want > 1", c.ZoomValue())
	}
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("scroll events = %+v, want hover", events)
	}

	events = events[:0]
	before := c.Offset
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: center,
	})
	c.Update(gtx, collect)
	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: center.Add(f32.Pt(24, 12)),
	})
	c.Update(gtx, collect)
	after := c.Offset
	if !almostEqual(after.X-before.X, 24) || !almostEqual(after.Y-before.Y, 12) {
		t.Fatalf("offset delta after routed drag = %v, want (24, 12)", after.Sub(before))
	}
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("drag events = %+v, want hover", events)
	}

	events = events[:0]
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: center,
	})
	c.Update(gtx, collect)
	if len(events) != 1 || events[0].Kind != CameraHover {
		t.Fatalf("release after routed drag = %+v, want hover only", events)
	}

	events = events[:0]
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: center,
	})
	c.Update(gtx, collect)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: center,
	})
	c.Update(gtx, collect)
	if len(events) != 2 ||
		events[0].Kind != CameraClick || events[0].Position != center ||
		events[1].Kind != CameraHover || events[1].Position != center {
		t.Fatalf("routed click events = %+v, want click then hover at %v", events, center)
	}
}
