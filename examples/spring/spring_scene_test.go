package main

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/examples/internal/scene"
	"github.com/rocwg/gorogio/style"
)

func springTestGtxAt(now time.Time, size image.Point) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func renderSpringScene(t *testing.T, s *SpringScene, th *style.Theme, size image.Point) {
	t.Helper()
	gtx := springTestGtxAt(time.Unix(100, 0), size)
	dims := s.Element(th)(gtx)
	if dims.Size != size {
		t.Fatalf("scene dims = %v, want %v", dims.Size, size)
	}
	if !s.viewport.Valid {
		t.Fatal("viewport not initialized after render")
	}
}

func springMassScreen(s *SpringScene, index int) f32.Point {
	return s.worldToScreen(s.sim.bodies[index].pos)
}

func TestSpringSceneInitialState(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()

	if s.Name() != "spring" {
		t.Fatalf("name = %q, want spring", s.Name())
	}
	if s.playButton.Text() != "播放" || s.playButton.Disabled() {
		t.Fatalf("play button = %q disabled=%v", s.playButton.Text(), s.playButton.Disabled())
	}
	if got := s.speedButton.Text(); got != "速度 1x" {
		t.Fatalf("speed button = %q, want 速度 1x", got)
	}
	if !s.resetButton.Disabled() {
		t.Fatal("reset button should be disabled in initial state")
	}
	if got := s.statusText(); got != "连续模拟 · 固定步长 120 Hz，点击「播放」或拖动质点开始" {
		t.Fatalf("initial status = %q", got)
	}
	if got := s.inspectText(); got != "拖动质点改变形状并释放 · 滚轮缩放 · 拖动空白平移" {
		t.Fatalf("initial inspect = %q", got)
	}
	wantStats := []string{"模拟 0.00s", "动能 0.0", "弹性势能 0.0"}
	gotStats := s.statsLabels()
	if len(gotStats) != len(wantStats) {
		t.Fatalf("stats count = %d, want %d", len(gotStats), len(wantStats))
	}
	for i := range wantStats {
		if gotStats[i] != wantStats[i] {
			t.Fatalf("stats[%d] = %q, want %q", i, gotStats[i], wantStats[i])
		}
	}

	if s.hitTestMass(f32.Pt(40, 40)) != springNoMass {
		t.Fatal("hit test before first render should miss")
	}
	renderSpringScene(t, s, th, image.Pt(800, 600))
	for i := range s.sim.bodies {
		if got := s.hitTestMass(springMassScreen(s, i)); got != i {
			t.Fatalf("hit test mass %d = %d, want %d", i, got, i)
		}
	}
	empty := s.worldToScreen(vec2{X: 0.5, Y: 6.5})
	if got := s.hitTestMass(empty); got != springNoMass {
		t.Fatalf("hit test empty = %d, want -1", got)
	}
	if got := s.inspectText(); !strings.HasPrefix(got, "拖动质点") {
		t.Fatalf("inspect after render = %q", got)
	}
}

func TestSpringSceneClockPlayPauseSpeedReset(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))

	t0 := time.Unix(100, 0)
	s.Update(springTestGtxAt(t0, image.Pt(800, 600)))
	if s.playing || s.sim.steps != 0 || s.sim.elapsed != 0 {
		t.Fatalf("after initial frame: playing=%v steps=%d elapsed=%v", s.playing, s.sim.steps, s.sim.elapsed)
	}

	s.togglePlay()
	if !s.playing {
		t.Fatal("togglePlay should start playing")
	}
	s.Update(springTestGtxAt(t0.Add(25*time.Millisecond), image.Pt(800, 600)))
	if s.sim.steps != 3 || !almostEqual(s.sim.elapsed, 0.025, 1e-9) {
		t.Fatalf("after 25ms: steps=%d elapsed=%v, want 3/0.025", s.sim.steps, s.sim.elapsed)
	}
	if s.playButton.Text() != "暂停" {
		t.Fatalf("playing play button = %q, want 暂停", s.playButton.Text())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "播放中 · 模拟时间 ") || !strings.HasSuffix(got, " · 速度 1x") {
		t.Fatalf("playing status = %q", got)
	}
	if s.resetButton.Disabled() {
		t.Fatal("reset button should be enabled while playing")
	}

	s.cycleSpeed()
	if s.clock.Speed() != 2 {
		t.Fatalf("speed after first cycle = %v, want 2", s.clock.Speed())
	}
	s.Update(springTestGtxAt(t0.Add(50*time.Millisecond), image.Pt(800, 600)))
	if s.sim.steps != 9 || !almostEqual(s.sim.elapsed, 0.075, 1e-9) {
		t.Fatalf("after 2x 25ms: steps=%d elapsed=%v, want 9/0.075", s.sim.steps, s.sim.elapsed)
	}
	if got := s.speedButton.Text(); got != "速度 2x" {
		t.Fatalf("speed button = %q, want 速度 2x", got)
	}

	s.cycleSpeed()
	if s.clock.Speed() != 4 {
		t.Fatalf("speed after second cycle = %v, want 4", s.clock.Speed())
	}
	s.cycleSpeed()
	if s.clock.Speed() != 1 {
		t.Fatalf("speed after third cycle = %v, want 1", s.clock.Speed())
	}
	s.syncButtons()
	if got := s.speedButton.Text(); got != "速度 1x" {
		t.Fatalf("wrapped speed button = %q, want 速度 1x", got)
	}

	s.togglePlay()
	s.Update(springTestGtxAt(t0.Add(120*time.Millisecond), image.Pt(800, 600)))
	if s.playing || s.sim.steps != 9 {
		t.Fatalf("after pause: playing=%v steps=%d, want false/9", s.playing, s.sim.steps)
	}
	if s.playButton.Text() != "播放" {
		t.Fatalf("paused play button = %q, want 播放", s.playButton.Text())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "已暂停 · 模拟时间 ") || !strings.HasSuffix(got, " · 速度 1x") {
		t.Fatalf("paused status = %q", got)
	}

	s.cycleSpeed() // 1x -> 2x
	s.reset()
	s.Update(springTestGtxAt(t0.Add(160*time.Millisecond), image.Pt(800, 600)))
	if !s.sim.isInitial() || s.sim.steps != 0 || s.sim.elapsed != 0 {
		t.Fatalf("after reset: initial=%v steps=%d elapsed=%v", s.sim.isInitial(), s.sim.steps, s.sim.elapsed)
	}
	if s.playing || s.clock.Speed() != 2 {
		t.Fatalf("after reset: playing=%v speed=%v, want false/2", s.playing, s.clock.Speed())
	}
	if !s.resetButton.Disabled() {
		t.Fatal("reset should be disabled again after reset")
	}
	if got := s.speedButton.Text(); got != "速度 2x" {
		t.Fatalf("speed after reset = %q, want 速度 2x", got)
	}
}

func TestSpringSceneFrameDeltaCapAndSpeedScaling(t *testing.T) {
	s := NewSpringScene()
	t0 := time.Unix(100, 0)
	gtx0 := springTestGtxAt(t0, image.Pt(800, 600))
	s.Update(gtx0)
	s.togglePlay()

	// 2 秒真实间隔应被截断到 100ms，避免卡顿后一次积分过多。
	s.Update(springTestGtxAt(t0.Add(2*time.Second), image.Pt(800, 600)))
	if s.sim.steps != 12 || !almostEqual(s.sim.elapsed, 0.1, 1e-9) {
		t.Fatalf("after capped 2s: steps=%d elapsed=%v, want 12/0.1", s.sim.steps, s.sim.elapsed)
	}

	s.cycleSpeed() // 2x
	s.Update(springTestGtxAt(t0.Add(2*time.Second+25*time.Millisecond), image.Pt(800, 600)))
	if s.sim.steps != 18 || !almostEqual(s.sim.elapsed, 0.15, 1e-9) {
		t.Fatalf("after 2x 25ms: steps=%d elapsed=%v, want 18/0.15", s.sim.steps, s.sim.elapsed)
	}
}

func TestSpringSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := springTestGtxAt(time.Unix(100, 0), image.Pt(800, 600))
	gtx.Source = r.Source()
	gtx.Ops = &ops
	s.handleCanvasInput(gtx)
	r.Frame(&ops)

	target := 2
	screen := springMassScreen(s, target)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: screen})
	s.handleCanvasInput(gtx)
	if s.hovered != target {
		t.Fatalf("hovered after Move = %d, want %d", s.hovered, target)
	}
	if got := s.inspectText(); !strings.HasPrefix(got, "悬停质点 #3") {
		t.Fatalf("hover inspect = %q", got)
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	if s.dragMass != target || s.sim.pinned != target {
		t.Fatalf("after Press: drag=%d pinned=%d, want %d", s.dragMass, s.sim.pinned, target)
	}
	if !strings.HasPrefix(s.statusText(), "拖动质点 #3") {
		t.Fatalf("drag status = %q", s.statusText())
	}

	targetWorld := vec2{X: 2.5, Y: 3.0}
	targetScreen := s.worldToScreen(targetWorld)
	// Router 会把按下状态的 Move 转成 Drag 再派发。
	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: targetScreen,
	})
	s.handleCanvasInput(gtx)
	body := s.sim.bodies[target]
	if !almostEqual(body.pos.X, targetWorld.X, 2e-3) || !almostEqual(body.pos.Y, targetWorld.Y, 2e-3) {
		t.Fatalf("dragged body pos = %+v, want ≈%+v", body.pos, targetWorld)
	}
	if s.camera.Offset != (f32.Point{}) {
		t.Fatalf("dragging mass should not pan camera: offset=%v", s.camera.Offset)
	}
	if !strings.HasPrefix(s.inspectText(), "拖动质点 #3") {
		t.Fatalf("drag inspect = %q", s.inspectText())
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: targetScreen,
	})
	s.handleCanvasInput(gtx)
	if s.dragMass != springNoMass || s.sim.pinned != -1 {
		t.Fatalf("after Release: drag=%d pinned=%d", s.dragMass, s.sim.pinned)
	}
	if body := s.sim.bodies[target]; !almostEqual(body.pos.X, targetWorld.X, 2e-3) || body.vel != (vec2{}) {
		t.Fatalf("released body state = %+v, want pos≈%+v vel=0", body, targetWorld)
	}

	// 空白处滚轮缩放后，再拖动空白处应平移相机。
	anchorScreen := s.worldToScreen(s.sim.anchor)
	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Source:   pointer.Mouse,
		Position: anchorScreen,
		Scroll:   f32.Pt(0, -120),
	})
	s.handleCanvasInput(gtx)
	if s.camera.ZoomValue() <= 1 {
		t.Fatalf("camera zoom after Scroll = %v, want > 1", s.camera.ZoomValue())
	}

	emptyWorld := vec2{X: 4.0, Y: 2.5}
	emptyScreen := s.worldToScreen(emptyWorld)
	if hit := s.hitTestMass(emptyScreen); hit != springNoMass {
		t.Fatalf("expected empty point to miss, hit mass %d", hit)
	}
	beforeOffset := s.camera.Offset
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: emptyScreen,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: emptyScreen.Add(f32.Pt(24, 12)),
	})
	s.handleCanvasInput(gtx)
	afterOffset := s.camera.Offset
	if afterOffset.X <= beforeOffset.X || afterOffset.Y <= beforeOffset.Y {
		t.Fatalf("offset after background Drag = %v, want > %v", afterOffset, beforeOffset)
	}
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: emptyScreen.Add(f32.Pt(24, 12)),
	})
	s.handleCanvasInput(gtx)
	if s.dragMass != springNoMass || s.sim.pinned != -1 {
		t.Fatal("background drag should not pin a mass")
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != springNoMass {
		t.Fatalf("hovered after routed Leave = %d, want -1", s.hovered)
	}
}

func TestSpringSceneDragContinuesOutsideCanvas(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := springTestGtxAt(time.Unix(100, 0), image.Pt(800, 600))
	gtx.Source = r.Source()
	gtx.Ops = &ops
	s.handleCanvasInput(gtx)
	r.Frame(&ops)

	target := 2
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: springMassScreen(s, target),
	})
	s.handleCanvasInput(gtx)
	if s.dragMass != target || s.sim.pinned != target {
		t.Fatalf("after Press: drag=%d pinned=%d, want %d", s.dragMass, s.sim.pinned, target)
	}

	outside := f32.Pt(900, -80)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: outside})
	s.handleCanvasInput(gtx)
	if s.dragMass != target || s.sim.pinned != target {
		t.Fatalf("leaving canvas ended drag: drag=%d pinned=%d", s.dragMass, s.sim.pinned)
	}
	body := s.sim.bodies[target]
	margin := springBodyRadius + 0.08
	if !almostEqual(body.pos.X, springWorldWidth-margin, 2e-3) || !almostEqual(body.pos.Y, margin, 2e-3) {
		t.Fatalf("outside drag pos = %+v, want clamped (%.2f, %.2f)", body.pos, springWorldWidth-margin, margin)
	}
	if s.camera.Offset != (f32.Point{}) {
		t.Fatalf("outside drag should not pan camera: offset=%v", s.camera.Offset)
	}

	r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: outside})
	s.handleCanvasInput(gtx)
	if s.dragMass != springNoMass || s.sim.pinned != -1 {
		t.Fatalf("after outside Release: drag=%d pinned=%d", s.dragMass, s.sim.pinned)
	}
}

func TestSpringSceneDragWhilePlayingPinsMass(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))
	t0 := time.Unix(100, 0)

	s.Update(springTestGtxAt(t0, image.Pt(800, 600)))
	s.togglePlay()
	s.Update(springTestGtxAt(t0.Add(25*time.Millisecond), image.Pt(800, 600)))
	if s.sim.steps != 3 {
		t.Fatalf("steps before drag = %d, want 3", s.sim.steps)
	}

	target := 0
	screen := springMassScreen(s, target)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	if s.dragMass != target || s.sim.pinned != target {
		t.Fatalf("press: drag=%d pinned=%d, want %d", s.dragMass, s.sim.pinned, target)
	}
	dragWorld := vec2{X: 4.2, Y: 3.5}
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Drag,
		Source:   pointer.Mouse,
		Position: s.worldToScreen(dragWorld),
	})
	pinnedPos := s.sim.bodies[target].pos
	otherBefore := s.sim.bodies[1].pos

	s.Update(springTestGtxAt(t0.Add(50*time.Millisecond), image.Pt(800, 600)))
	if s.sim.steps != 6 {
		t.Fatalf("steps after drag frame = %d, want 6", s.sim.steps)
	}
	if s.sim.bodies[target].pos != pinnedPos {
		t.Fatalf("pinned body moved during clock advance: %+v vs %+v", s.sim.bodies[target].pos, pinnedPos)
	}
	if s.sim.bodies[1].pos == otherBefore {
		t.Fatal("unpinned body should still advance while another body is dragged")
	}
	if s.dragMass != target || !s.playing {
		t.Fatalf("drag/playing = %d/%v, want %d/true", s.dragMass, s.playing, target)
	}

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: s.worldToScreen(dragWorld),
	})
	if s.dragMass != springNoMass || s.sim.pinned != -1 {
		t.Fatalf("after release: drag=%d pinned=%d", s.dragMass, s.sim.pinned)
	}
	beforeNext := s.sim.bodies[target].pos
	s.Update(springTestGtxAt(t0.Add(75*time.Millisecond), image.Pt(800, 600)))
	if s.sim.bodies[target].pos == beforeNext {
		t.Fatal("released body should move again on next clock advance")
	}
}

func TestSpringScenePointerCancelAndSecondaryPress(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))

	target := 1
	screen := springMassScreen(s, target)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: screen,
	})
	if s.dragMass != springNoMass || s.sim.pinned != -1 {
		t.Fatalf("secondary press started drag: drag=%d pinned=%d", s.dragMass, s.sim.pinned)
	}

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	if s.dragMass != target {
		t.Fatalf("primary press drag = %d, want %d", s.dragMass, target)
	}
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Drag,
		Source:   pointer.Mouse,
		Position: s.worldToScreen(vec2{X: 3.5, Y: 3.0}),
	})
	s.handlePointerEvent(pointer.Event{Kind: pointer.Cancel})
	if s.dragMass != springNoMass || s.sim.pinned != -1 || s.hovered != springNoMass {
		t.Fatalf("after Cancel: drag=%d pinned=%d hovered=%d", s.dragMass, s.sim.pinned, s.hovered)
	}
	if s.sim.bodies[target].vel != (vec2{}) {
		t.Fatalf("body velocity after cancel = %+v, want zero", s.sim.bodies[target].vel)
	}
}

func TestSpringSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()

	cases := []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(700, 700), scale: 1},
		{size: image.Pt(1600, 1200), scale: 2},
	}

	var prev scene.Viewport
	for i, tc := range cases {
		gtx := layout.Context{
			Constraints: layout.Exact(tc.size),
			Metric:      unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			Ops:         new(op.Ops),
		}
		s.Element(th)(gtx)
		if !s.viewport.Valid {
			t.Fatalf("case %d: viewport should be valid", i)
		}
		if i > 0 && s.viewport == prev {
			t.Fatalf("case %d: viewport unchanged after resize/DPI change: %+v", i, s.viewport)
		}
		prev = s.viewport

		for index := range s.sim.bodies {
			screen := springMassScreen(s, index)
			if got := s.hitTestMass(screen); got != index {
				t.Fatalf("case %d (size %v scale %v): hit center of mass %d = %d", i, tc.size, tc.scale, index, got)
			}
		}
		empty := s.worldToScreen(vec2{X: 0.4, Y: 6.5})
		if got := s.hitTestMass(empty); got != springNoMass {
			t.Fatalf("case %d: hit empty point = %d, want -1", i, got)
		}
		world := vec2{X: 3.25, Y: 4.5}
		gotWorld := s.screenToWorld(s.worldToScreen(world))
		if !almostEqual(gotWorld.X, world.X, 2e-3) || !almostEqual(gotWorld.Y, world.Y, 2e-3) {
			t.Fatalf("case %d: world roundtrip = %+v, want ≈%+v", i, gotWorld, world)
		}
	}
}

func TestSpringSceneThemeZoomAndViewportHelpers(t *testing.T) {
	th := style.NewTheme()
	s := NewSpringScene()
	renderSpringScene(t, s, th, image.Pt(800, 600))

	if got := s.themeButton.Text(); got != "深色" {
		t.Fatalf("theme button = %q, want 深色", got)
	}
	if got := s.zoomButton.Text(); got != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("zoom button = %q active=%v", got, s.zoomButton.Active())
	}

	s.toggleTheme()
	s.syncButtons()
	if !th.Palette.IsDark() {
		t.Fatal("theme should be dark after toggle")
	}
	if got := s.themeButton.Text(); got != "浅色" {
		t.Fatalf("theme button in dark = %q, want 浅色", got)
	}

	s.camera.Zoom = 2.5
	s.syncButtons()
	if got := s.zoomButton.Text(); got != "缩放 250%" || !s.zoomButton.Active() {
		t.Fatalf("zoom button zoomed = %q active=%v", got, s.zoomButton.Active())
	}
	s.camera.Reset()
	s.syncButtons()
	if got := s.zoomButton.Text(); got != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("zoom button reset = %q active=%v", got, s.zoomButton.Active())
	}

	if vp := scene.FitViewport(image.Point{}, springWorldWidth, springWorldHeight); vp.Valid {
		t.Fatalf("zero canvas viewport should be invalid: %+v", vp)
	}
	vp := scene.FitViewport(image.Pt(800, 600), springWorldWidth, springWorldHeight)
	if !vp.Valid {
		t.Fatal("viewport for 800x600 should be valid")
	}
	if !almostEqual(vp.Scale, 80, 1e-9) || !almostEqual(vp.Offset.Y, 20, 1e-9) {
		t.Fatalf("viewport fit = %+v, want scale 80 offsetY 20", vp)
	}
	point := vp.ToContent(vec2{X: 5, Y: 1})
	if !almostEqual(float64(point.X), 400, 1e-6) || !almostEqual(float64(point.Y), 100, 1e-6) {
		t.Fatalf("toContent(5,1) = %v, want (400,100)", point)
	}
	back := vp.ToWorld(point)
	if !almostEqual(back.X, 5, 1e-9) || !almostEqual(back.Y, 1, 1e-9) {
		t.Fatalf("toWorld roundtrip = %+v, want (5,1)", back)
	}
	if got := drawSpringChain(springTestGtxAt(time.Time{}, image.Point{}), lightSpringPalette, s.sim, -1, -1, scene.Viewport{}, s.camera.Camera); got.Size != (image.Point{}) {
		t.Fatalf("zero canvas draw dims = %v", got.Size)
	}
}
