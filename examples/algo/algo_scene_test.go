package main

import (
	"fmt"
	"image"
	"math"
	"slices"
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

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/style"
)

func testGtxAt(now time.Time) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(800, 400)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func barCenter(t *testing.T, s *AlgoScene, index int) f32.Point {
	t.Helper()
	if !s.viewportValid {
		t.Fatal("viewport not initialized; render scene first")
	}
	if index < 0 || index >= len(s.values) {
		t.Fatalf("bar index %d out of range", index)
	}
	r := s.viewport.BarRectAt(float32(index), s.values[index])
	return f32.Pt(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
}

func TestAlgoSceneManualStepSorts(t *testing.T) {
	input := []int{5, 1, 4, 2, 8}
	s := newAlgoSceneWithValues(input)

	for !s.player.Done() {
		s.manualStep()
	}

	want := append([]int(nil), input...)
	slices.Sort(want)

	if !slices.Equal(s.values, want) {
		t.Fatalf("values = %v, want %v", s.values, want)
	}
	for i, ok := range s.sorted {
		if !ok {
			t.Fatalf("sorted[%d] = false, want true", i)
		}
	}
	if s.last.Kind != Done {
		t.Fatalf("last.Kind = %v, want Done", s.last.Kind)
	}
	if got := s.statusText(); got != "排序完成" {
		t.Fatalf("statusText = %q, want %q", got, "排序完成")
	}

	before := append([]int(nil), s.values...)
	beforeCursor := s.player.Cursor()
	s.manualStep()
	if s.player.Cursor() != beforeCursor || !slices.Equal(s.values, before) {
		t.Fatal("manualStep after Done should be a no-op")
	}
}

func TestAlgoSceneFirstStep(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})

	wantInitial := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放」或「单步」开始", s.player.Total())
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("initial statusText = %q, want %q", got, wantInitial)
	}

	s.manualStep()
	if s.last != (Step{Kind: Compare, I: 0, J: 1}) {
		t.Fatalf("first step = %+v, want Compare(0,1)", s.last)
	}
	if !slices.Equal(s.values, []int{2, 1}) {
		t.Fatalf("compare should not change values, got %v", s.values)
	}
	if got := s.statusText(); got != "比较 [0] 和 [1]（1/5 · 1x）" {
		t.Fatalf("status after first step = %q", got)
	}

	s.manualStep()
	if s.last != (Step{Kind: Swap, I: 0, J: 1}) {
		t.Fatalf("second step = %+v, want Swap(0,1)", s.last)
	}
	if !slices.Equal(s.values, []int{1, 2}) {
		t.Fatalf("values after swap = %v, want [1 2]", s.values)
	}
	if got := s.statusText(); got != "交换 [0] 和 [1]（2/5 · 1x）" {
		t.Fatalf("status after second step = %q", got)
	}
}

func TestAlgoSceneAutoPlay(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})
	t0 := time.Unix(100, 0)

	s.now = t0
	s.player.Toggle(t0)

	s.Update(testGtxAt(t0))
	if s.last != (Step{Kind: Compare, I: 0, J: 1}) {
		t.Fatalf("last after first frame = %+v, want Compare(0,1)", s.last)
	}
	if got := s.statusText(); got != "播放中 · 比较 [0] 和 [1]（1/5 · 1x）" {
		t.Fatalf("status while playing = %q", got)
	}

	s.Update(testGtxAt(t0.Add(baseStepInterval)))
	if s.last != (Step{Kind: Swap, I: 0, J: 1}) {
		t.Fatalf("last after interval = %+v, want Swap(0,1)", s.last)
	}
	if !slices.Equal(s.values, []int{1, 2}) {
		t.Fatalf("values after interval = %v, want [1 2]", s.values)
	}
}

func TestAlgoSceneSwapAnimation(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep() // Compare
	s.manualStep() // Swap
	if s.swapAnim == nil {
		t.Fatal("swap step should start animation")
	}
	if s.swapAnim.duration != baseSwapDuration {
		t.Fatalf("animation duration = %v, want %v", s.swapAnim.duration, baseSwapDuration)
	}
	if !slices.Equal(s.values, []int{1, 2}) {
		t.Fatalf("model values should be swapped immediately, got %v", s.values)
	}

	th := style.NewTheme()
	mid := t0.Add(baseSwapDuration / 2)
	if dims := s.Element(th)(testGtxAt(mid)); dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("mid-animation render size = %v, want positive", dims.Size)
	}

	s.Update(testGtxAt(mid))
	if s.swapAnim == nil {
		t.Fatal("animation ended before duration")
	}

	s.Update(testGtxAt(t0.Add(baseSwapDuration)))
	if s.swapAnim != nil {
		t.Fatal("animation should end after duration")
	}

	fast := newAlgoSceneWithValues([]int{2, 1})
	fast.player.SetSpeed(t0, 2)
	fast.now = t0
	fast.manualStep()
	fast.manualStep()
	if fast.swapAnim == nil {
		t.Fatal("2x swap should start animation")
	}
	if fast.swapAnim.duration != baseSwapDuration/2 {
		t.Fatalf("2x animation duration = %v, want %v", fast.swapAnim.duration, baseSwapDuration/2)
	}
}

func TestAlgoSceneNonSwapStepCancelsSwapAnimation(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})
	s.manualStep() // Compare
	s.manualStep() // Swap
	if s.swapAnim == nil {
		t.Fatal("swap step should start animation")
	}

	s.manualStep() // MarkSorted
	if s.swapAnim != nil {
		t.Fatal("non-swap step should clear swap animation")
	}
}

func TestAlgoSceneReset(t *testing.T) {
	s := newAlgoSceneWithValues([]int{3, 1, 2})
	s.manualStep()
	s.manualStep()
	if !slices.Equal(s.values, []int{1, 3, 2}) {
		t.Fatalf("values before reset = %v, want [1 3 2]", s.values)
	}
	if s.swapAnim == nil {
		t.Fatal("expected swap animation before reset")
	}

	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)

	s.reset()

	if !slices.Equal(s.values, []int{3, 1, 2}) {
		t.Fatalf("values after reset = %v, want [3 1 2]", s.values)
	}
	if s.hasLast || s.last != (Step{}) {
		t.Fatalf("last step not cleared: %+v (hasLast=%v)", s.last, s.hasLast)
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("player after reset: cursor=%d playing=%v", s.player.Cursor(), s.player.Playing())
	}
	if s.swapAnim != nil {
		t.Fatal("reset should clear swap animation")
	}
	want := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放」或「单步」开始", s.player.Total())
	if got := s.statusText(); got != want {
		t.Fatalf("status after reset = %q, want %q", got, want)
	}
}

func TestAlgoSceneRenders(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{3, 1, 2, 5, 4})

	dims := s.Element(th)(testGtxAt(time.Time{}))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("scene size = %v, want positive", dims.Size)
	}
}

func TestAlgoSceneHoverAndLeave(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})
	s.Element(th)(testGtxAt(time.Time{}))

	target := 3
	center := barCenter(t, s, target)
	s.handlePointerEvent(pointer.Event{Kind: pointer.Enter, Position: center})
	if s.hovered != target {
		t.Fatalf("hovered = %d, want %d", s.hovered, target)
	}
	wantHover := fmt.Sprintf("悬停 [%d] = %d", target, s.values[target])
	if got := s.inspectText(); got != wantHover {
		t.Fatalf("inspectText = %q, want %q", got, wantHover)
	}

	s.handlePointerEvent(pointer.Event{Kind: pointer.Move, Position: f32.Pt(0, 0)})
	if s.hovered != canvas.NoBar {
		t.Fatalf("hovered over empty area = %d, want NoBar", s.hovered)
	}
	wantHint := "将指针移到柱子上查看数值，点击柱子暂停并选中 · 滚轮缩放 · 拖动平移"
	if got := s.inspectText(); got != wantHint {
		t.Fatalf("inspectText = %q, want %q", got, wantHint)
	}

	s.handlePointerEvent(pointer.Event{Kind: pointer.Move, Position: center})
	s.handlePointerEvent(pointer.Event{Kind: pointer.Leave})
	if s.hovered != canvas.NoBar {
		t.Fatalf("hovered after Leave = %d, want NoBar", s.hovered)
	}
	if got := s.inspectText(); got != wantHint {
		t.Fatalf("inspectText after Leave = %q, want %q", got, wantHint)
	}

	s.handlePointerEvent(pointer.Event{Kind: pointer.Enter, Position: center})
	s.handlePointerEvent(pointer.Event{Kind: pointer.Cancel})
	if s.hovered != canvas.NoBar {
		t.Fatalf("hovered after Cancel = %d, want NoBar", s.hovered)
	}
}

func TestAlgoSceneClickBarPausesAndSelects(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)
	s.Update(testGtxAt(t0))
	if !s.player.Playing() {
		t.Fatal("player should be playing before click")
	}
	s.Element(th)(testGtxAt(t0))

	target := 2
	center := barCenter(t, s, target)

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: center,
	})
	if !s.player.Playing() || s.selected != canvas.NoBar {
		t.Fatalf(
			"secondary click: playing=%v selected=%d, want playing and no selection",
			s.player.Playing(),
			s.selected,
		)
	}

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: center,
	})
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: center,
	})
	if s.player.Playing() {
		t.Fatal("primary click on bar should pause playback")
	}
	if s.selected != target || s.hovered != target {
		t.Fatalf("after click: selected=%d hovered=%d, want %d", s.selected, s.hovered, target)
	}
	wantInspect := fmt.Sprintf(
		"选中 [%d] = %d · 悬停 [%d] = %d",
		target,
		s.values[target],
		target,
		s.values[target],
	)
	if got := s.inspectText(); got != wantInspect {
		t.Fatalf("inspectText = %q, want %q", got, wantInspect)
	}

	cursor := s.player.Cursor()
	s.Update(testGtxAt(t0.Add(2 * baseStepInterval)))
	if s.player.Cursor() != cursor {
		t.Fatalf("paused playback advanced cursor %d -> %d", cursor, s.player.Cursor())
	}

	now := t0.Add(2 * baseStepInterval)
	s.player.Toggle(now)
	s.Update(testGtxAt(now))
	if !s.player.Playing() {
		t.Fatal("player should be playing after Toggle")
	}
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(0, 0),
	})
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: f32.Pt(0, 0),
	})
	if s.selected != canvas.NoBar {
		t.Fatalf("empty canvas click selected = %d, want NoBar", s.selected)
	}
	if !s.player.Playing() {
		t.Fatal("empty canvas click should not pause playback")
	}

	s.reset()
	if s.selected != canvas.NoBar {
		t.Fatalf("reset selected = %d, want NoBar", s.selected)
	}
}

func TestAlgoSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})
	s.Element(th)(testGtxAt(time.Time{}))
	target := 3
	center := barCenter(t, s, target)

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 400)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := testGtxAt(time.Unix(100, 0))
	gtx.Source = r.Source()
	s.handleCanvasInput(gtx)
	r.Frame(&ops)

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: center})
	s.handleCanvasInput(gtx)
	if s.hovered != target {
		t.Fatalf("hovered after routed Move = %d, want %d", s.hovered, target)
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: center,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: center,
	})
	s.handleCanvasInput(gtx)
	if s.selected != target {
		t.Fatalf("selected after routed click = %d, want %d", s.selected, target)
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Scroll,
		Source:   pointer.Mouse,
		Position: center,
		Scroll:   f32.Pt(0, -120),
	})
	s.handleCanvasInput(gtx)
	if s.camera.ZoomValue() <= 1 {
		t.Fatalf("camera zoom after routed Scroll = %v, want > 1", s.camera.ZoomValue())
	}
	before := s.camera.Offset
	s.selected = canvas.NoBar
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: center,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: center.Add(f32.Pt(24, 12)),
	})
	s.handleCanvasInput(gtx)
	if after := s.camera.Offset; after.X <= before.X || after.Y <= before.Y {
		t.Fatalf("offset after routed Drag = %v, want > %v", after, before)
	}
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: center,
	})
	s.handleCanvasInput(gtx)
	if s.selected != canvas.NoBar {
		t.Fatalf("selected after routed Drag = %d, want NoBar", s.selected)
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != canvas.NoBar {
		t.Fatalf("hovered after routed Leave = %d, want NoBar", s.hovered)
	}
}

func TestAlgoSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})

	cases := []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 400), scale: 1},
		{size: image.Pt(1200, 600), scale: 2},
		{size: image.Pt(560, 280), scale: 1},
		{size: image.Pt(1600, 900), scale: 2},
	}

	var prev canvas.Viewport
	for i, tc := range cases {
		gtx := layout.Context{
			Constraints: layout.Exact(tc.size),
			Metric:      unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			Ops:         new(op.Ops),
		}
		s.Element(th)(gtx)
		if !s.viewportValid {
			t.Fatalf("case %d: viewport should be valid", i)
		}
		if i > 0 && s.viewport == prev {
			t.Fatalf("case %d: viewport unchanged after resize/DPI change: %+v", i, s.viewport)
		}
		prev = s.viewport

		for _, index := range []int{0, 2, 4} {
			center := barCenter(t, s, index)
			if got := s.hitTestBar(center); got != index {
				t.Fatalf(
					"case %d (size %v scale %v): hit center of bar %d = %d, want %d",
					i,
					tc.size,
					tc.scale,
					index,
					got,
					index,
				)
			}
		}
		if got := s.hitTestBar(f32.Pt(0, 0)); got != canvas.NoBar {
			t.Fatalf("case %d: hit label area = %d, want NoBar", i, got)
		}
	}
}

func TestAlgoSceneSwitchAlgorithm(t *testing.T) {
	input := []int{5, 1, 4, 2, 8}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 2)

	s.manualStep()
	s.manualStep()
	if s.swapAnim == nil {
		t.Fatal("expected swap animation before switching algorithm")
	}
	s.selected = 1
	s.player.Toggle(t0)
	if !s.player.Playing() {
		t.Fatal("expected playing before switching algorithm")
	}

	s.toggleAlgorithm()

	if s.algorithmIndex != 1 || s.algorithm().title != "插入排序" {
		t.Fatalf("algorithm = %d %q, want 1 插入排序", s.algorithmIndex, s.algorithm().title)
	}
	if !slices.Equal(s.player.Steps(), InsertionSteps(input)) {
		t.Fatal("player steps should switch to insertion sort steps")
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("player after switch: cursor=%d playing=%v", s.player.Cursor(), s.player.Playing())
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after switch = %v, want 2", s.player.Speed())
	}
	if !slices.Equal(s.values, input) {
		t.Fatalf("values after switch = %v, want %v", s.values, input)
	}
	for i, ok := range s.sorted {
		if ok {
			t.Fatalf("sorted[%d] = true after switch, want false", i)
		}
	}
	if s.hasLast || s.last != (Step{}) {
		t.Fatalf("last step not cleared after switch: %+v (hasLast=%v)", s.last, s.hasLast)
	}
	if s.swapAnim != nil {
		t.Fatal("switch should clear swap animation")
	}
	if s.selected != canvas.NoBar {
		t.Fatalf("selected after switch = %d, want NoBar", s.selected)
	}

	s.setAlgorithm(99)
	if s.algorithmIndex != 1 {
		t.Fatalf("invalid algorithm index changed selection to %d", s.algorithmIndex)
	}

	s.toggleAlgorithm()
	if s.algorithmIndex != 2 || s.algorithm().title != "选择排序" {
		t.Fatalf("algorithm after second toggle = %d %q, want 2 选择排序", s.algorithmIndex, s.algorithm().title)
	}
	if !slices.Equal(s.player.Steps(), SelectionSteps(input)) {
		t.Fatal("player steps should switch to selection sort steps")
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after second toggle = %v, want 2", s.player.Speed())
	}

	s.toggleAlgorithm()
	if s.algorithmIndex != 0 || s.algorithm().title != "冒泡排序" {
		t.Fatalf("algorithm after third toggle = %d %q, want 0 冒泡排序", s.algorithmIndex, s.algorithm().title)
	}
	if !slices.Equal(s.player.Steps(), BubbleSteps(input)) {
		t.Fatal("player steps should switch back to bubble sort steps")
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after third toggle = %v, want 2", s.player.Speed())
	}
}

func TestAlgoSceneInsertionManualStepSorts(t *testing.T) {
	input := []int{5, 1, 4, 2, 8}
	s := newAlgoSceneWithValues(input)
	s.setAlgorithm(1)

	s.manualStep()
	if s.last != (Step{Kind: MarkSorted, I: 0}) || !s.sorted[0] {
		t.Fatalf("first insertion step = %+v, sorted=%v", s.last, s.sorted)
	}

	for !s.player.Done() {
		s.manualStep()
	}

	want := append([]int(nil), input...)
	slices.Sort(want)
	if !slices.Equal(s.values, want) {
		t.Fatalf("values = %v, want %v", s.values, want)
	}
	for i, ok := range s.sorted {
		if !ok {
			t.Fatalf("sorted[%d] = false, want true", i)
		}
	}
	if s.last.Kind != Done {
		t.Fatalf("last.Kind = %v, want Done", s.last.Kind)
	}
	if got := s.statusText(); got != "排序完成" {
		t.Fatalf("statusText = %q, want 排序完成", got)
	}
}

func TestAlgoSceneSelectionManualStepSorts(t *testing.T) {
	input := []int{5, 1, 4, 2, 8}
	s := newAlgoSceneWithValues(input)
	s.setAlgorithm(2)

	for !s.player.Done() {
		s.manualStep()
	}

	want := append([]int(nil), input...)
	slices.Sort(want)
	if !slices.Equal(s.values, want) {
		t.Fatalf("values = %v, want %v", s.values, want)
	}
	for i, ok := range s.sorted {
		if !ok {
			t.Fatalf("sorted[%d] = false, want true", i)
		}
	}
	if s.last.Kind != Done {
		t.Fatalf("last.Kind = %v, want Done", s.last.Kind)
	}
	if got := s.statusText(); got != "排序完成" {
		t.Fatalf("statusText = %q, want 排序完成", got)
	}

	wantStats := countSteps(s.player.Steps(), s.player.Total())
	if s.stats != wantStats {
		t.Fatalf("stats = %+v, want %+v", s.stats, wantStats)
	}
	wantText := fmt.Sprintf("比较 %d · 交换 %d", wantStats.Comparisons, wantStats.Swaps)
	if got := s.statsText(); got != wantText {
		t.Fatalf("statsText = %q, want %q", got, wantText)
	}
}

func TestAlgoSceneStatsFollowSeek(t *testing.T) {
	input := []int{5, 1, 4, 2, 8, 3, 7}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0

	assertStats := func(label string) {
		t.Helper()
		want := countSteps(s.player.Steps(), s.player.Cursor())
		if s.stats != want {
			t.Fatalf("%s: stats = %+v, want %+v", label, s.stats, want)
		}
		wantText := fmt.Sprintf("比较 %d · 交换 %d", want.Comparisons, want.Swaps)
		if got := s.statsText(); got != wantText {
			t.Fatalf("%s: statsText = %q, want %q", label, got, wantText)
		}
	}

	assertStats("initial")

	for i := 0; i < 6; i++ {
		s.manualStep()
	}
	assertStats("after manual steps")

	target := 3
	s.seek(target)
	assertStats("after seek")

	s.stepBack()
	if s.player.Cursor() != target-1 {
		t.Fatalf("cursor after stepBack = %d, want %d", s.player.Cursor(), target-1)
	}
	assertStats("after stepBack")

	s.seek(s.player.Total())
	assertStats("after seek total")
	s.seek(0)
	assertStats("after seek zero")

	s.reset()
	assertStats("after reset")

	s.player.Toggle(t0)
	s.Update(testGtxAt(t0))
	assertStats("after auto play start")
	s.Update(testGtxAt(t0.Add(3 * baseStepInterval)))
	assertStats("after auto play frames")
}

func TestAlgoSceneSeekRebuildsState(t *testing.T) {
	input := []int{5, 1, 4, 2, 8, 3, 7}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0

	target := 8
	for i := 0; i < target; i++ {
		s.manualStep()
	}
	wantValues := append([]int(nil), s.values...)
	wantSorted := append([]bool(nil), s.sorted...)
	wantLast := s.last
	wantHasLast := s.hasLast

	for i := 0; i < 4; i++ {
		s.manualStep()
	}
	s.player.Toggle(t0)
	if !s.player.Playing() {
		t.Fatal("expected playing before seek")
	}

	s.seek(target)
	if s.player.Cursor() != target || s.player.Playing() {
		t.Fatalf(
			"after seek: cursor=%d playing=%v, want %d false",
			s.player.Cursor(),
			s.player.Playing(),
			target,
		)
	}
	if !slices.Equal(s.values, wantValues) {
		t.Fatalf("values after seek = %v, want %v", s.values, wantValues)
	}
	if !slices.Equal(s.sorted, wantSorted) {
		t.Fatalf("sorted after seek = %v, want %v", s.sorted, wantSorted)
	}
	if s.last != wantLast || s.hasLast != wantHasLast {
		t.Fatalf("last after seek = %+v (hasLast=%v), want %+v %v", s.last, s.hasLast, wantLast, wantHasLast)
	}
	if s.swapAnim != nil {
		t.Fatal("seek should clear swap animation")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(target)) > 1e-3 {
		t.Fatalf("timeline value after seek = %v, want %d", s.playbackBar.Timeline().Value(), target)
	}

	s.seek(0)
	if !slices.Equal(s.values, input) || s.hasLast || s.last != (Step{}) || s.player.Playing() {
		t.Fatalf(
			"after seek(0): values=%v last=%+v hasLast=%v playing=%v",
			s.values,
			s.last,
			s.hasLast,
			s.player.Playing(),
		)
	}
	if got := s.statusText(); got != fmt.Sprintf(
		"共 %d 步 · 速度 1x，点击「播放」或「单步」开始",
		s.player.Total(),
	) {
		t.Fatalf("initial status after seek(0) = %q", got)
	}

	s.seek(s.player.Total())
	want := append([]int(nil), input...)
	slices.Sort(want)
	if !s.player.Done() || s.statusText() != "排序完成" {
		t.Fatalf("after seek(total): done=%v status=%q", s.player.Done(), s.statusText())
	}
	if !slices.Equal(s.values, want) {
		t.Fatalf("values at end = %v, want %v", s.values, want)
	}
	for i, ok := range s.sorted {
		if !ok {
			t.Fatalf("sorted[%d] = false at end, want true", i)
		}
	}
	if s.last.Kind != Done {
		t.Fatalf("last at end = %+v, want Done", s.last)
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(s.player.Total())) > 1e-3 {
		t.Fatalf("timeline value at end = %v, want %d", s.playbackBar.Timeline().Value(), s.player.Total())
	}
}

func TestAlgoSceneStepBack(t *testing.T) {
	input := []int{2, 1}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep() // Compare
	s.manualStep() // Swap
	if s.swapAnim == nil {
		t.Fatal("expected swap animation after swap step")
	}

	s.stepBack()
	if s.player.Cursor() != 1 || s.player.Playing() {
		t.Fatalf("after first stepBack: cursor=%d playing=%v, want 1 false", s.player.Cursor(), s.player.Playing())
	}
	if s.last != (Step{Kind: Compare, I: 0, J: 1}) || !s.hasLast {
		t.Fatalf("last after first stepBack = %+v (hasLast=%v), want Compare(0,1)", s.last, s.hasLast)
	}
	if !slices.Equal(s.values, input) {
		t.Fatalf("values after first stepBack = %v, want %v", s.values, input)
	}
	if s.swapAnim != nil {
		t.Fatal("stepBack should clear swap animation")
	}

	s.stepBack()
	if s.player.Cursor() != 0 || s.hasLast || s.last != (Step{}) {
		t.Fatalf("after second stepBack: cursor=%d last=%+v hasLast=%v", s.player.Cursor(), s.last, s.hasLast)
	}
	if !slices.Equal(s.values, input) {
		t.Fatalf("values after second stepBack = %v, want %v", s.values, input)
	}

	s.stepBack()
	if s.player.Cursor() != 0 || s.hasLast {
		t.Fatalf("stepBack at start changed state: cursor=%d hasLast=%v", s.player.Cursor(), s.hasLast)
	}

	s.player.Toggle(t0)
	s.stepBack()
	if s.player.Playing() {
		t.Fatal("stepBack at start should pause playback")
	}
}

func TestAlgoSceneTimelineDragSeeks(t *testing.T) {
	th := style.NewTheme()
	initial := []int{5, 1, 4, 2, 8, 3, 7}
	s := newAlgoSceneWithValues(initial)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)

	wantCursor := int(math.Round(0.5 * float64(s.player.Total())))

	var r input.Router
	var ops op.Ops
	gtx := testGtxAt(t0)
	gtx.Constraints = layout.Exact(image.Pt(200, 60))
	gtx.Ops = &ops
	gtx.Source = r.Source()

	s.playbackBar.Timeline().Element(th)(gtx)
	r.Frame(&ops)

	// material.Slider 左右各留 6px thumb 半径，100px 对应滑轨中点。
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(100, 24),
	})
	s.playbackBar.Timeline().Update(gtx)

	if s.player.Cursor() != wantCursor || s.player.Playing() {
		t.Fatalf(
			"after timeline drag: cursor=%d playing=%v, want %d false",
			s.player.Cursor(),
			s.player.Playing(),
			wantCursor,
		)
	}
	wantValues, wantSorted, wantLast, wantHasLast := replaySort(initial, s.player.Steps(), wantCursor)
	if !slices.Equal(s.values, wantValues) {
		t.Fatalf("values after timeline drag = %v, want %v", s.values, wantValues)
	}
	if !slices.Equal(s.sorted, wantSorted) {
		t.Fatalf("sorted after timeline drag = %v, want %v", s.sorted, wantSorted)
	}
	if s.last != wantLast || s.hasLast != wantHasLast {
		t.Fatalf("last after timeline drag = %+v (hasLast=%v), want %+v %v", s.last, s.hasLast, wantLast, wantHasLast)
	}
	if s.swapAnim != nil {
		t.Fatal("timeline drag should clear swap animation")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(wantCursor)) > 1e-3 {
		t.Fatalf("timeline value after drag = %v, want %d", s.playbackBar.Timeline().Value(), wantCursor)
	}
}

func TestAlgoSceneNewData(t *testing.T) {
	input := make([]int, 20)
	for i := range input {
		input[i] = len(input) - i
	}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.setAlgorithm(1)
	s.player.SetSpeed(t0, 2)
	for i := 0; i < 3; i++ {
		s.manualStep()
	}
	if !s.player.Playing() && s.player.Cursor() > 0 {
		s.player.Toggle(t0)
	}
	s.selected = 4
	s.hovered = 7
	s.swapAnim = &swapAnimation{start: t0, duration: baseSwapDuration, i: 0, j: 1}

	s.newData()

	if len(s.initial) != 20 || len(s.values) != 20 || len(s.sorted) != 20 {
		t.Fatalf("lengths after newData: initial=%d values=%d sorted=%d, want 20", len(s.initial), len(s.values), len(s.sorted))
	}
	if !slices.Equal(s.values, s.initial) {
		t.Fatalf("values after newData = %v, want initial %v", s.values, s.initial)
	}
	for i, v := range s.initial {
		if v < 1 || v > 100 {
			t.Fatalf("initial[%d] = %d, want in [1,100]", i, v)
		}
	}
	if !slices.Equal(s.player.Steps(), InsertionSteps(s.initial)) {
		t.Fatal("steps after newData should be insertion steps of new initial")
	}
	if s.algorithmIndex != 1 || s.player.Speed() != 2 {
		t.Fatalf("algorithm/speed after newData = %d/%v, want 1/2", s.algorithmIndex, s.player.Speed())
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("player after newData: cursor=%d playing=%v", s.player.Cursor(), s.player.Playing())
	}
	for i, ok := range s.sorted {
		if ok {
			t.Fatalf("sorted[%d] = true after newData, want false", i)
		}
	}
	if s.hasLast || s.last != (Step{}) {
		t.Fatalf("last step not cleared after newData: %+v (hasLast=%v)", s.last, s.hasLast)
	}
	if s.stats != (stepStats{}) {
		t.Fatalf("stats after newData = %+v, want zero", s.stats)
	}
	if s.swapAnim != nil {
		t.Fatal("newData should clear swap animation")
	}
	if s.selected != canvas.NoBar || s.hovered != canvas.NoBar {
		t.Fatalf("selection/hover after newData = %d/%d, want NoBar", s.selected, s.hovered)
	}
	if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
		t.Fatalf("timeline value after newData = %v, want 0", s.playbackBar.Timeline().Value())
	}
}

func TestAlgoSceneToggleSize(t *testing.T) {
	th := style.NewTheme()
	input := make([]int, 20)
	for i := range input {
		input[i] = i + 1
	}
	s := newAlgoSceneWithValues(input)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.setAlgorithm(2)
	s.player.SetSpeed(t0, 4)
	s.manualStep()
	s.selected = 2
	s.hovered = 5

	assertReset := func(t *testing.T, wantLen int, label string) {
		t.Helper()
		if len(s.initial) != wantLen || len(s.values) != wantLen || len(s.sorted) != wantLen {
			t.Fatalf(
				"%s: lengths initial=%d values=%d sorted=%d, want %d",
				label,
				len(s.initial),
				len(s.values),
				len(s.sorted),
				wantLen,
			)
		}
		if !slices.Equal(s.values, s.initial) {
			t.Fatalf("%s: values = %v, want initial %v", label, s.values, s.initial)
		}
		for i, v := range s.initial {
			if v < 1 || v > 100 {
				t.Fatalf("%s: initial[%d] = %d, want in [1,100]", label, i, v)
			}
		}
		if !slices.Equal(s.player.Steps(), SelectionSteps(s.initial)) {
			t.Fatalf("%s: steps should be selection steps of new initial", label)
		}
		if s.algorithmIndex != 2 || s.player.Speed() != 4 {
			t.Fatalf("%s: algorithm/speed = %d/%v, want 2/4", label, s.algorithmIndex, s.player.Speed())
		}
		if s.player.Cursor() != 0 || s.player.Playing() {
			t.Fatalf("%s: cursor=%d playing=%v, want 0 false", label, s.player.Cursor(), s.player.Playing())
		}
		if s.stats != (stepStats{}) || s.hasLast || s.swapAnim != nil {
			t.Fatalf("%s: stats=%+v hasLast=%v anim=%v, want zero/cleared", label, s.stats, s.hasLast, s.swapAnim)
		}
		if s.selected != canvas.NoBar || s.hovered != canvas.NoBar {
			t.Fatalf("%s: selection/hover = %d/%d, want NoBar", label, s.selected, s.hovered)
		}
		if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
			t.Fatalf("%s: timeline value = %v, want 0", label, s.playbackBar.Timeline().Value())
		}
	}

	s.toggleSize()
	assertReset(t, 50, "20->50")

	s.playbackBar.Timeline().SetValue(float64(s.player.Total() + 1000))
	s.playbackBar.Sync()
	s.Element(th)(testGtxAt(t0))
	if !s.viewportValid {
		t.Fatal("viewport should stay valid with 50 bars")
	}

	s.toggleSize()
	assertReset(t, 10, "50->10")

	s.toggleSize()
	assertReset(t, 20, "10->20")
}

func TestAlgoSceneCycleSpeed(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})
	t0 := time.Unix(100, 0)
	s.now = t0

	if s.player.Speed() != 1 {
		t.Fatalf("initial speed = %v, want 1", s.player.Speed())
	}
	for i, want := range []float64{2, 4, 1, 2} {
		s.playbackBar.CycleSpeed(s.now)
		if s.player.Speed() != want {
			t.Fatalf("after cycle %d: speed = %v, want %v", i+1, s.player.Speed(), want)
		}
	}
}

func TestAlgoSceneButtonStates(t *testing.T) {
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})
	t0 := time.Unix(100, 0)
	s.now = t0
	s.syncButtons()

	if s.playbackBar.PlayButton().Text() != "播放" || s.playbackBar.PlayButton().Disabled() {
		t.Fatalf("initial play button: text=%q disabled=%v", s.playbackBar.PlayButton().Text(), s.playbackBar.PlayButton().Disabled())
	}
	if !s.playbackBar.PrevButton().Disabled() || !s.playbackBar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be disabled at start")
	}
	if s.playbackBar.StepButton().Disabled() {
		t.Fatal("step should be enabled at start")
	}
	if !s.playbackBar.SpeedButton().Active() || s.playbackBar.SpeedButton().Text() != "速度 1x" {
		t.Fatalf("speed button: active=%v text=%q", s.playbackBar.SpeedButton().Active(), s.playbackBar.SpeedButton().Text())
	}
	if !s.algorithmButton.Active() || s.algorithmButton.Text() != "算法 冒泡" {
		t.Fatalf("algorithm button: active=%v text=%q", s.algorithmButton.Active(), s.algorithmButton.Text())
	}
	if s.sizeButton.Text() != "规模 5" {
		t.Fatalf("size button text = %q, want 规模 5", s.sizeButton.Text())
	}

	s.manualStep()
	s.syncButtons()
	if s.playbackBar.PrevButton().Disabled() || s.playbackBar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be enabled after stepping")
	}

	s.player.Toggle(t0)
	s.syncButtons()
	if s.playbackBar.PlayButton().Text() != "暂停" || s.playbackBar.ResetButton().Disabled() {
		t.Fatalf("playing buttons: play=%q resetDisabled=%v", s.playbackBar.PlayButton().Text(), s.playbackBar.ResetButton().Disabled())
	}
	s.player.Pause()
	s.syncButtons()
	if s.playbackBar.PlayButton().Text() != "播放" {
		t.Fatalf("paused play button text = %q, want 播放", s.playbackBar.PlayButton().Text())
	}

	s.playbackBar.CycleSpeed(s.now)
	s.toggleAlgorithm()
	s.syncButtons()
	if s.playbackBar.SpeedButton().Text() != "速度 2x" || !s.playbackBar.SpeedButton().Active() {
		t.Fatalf("after speed cycle: active=%v text=%q", s.playbackBar.SpeedButton().Active(), s.playbackBar.SpeedButton().Text())
	}
	if s.algorithmButton.Text() != "算法 插入" || !s.algorithmButton.Active() {
		t.Fatalf("after algorithm toggle: active=%v text=%q", s.algorithmButton.Active(), s.algorithmButton.Text())
	}

	for !s.player.Done() {
		s.manualStep()
	}
	s.syncButtons()
	if !s.playbackBar.PlayButton().Disabled() || !s.playbackBar.StepButton().Disabled() {
		t.Fatal("play/step should be disabled at done")
	}
	if s.playbackBar.PlayButton().Text() != "播放" {
		t.Fatalf("done play button text = %q, want 播放", s.playbackBar.PlayButton().Text())
	}
	if s.playbackBar.PrevButton().Disabled() || s.playbackBar.ResetButton().Disabled() {
		t.Fatal("prev/reset should stay enabled at done")
	}

	s.reset()
	s.syncButtons()
	if !s.playbackBar.PrevButton().Disabled() || !s.playbackBar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be disabled after reset")
	}
	if s.playbackBar.PlayButton().Disabled() || s.playbackBar.StepButton().Disabled() {
		t.Fatal("play/step should be enabled after reset")
	}
}

func TestAlgoSceneThemeToggle(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{3, 1, 2})
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	s.Element(th)(gtx)
	if s.themeButton.Text() != "深色" {
		t.Fatalf("initial theme button = %q, want 深色", s.themeButton.Text())
	}

	s.toggleTheme()
	s.syncButtons()
	if !th.Palette.IsDark() {
		t.Fatal("theme should switch to dark after toggle")
	}
	if s.themeButton.Text() != "浅色" {
		t.Fatalf("dark theme button = %q, want 浅色", s.themeButton.Text())
	}
	if dims := s.Element(th)(gtx); dims.Size != gtx.Constraints.Max {
		t.Fatalf("dark render size = %v, want %v", dims.Size, gtx.Constraints.Max)
	}

	s.toggleTheme()
	s.syncButtons()
	if th.Palette.IsDark() {
		t.Fatal("theme should switch back to light after second toggle")
	}
	if s.themeButton.Text() != "深色" {
		t.Fatalf("light theme button = %q, want 深色", s.themeButton.Text())
	}
}

func TestAlgoSceneCameraZoomPanAndReset(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{5, 1, 4, 2, 8})
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 400)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	s.Element(th)(gtx)
	s.syncButtons()
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("initial zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}

	anchor := f32.Pt(400, 200)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Position: anchor,
		Scroll:   f32.Pt(0, -120),
	})
	if s.camera.ZoomValue() <= 1 {
		t.Fatalf("camera zoom after wheel = %v, want > 1", s.camera.ZoomValue())
	}
	s.syncButtons()
	wantText := fmt.Sprintf("缩放 %d%%", int(math.Round(float64(s.camera.ZoomValue())*100)))
	if s.zoomButton.Text() != wantText || !s.zoomButton.Active() {
		t.Fatalf("zoomed zoom button: active=%v text=%q, want active and %q", s.zoomButton.Active(), s.zoomButton.Text(), wantText)
	}

	target := 3
	rect := s.viewport.BarRectAt(float32(target), s.values[target])
	world := f32.Pt(float32(rect.Min.X+rect.Dx()/2), float32(rect.Min.Y+rect.Dy()/2))
	if got := s.hitTestBar(s.camera.WorldToScreen(world)); got != target {
		t.Fatalf("zoomed hit test = %d, want %d", got, target)
	}
	if dims := s.Element(th)(gtx); dims.Size != gtx.Constraints.Max {
		t.Fatalf("zoomed render size = %v, want %v", dims.Size, gtx.Constraints.Max)
	}

	before := s.camera.Offset
	s.handlePointerEvent(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: anchor})
	s.handlePointerEvent(pointer.Event{Kind: pointer.Drag, Source: pointer.Mouse, Position: anchor.Add(f32.Pt(24, 12))})
	after := s.camera.Offset
	if after.X <= before.X || after.Y <= before.Y {
		t.Fatalf("offset after drag = %v, want > %v", after, before)
	}
	s.handlePointerEvent(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: anchor.Add(f32.Pt(24, 12))})
	if s.selected != canvas.NoBar {
		t.Fatalf("drag release selected = %d, want NoBar", s.selected)
	}

	s.camera.Reset()
	s.syncButtons()
	if !s.camera.IsDefault() {
		t.Fatalf("camera after reset = %+v, want default", s.camera)
	}
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("reset zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}
}
