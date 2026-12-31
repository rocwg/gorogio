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

func elevatorTestGtxAt(now time.Time, size image.Point) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func renderElevatorScene(t *testing.T, s *ElevatorScene, th *style.Theme, size image.Point) {
	t.Helper()
	gtx := elevatorTestGtxAt(time.Unix(100, 0), size)
	dims := s.Element(th)(gtx)
	if dims.Size != size {
		t.Fatalf("scene dims = %v, want %v", dims.Size, size)
	}
	if !s.viewport.Valid {
		t.Fatal("viewport not initialized after render")
	}
}

func elevatorFloorScreen(s *ElevatorScene, floor int) f32.Point {
	return s.worldToScreen(elevatorCallButtonPos(floor))
}

func TestElevatorSceneInitialState(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()

	if s.Name() != "elevator" {
		t.Fatalf("name = %q, want elevator", s.Name())
	}
	if s.doorButton.Text() != "开门" || s.doorButton.Disabled() {
		t.Fatalf("door button = %q disabled=%v", s.doorButton.Text(), s.doorButton.Disabled())
	}
	if got := s.speedButton.Text(); got != "速度 1x" {
		t.Fatalf("speed button = %q, want 速度 1x", got)
	}
	if !s.resetButton.Disabled() {
		t.Fatal("reset button should be disabled in initial state")
	}
	if s.themeButton.Text() != "深色" {
		t.Fatalf("theme button = %q, want 深色", s.themeButton.Text())
	}
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("zoom button = %q active=%v", s.zoomButton.Text(), s.zoomButton.Active())
	}
	const initialStatus = "事件驱动状态机 · 点击右侧楼层按钮呼叫电梯，或点击「开门」"
	if got := s.statusText(); got != initialStatus {
		t.Fatalf("initial status = %q, want %q", got, initialStatus)
	}
	const initialInspect = "点击右侧楼层按钮呼叫电梯 · 「开门/关门」手动控制门 · 滚轮缩放 · 拖动空白平移"
	if got := s.inspectText(); got != initialInspect {
		t.Fatalf("initial inspect = %q, want %q", got, initialInspect)
	}
	wantStats := []string{"状态 待机", "位置 1.0F", "请求 0", "已服务 0"}
	gotStats := s.statsLabels()
	if len(gotStats) != len(wantStats) {
		t.Fatalf("stats count = %d, want %d", len(gotStats), len(wantStats))
	}
	for i := range wantStats {
		if gotStats[i] != wantStats[i] {
			t.Fatalf("stats[%d] = %q, want %q", i, gotStats[i], wantStats[i])
		}
	}

	if s.hitTestFloorButton(f32.Pt(40, 40)) != elevatorNoFloor {
		t.Fatal("hit test before first render should miss")
	}
	renderElevatorScene(t, s, th, image.Pt(800, 600))
	for floor := 0; floor < elevatorFloorCount; floor++ {
		if got := s.hitTestFloorButton(elevatorFloorScreen(s, floor)); got != floor {
			t.Fatalf("hit test floor %d = %d, want %d", floor, got, floor)
		}
	}
	empty := s.worldToScreen(vec2{X: 0.5, Y: 6.5})
	if got := s.hitTestFloorButton(empty); got != elevatorNoFloor {
		t.Fatalf("hit test empty = %d, want -1", got)
	}

	s.hovered = 2
	if got := s.inspectText(); got != "悬停 3F 呼叫按钮 · 未呼叫 · 点击登记" {
		t.Fatalf("hover inspect = %q", got)
	}
	s.requestFloor(2)
	if got := s.inspectText(); got != "悬停 3F 呼叫按钮 · 已登记请求 · 点击登记" {
		t.Fatalf("requested hover inspect = %q", got)
	}
}

func TestElevatorSceneClockSpeedCapReset(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()
	renderElevatorScene(t, s, th, image.Pt(800, 600))

	t0 := time.Unix(100, 0)
	size := image.Pt(800, 600)
	s.Update(elevatorTestGtxAt(t0, size))
	if !s.machine.isInitial() || s.clock.Last() != t0 {
		t.Fatalf("after initial frame: initial=%v last=%v", s.machine.isInitial(), s.clock.Last())
	}

	s.requestFloor(2)
	s.syncButtons()
	if s.machine.state != elevatorMovingUp || s.machine.transitions != 1 || s.machine.requestCount() != 1 {
		t.Fatalf("after requestFloor(2): %+v", *s.machine)
	}
	if s.doorButton.Disabled() != true || s.resetButton.Disabled() {
		t.Fatalf("buttons after moving: door disabled=%v reset disabled=%v", s.doorButton.Disabled(), s.resetButton.Disabled())
	}
	if !strings.HasPrefix(s.statusText(), "上行 · 当前 ") || !strings.HasSuffix(s.statusText(), "剩余请求 1 · 速度 1x") {
		t.Fatalf("moving status = %q", s.statusText())
	}

	s.Update(elevatorTestGtxAt(t0.Add(25*time.Millisecond), size))
	wantPos := (0.025 / elevatorTravelSeconds)
	if s.machine.floor != 0 || !almostEqual(s.machine.position, wantPos, 1e-9) || s.machine.state != elevatorMovingUp {
		t.Fatalf("after 25ms: %+v, want pos %.6f", *s.machine, wantPos)
	}
	if !s.doorButton.Disabled() {
		t.Fatal("door button should be disabled while moving")
	}

	s.cycleSpeed()
	s.syncButtons()
	if s.clock.Speed() != 2 || s.speedButton.Text() != "速度 2x" {
		t.Fatalf("speed after cycle = %v button=%q", s.clock.Speed(), s.speedButton.Text())
	}
	s.Update(elevatorTestGtxAt(t0.Add(50*time.Millisecond), size))
	wantPos = 0.075 / elevatorTravelSeconds
	if !almostEqual(s.machine.position, wantPos, 1e-9) || s.machine.floor != 0 || s.machine.state != elevatorMovingUp {
		t.Fatalf("after 2x 25ms: %+v, want pos %.6f", *s.machine, wantPos)
	}
	if got := s.statusText(); !strings.HasPrefix(got, "上行 · 当前 1.1F") || !strings.HasSuffix(got, "速度 2x") {
		t.Fatalf("2x status = %q", got)
	}
	wantStats := []string{"状态 上行", "位置 1.1F", "请求 1", "已服务 0"}
	if got := s.statsLabels(); len(got) != len(wantStats) {
		t.Fatalf("stats = %v, want %v", got, wantStats)
	} else {
		for i := range wantStats {
			if got[i] != wantStats[i] {
				t.Fatalf("stats[%d] = %q, want %q", i, got[i], wantStats[i])
			}
		}
	}

	s.cycleSpeed()
	if s.clock.Speed() != 4 {
		t.Fatalf("speed = %v, want 4", s.clock.Speed())
	}
	s.cycleSpeed()
	if s.clock.Speed() != 1 {
		t.Fatalf("wrapped speed = %v, want 1", s.clock.Speed())
	}
	s.cycleSpeed()
	if s.clock.Speed() != 2 {
		t.Fatalf("speed = %v, want 2", s.clock.Speed())
	}

	now := t0.Add(50 * time.Millisecond)
	s.reset()
	if !s.machine.isInitial() || s.hovered != elevatorNoFloor || s.clock.Last() != now {
		t.Fatalf("after reset: initial=%v hovered=%d last=%v", s.machine.isInitial(), s.hovered, s.clock.Last())
	}
	if s.clock.Speed() != 2 {
		t.Fatalf("reset should preserve speed 2, got %v", s.clock.Speed())
	}
	s.syncButtons()
	if !s.resetButton.Disabled() || s.doorButton.Disabled() || s.doorButton.Text() != "开门" {
		t.Fatalf("buttons after reset: reset disabled=%v door=%q disabled=%v", s.resetButton.Disabled(), s.doorButton.Text(), s.doorButton.Disabled())
	}
	if got := s.speedButton.Text(); got != "速度 2x" {
		t.Fatalf("speed button after reset = %q, want 速度 2x", got)
	}

	// 2 秒真实间隔应被截断到 100ms，再按 2x 倍速推进 0.2 秒行程。
	s.requestFloor(5)
	s.Update(elevatorTestGtxAt(now.Add(2*time.Second), size))
	wantPos = 0.2 / elevatorTravelSeconds
	if !almostEqual(s.machine.position, wantPos, 1e-9) || s.machine.floor != 0 || s.machine.state != elevatorMovingUp {
		t.Fatalf("after capped 2s: %+v, want pos %.6f", *s.machine, wantPos)
	}
	if s.machine.transitions != 1 || s.machine.requestCount() != 1 {
		t.Fatalf("capped frame state: %+v", *s.machine)
	}
}

func TestElevatorSceneDoorButtonFlow(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()
	renderElevatorScene(t, s, th, image.Pt(800, 600))

	t0 := time.Unix(100, 0)
	size := image.Pt(800, 600)
	s.Update(elevatorTestGtxAt(t0, size))

	s.toggleDoor()
	s.syncButtons()
	if s.machine.state != elevatorDoorOpening || s.machine.transitions != 1 {
		t.Fatalf("after open: %+v", *s.machine)
	}
	if s.doorButton.Text() != "开门" || !s.doorButton.Disabled() || s.resetButton.Disabled() {
		t.Fatalf("opening buttons: door=%q disabled=%v reset disabled=%v", s.doorButton.Text(), s.doorButton.Disabled(), s.resetButton.Disabled())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "开门中 · 到达 1F") || !strings.HasSuffix(got, "速度 1x") {
		t.Fatalf("opening status = %q", got)
	}

	now := t0.Add(60 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorOpening ||
		!almostEqual(s.machine.door, 0.06/elevatorDoorSeconds, 1e-6) {
		t.Fatalf("opening 60ms: %+v", *s.machine)
	}
	if !s.doorButton.Disabled() {
		t.Fatal("door button should stay disabled while opening")
	}

	now = t0.Add(110 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorOpening || !almostEqual(s.machine.door, 0.5, 1e-9) {
		t.Fatalf("half open: %+v", *s.machine)
	}

	now = t0.Add(160 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorOpening || s.doorButton.Disabled() != true {
		t.Fatalf("still opening: %+v", *s.machine)
	}

	now = t0.Add(221 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorOpen || s.machine.door != 1 || s.machine.transitions != 2 {
		t.Fatalf("door open: %+v", *s.machine)
	}
	if s.doorButton.Text() != "关门" || s.doorButton.Disabled() {
		t.Fatalf("open buttons: door=%q disabled=%v", s.doorButton.Text(), s.doorButton.Disabled())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "门开 1F") || !strings.HasSuffix(got, "速度 1x") {
		t.Fatalf("open status = %q", got)
	}

	s.toggleDoor()
	s.syncButtons()
	if s.machine.state != elevatorDoorClosing || s.machine.transitions != 3 {
		t.Fatalf("after close: %+v", *s.machine)
	}
	if s.doorButton.Text() != "开门" || !s.doorButton.Disabled() {
		t.Fatalf("closing buttons: door=%q disabled=%v", s.doorButton.Text(), s.doorButton.Disabled())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "关门中 · 1F") {
		t.Fatalf("closing status = %q", got)
	}

	now = t0.Add(271 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorClosing ||
		!almostEqual(s.machine.door, 1-0.05/elevatorDoorSeconds, 1e-6) {
		t.Fatalf("closing 50ms: %+v", *s.machine)
	}

	now = t0.Add(331 * time.Millisecond)
	s.Update(elevatorTestGtxAt(now, size))
	if s.machine.state != elevatorDoorClosing || !almostEqual(s.machine.door, 0.5, 1e-9) {
		t.Fatalf("half closed: %+v", *s.machine)
	}

	// 每次帧间隔不超过 100ms 上限，逐帧推进完剩余关门与停留时间。
	for i := 0; i < 13; i++ {
		now = now.Add(100 * time.Millisecond)
		s.Update(elevatorTestGtxAt(now, size))
	}
	if s.machine.state != elevatorIdle || s.machine.door != 0 || s.machine.transitions != 4 || s.machine.served != 0 {
		t.Fatalf("idle after manual cycle: %+v", *s.machine)
	}
	if s.doorButton.Text() != "开门" || s.doorButton.Disabled() || s.resetButton.Disabled() {
		t.Fatalf("idle buttons: door=%q disabled=%v reset disabled=%v", s.doorButton.Text(), s.doorButton.Disabled(), s.resetButton.Disabled())
	}
	if got := s.statusText(); !strings.HasPrefix(got, "待机于 1F · ") || !strings.HasSuffix(got, "速度 1x") {
		t.Fatalf("idle status = %q", got)
	}

	s.reset()
	s.syncButtons()
	if !s.machine.isInitial() || !s.resetButton.Disabled() || s.doorButton.Disabled() {
		t.Fatalf("after reset: initial=%v reset disabled=%v door disabled=%v", s.machine.isInitial(), s.resetButton.Disabled(), s.doorButton.Disabled())
	}
	if got := s.statusText(); got != "事件驱动状态机 · 点击右侧楼层按钮呼叫电梯，或点击「开门」" {
		t.Fatalf("status after reset = %q", got)
	}
}

func TestElevatorSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()
	renderElevatorScene(t, s, th, image.Pt(800, 600))

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := elevatorTestGtxAt(time.Unix(100, 0), image.Pt(800, 600))
	gtx.Source = r.Source()
	gtx.Ops = &ops
	s.handleCanvasInput(gtx)
	r.Frame(&ops)

	target := 3
	screen := elevatorFloorScreen(s, target)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: screen})
	s.handleCanvasInput(gtx)
	if s.hovered != target {
		t.Fatalf("hovered after Move = %d, want %d", s.hovered, target)
	}
	if got := s.inspectText(); got != "悬停 4F 呼叫按钮 · 未呼叫 · 点击登记" {
		t.Fatalf("hover inspect = %q", got)
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	if s.machine.state != elevatorMovingUp || !s.machine.requests[target] ||
		s.machine.requestCount() != 1 || s.machine.transitions != 1 {
		t.Fatalf("after click floor %d: %+v", target, *s.machine)
	}
	if got := s.inspectText(); got != "悬停 4F 呼叫按钮 · 已登记请求 · 点击登记" {
		t.Fatalf("requested hover inspect = %q", got)
	}

	// 重复点击已登记且正在前往的楼层不改变状态。
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	if s.machine.transitions != 1 || s.machine.requestCount() != 1 {
		t.Fatalf("duplicate click changed machine: %+v", *s.machine)
	}

	anchor := s.viewport.ToContent(vec2{X: elevatorWorldWidth / 2, Y: elevatorWorldHeight / 2})
	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Source:   pointer.Mouse,
		Position: anchor,
		Scroll:   f32.Pt(0, -120),
	})
	s.handleCanvasInput(gtx)
	if s.camera.ZoomValue() <= 1 {
		t.Fatalf("camera zoom after Scroll = %v, want > 1", s.camera.ZoomValue())
	}
	s.syncButtons()
	if s.zoomButton.Text() == "缩放 100%" || !s.zoomButton.Active() {
		t.Fatalf("zoom button after Scroll = %q active=%v", s.zoomButton.Text(), s.zoomButton.Active())
	}

	other := 5
	otherScreen := elevatorFloorScreen(s, other)
	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: otherScreen})
	s.handleCanvasInput(gtx)
	if s.hovered != other {
		t.Fatalf(
			"zoomed hovered = %d, want %d (screen=%v world=%+v cam=%+v directHit=%d)",
			s.hovered,
			other,
			otherScreen,
			s.screenToWorld(otherScreen),
			s.camera,
			s.hitTestFloorButton(otherScreen),
		)
	}
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: otherScreen,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: otherScreen,
	})
	s.handleCanvasInput(gtx)
	if !s.machine.requests[other] || s.machine.requestCount() != 2 || s.machine.transitions != 1 {
		t.Fatalf("after zoomed click floor %d: %+v", other, *s.machine)
	}
	if got := s.inspectText(); got != "悬停 6F 呼叫按钮 · 已登记请求 · 点击登记" {
		t.Fatalf("zoomed inspect = %q", got)
	}

	s.reset()
	s.syncButtons()
	if !s.machine.isInitial() || s.hovered != elevatorNoFloor || !s.resetButton.Disabled() {
		t.Fatalf("after reset: initial=%v hovered=%d reset disabled=%v", s.machine.isInitial(), s.hovered, s.resetButton.Disabled())
	}

	// 副键点击不应登记楼层。
	secondary := elevatorFloorScreen(s, 2)
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: secondary,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: secondary,
	})
	s.handleCanvasInput(gtx)
	if !s.machine.isInitial() {
		t.Fatalf("secondary click changed machine: %+v", *s.machine)
	}

	// 放大后拖动空白区域应平移相机，且不登记请求。
	emptyWorld := vec2{X: 0.5, Y: 6.5}
	emptyScreen := s.worldToScreen(emptyWorld)
	if hit := s.hitTestFloorButton(emptyScreen); hit != elevatorNoFloor {
		t.Fatalf("expected empty point to miss, hit floor %d", hit)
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
	if !s.machine.isInitial() {
		t.Fatalf("background drag changed machine: %+v", *s.machine)
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != elevatorNoFloor {
		t.Fatalf("hovered after routed Leave = %d, want -1", s.hovered)
	}
}

func TestElevatorSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()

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
		if dims := s.Element(th)(gtx); dims.Size != tc.size {
			t.Fatalf("case %d: dims = %v, want %v", i, dims.Size, tc.size)
		}
		if !s.viewport.Valid {
			t.Fatalf("case %d: viewport should be valid", i)
		}
		if i > 0 && s.viewport == prev {
			t.Fatalf("case %d: viewport unchanged after resize/DPI change: %+v", i, s.viewport)
		}
		prev = s.viewport

		for floor := 0; floor < elevatorFloorCount; floor++ {
			screen := elevatorFloorScreen(s, floor)
			if got := s.hitTestFloorButton(screen); got != floor {
				t.Fatalf("case %d (size %v scale %v): hit center of floor %d = %d", i, tc.size, tc.scale, floor, got)
			}
		}
		empty := s.worldToScreen(vec2{X: 0.5, Y: 6.5})
		if got := s.hitTestFloorButton(empty); got != elevatorNoFloor {
			t.Fatalf("case %d: hit empty point = %d, want -1", i, got)
		}
		world := vec2{X: 4.2, Y: 3.2}
		gotWorld := s.screenToWorld(s.worldToScreen(world))
		if !almostEqual(gotWorld.X, world.X, 2e-3) || !almostEqual(gotWorld.Y, world.Y, 2e-3) {
			t.Fatalf("case %d: world roundtrip = %+v, want ≈%+v", i, gotWorld, world)
		}
	}
}

func TestElevatorSceneThemeZoomAndViewportHelpers(t *testing.T) {
	th := style.NewTheme()
	s := NewElevatorScene()
	renderElevatorScene(t, s, th, image.Pt(800, 600))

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
	if elevatorPaletteFor(th) != darkElevatorPalette {
		t.Fatal("dark theme should select dark elevator palette")
	}
	if elevatorPaletteFor(style.NewTheme()) != lightElevatorPalette ||
		elevatorPaletteFor(nil) != lightElevatorPalette {
		t.Fatal("light or nil theme should select light elevator palette")
	}
	legend := elevatorLegendItems(lightElevatorPalette)
	if len(legend) != 3 || legend[0].Label != "轿厢" || legend[1].Label != "厅门" ||
		legend[2].Label != "呼叫请求" {
		t.Fatalf("legend items = %+v", legend)
	}
	if legend[0].Color != lightElevatorPalette.cabin ||
		legend[1].Color != lightElevatorPalette.door ||
		legend[2].Color != lightElevatorPalette.request {
		t.Fatalf("legend colors = %+v", legend)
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

	if vp := scene.FitViewport(image.Point{}, elevatorWorldWidth, elevatorWorldHeight); vp.Valid {
		t.Fatalf("zero canvas viewport should be invalid: %+v", vp)
	}
	if vp := scene.FitViewport(image.Pt(-1, 600), elevatorWorldWidth, elevatorWorldHeight); vp.Valid {
		t.Fatalf("negative canvas viewport should be invalid: %+v", vp)
	}
	vp := scene.FitViewport(image.Pt(800, 600), elevatorWorldWidth, elevatorWorldHeight)
	if !vp.Valid {
		t.Fatal("viewport for 800x600 should be valid")
	}
	if !almostEqual(vp.Scale, 80, 1e-9) ||
		!almostEqual(vp.Offset.X, 0, 1e-9) ||
		!almostEqual(vp.Offset.Y, 20, 1e-9) {
		t.Fatalf("viewport fit = %+v, want scale 80 offset (0,20)", vp)
	}
	if got := vp.Px(0.5); !almostEqual(float64(got), 40, 1e-6) {
		t.Fatalf("px(0.5) = %v, want 40", got)
	}
	point := vp.ToContent(vec2{X: 5, Y: 1})
	if !almostEqual(float64(point.X), 400, 1e-6) || !almostEqual(float64(point.Y), 100, 1e-6) {
		t.Fatalf("toContent(5,1) = %v, want (400,100)", point)
	}
	back := vp.ToWorld(point)
	if !almostEqual(back.X, 5, 1e-9) || !almostEqual(back.Y, 1, 1e-9) {
		t.Fatalf("toWorld roundtrip = %+v, want (5,1)", back)
	}
	if got := vp.Rect(1, 2, 3, 4); got != image.Rect(80, 180, 240, 340) {
		t.Fatalf("rect(1,2,3,4) = %v, want (80,180)-(240,340)", got)
	}
	if got := (scene.Viewport{}).ToWorld(f32.Pt(10, 20)); got != (vec2{}) {
		t.Fatalf("invalid viewport toWorld = %+v, want zero", got)
	}

	gtx := elevatorTestGtxAt(time.Time{}, image.Point{})
	if got := drawElevator(gtx, th, lightElevatorPalette, s.machine, -1, scene.Viewport{}, s.camera.Camera); got.Size != (image.Point{}) {
		t.Fatalf("zero canvas draw dims = %v", got.Size)
	}
	nonzero := elevatorTestGtxAt(time.Time{}, image.Pt(800, 600))
	if got := drawElevator(nonzero, th, lightElevatorPalette, nil, -1, vp, s.camera.Camera); got.Size != image.Pt(800, 600) {
		t.Fatalf("nil machine draw dims = %v, want 800x600", got.Size)
	}
}
