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

func mazeTestGtxAt(now time.Time) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func cellCenter(t *testing.T, s *MazeScene, index int) f32.Point {
	t.Helper()
	if !s.viewportValid {
		t.Fatal("viewport not initialized; render scene first")
	}
	if !s.viewport.ValidCell(index) {
		t.Fatalf("cell index %d out of range", index)
	}
	r := s.viewport.CellRectAt(index)
	return f32.Pt(float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2)
}

func TestMazeSceneManualStepSolves(t *testing.T) {
	s := NewMazeScene()

	for !s.player.Done() {
		s.manualStep()
	}

	if !s.path[s.start] || !s.path[s.end] {
		t.Fatalf("path should include start %d and end %d", s.start, s.end)
	}
	for i, ok := range s.path {
		if ok && !s.visited[i] {
			t.Fatalf("path cell %d was not visited", i)
		}
	}
	if s.last != (Step{Kind: Done}) {
		t.Fatalf("last = %+v, want Done", s.last)
	}
	if got := s.statusText(); got != "寻路完成" {
		t.Fatalf("statusText = %q, want 寻路完成", got)
	}

	stats := s.stats()
	if stats.Path == 0 {
		t.Fatalf("stats path = 0, want > 0")
	}
	wantText := fmt.Sprintf("访问 %d · 边界 %d · 路径 %d", stats.Visited, stats.Frontier, stats.Path)
	if got := s.statsText(); got != wantText {
		t.Fatalf("statsText = %q, want %q", got, wantText)
	}

	beforeCursor := s.player.Cursor()
	beforePath := append([]bool(nil), s.path...)
	s.manualStep()
	if s.player.Cursor() != beforeCursor || !slices.Equal(s.path, beforePath) {
		t.Fatal("manualStep after Done should be a no-op")
	}
}

func TestMazeSceneFirstSteps(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)

	if s.player.Total() != 8 {
		t.Fatalf("total steps = %d, want 8", s.player.Total())
	}
	wantInitial := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放」或「单步」开始", s.player.Total())
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("initial statusText = %q, want %q", got, wantInitial)
	}
	if got := s.inspectText(); got != "编辑：墙体（点击切换） · 滚轮缩放 · 拖动平移" {
		t.Fatalf("initial inspectText = %q", got)
	}

	s.manualStep()
	if s.last != (Step{Kind: Discover, Index: 0}) {
		t.Fatalf("first step = %+v, want Discover(0)", s.last)
	}
	if !s.frontier[0] || s.visited[0] {
		t.Fatalf("after Discover: frontier=%v visited=%v", s.frontier[0], s.visited[0])
	}
	if got := s.statusText(); got != "发现格子 (0,0)（1/8 · 1x）" {
		t.Fatalf("status after first step = %q", got)
	}
	if got, want := s.stats(), (mazeStats{Frontier: 1}); got != want {
		t.Fatalf("stats after first step = %+v, want %+v", got, want)
	}

	s.manualStep()
	if s.last != (Step{Kind: Visit, Index: 0}) {
		t.Fatalf("second step = %+v, want Visit(0)", s.last)
	}
	if !s.visited[0] || s.frontier[0] {
		t.Fatalf("after Visit: frontier=%v visited=%v", s.frontier[0], s.visited[0])
	}
	if got := s.statusText(); got != "访问格子 (0,0)（2/8 · 1x）" {
		t.Fatalf("status after second step = %q", got)
	}
	if got, want := s.stats(), (mazeStats{Visited: 1}); got != want {
		t.Fatalf("stats after second step = %+v, want %+v", got, want)
	}

	s.manualStep()
	if s.last != (Step{Kind: Discover, Index: 1}) {
		t.Fatalf("third step = %+v, want Discover(1)", s.last)
	}
	if !s.frontier[1] {
		t.Fatal("frontier[1] should be true after third step")
	}
	if got := s.statusText(); got != "发现格子 (1,0)（3/8 · 1x）" {
		t.Fatalf("status after third step = %q", got)
	}
	if got, want := s.stats(), (mazeStats{Visited: 1, Frontier: 1}); got != want {
		t.Fatalf("stats after third step = %+v, want %+v", got, want)
	}
}

func TestMazeSceneAutoPlay(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)
	t0 := time.Unix(100, 0)

	s.now = t0
	s.player.Toggle(t0)

	s.Update(mazeTestGtxAt(t0))
	if s.last != (Step{Kind: Discover, Index: 0}) {
		t.Fatalf("last after first frame = %+v, want Discover(0)", s.last)
	}
	if got := s.statusText(); got != "播放中 · 发现格子 (0,0)（1/8 · 1x）" {
		t.Fatalf("status while playing = %q", got)
	}

	s.Update(mazeTestGtxAt(t0.Add(baseStepInterval)))
	if s.last != (Step{Kind: Visit, Index: 0}) {
		t.Fatalf("last after interval = %+v, want Visit(0)", s.last)
	}
	if got := s.statusText(); got != "播放中 · 访问格子 (0,0)（2/8 · 1x）" {
		t.Fatalf("status after interval = %q", got)
	}
	if s.pulse == nil || s.pulse.index != 0 {
		t.Fatalf("pulse after Visit = %+v, want index 0", s.pulse)
	}
}

func TestMazeSceneSeekRebuildsState(t *testing.T) {
	s := NewMazeScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	target := 10
	for i := 0; i < target; i++ {
		s.manualStep()
	}
	want := replayMaze(s.walls, s.player.Steps(), target)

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
	if !slices.Equal(s.visited, want.visited) ||
		!slices.Equal(s.frontier, want.frontier) ||
		!slices.Equal(s.path, want.path) {
		t.Fatal("seek should rebuild visited/frontier/path from replay")
	}
	if s.last != want.last || s.hasLast != want.hasLast {
		t.Fatalf("last after seek = %+v (hasLast=%v), want %+v %v", s.last, s.hasLast, want.last, want.hasLast)
	}
	if s.pulse != nil {
		t.Fatal("seek should clear pulse animation")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(target)) > 1e-3 {
		t.Fatalf("timeline value after seek = %v, want %d", s.playbackBar.Timeline().Value(), target)
	}

	s.seek(0)
	if s.hasLast || s.last != (Step{}) || s.player.Playing() {
		t.Fatalf("after seek(0): last=%+v hasLast=%v playing=%v", s.last, s.hasLast, s.player.Playing())
	}
	if got := s.stats(); got != (mazeStats{}) {
		t.Fatalf("stats after seek(0) = %+v, want zero", got)
	}
	if got := s.statusText(); got != fmt.Sprintf(
		"共 %d 步 · 速度 1x，点击「播放」或「单步」开始",
		s.player.Total(),
	) {
		t.Fatalf("initial status after seek(0) = %q", got)
	}

	total := s.player.Total()
	s.seek(total)
	if !s.player.Done() || !s.path[s.end] || s.statusText() != "寻路完成" {
		t.Fatalf("after seek(total): done=%v pathEnd=%v status=%q", s.player.Done(), s.path[s.end], s.statusText())
	}
	if s.last != (Step{Kind: Done}) {
		t.Fatalf("last at end = %+v, want Done", s.last)
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(total)) > 1e-3 {
		t.Fatalf("timeline value at end = %v, want %d", s.playbackBar.Timeline().Value(), total)
	}
}

func TestMazeSceneStepBack(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep() // Discover 0
	s.manualStep() // Visit 0
	s.manualStep() // Discover 1
	if s.pulse == nil {
		t.Fatal("expected pulse after manual steps")
	}

	s.stepBack()
	if s.player.Cursor() != 2 || s.player.Playing() {
		t.Fatalf("after first stepBack: cursor=%d playing=%v, want 2 false", s.player.Cursor(), s.player.Playing())
	}
	if s.last != (Step{Kind: Visit, Index: 0}) || !s.hasLast {
		t.Fatalf("last after first stepBack = %+v (hasLast=%v), want Visit(0)", s.last, s.hasLast)
	}
	if s.pulse != nil {
		t.Fatal("stepBack should clear pulse")
	}
	if !s.visited[0] || s.frontier[0] || s.frontier[1] {
		t.Fatalf("state after first stepBack: visited0=%v frontier0=%v frontier1=%v", s.visited[0], s.frontier[0], s.frontier[1])
	}

	s.stepBack()
	if s.player.Cursor() != 1 || s.last != (Step{Kind: Discover, Index: 0}) {
		t.Fatalf("after second stepBack: cursor=%d last=%+v", s.player.Cursor(), s.last)
	}
	if s.visited[0] || !s.frontier[0] {
		t.Fatalf("state after second stepBack: visited0=%v frontier0=%v", s.visited[0], s.frontier[0])
	}

	s.stepBack()
	if s.player.Cursor() != 0 || s.hasLast || s.last != (Step{}) {
		t.Fatalf("after third stepBack: cursor=%d last=%+v hasLast=%v", s.player.Cursor(), s.last, s.hasLast)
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

func TestMazeSceneTimelineDragSeeks(t *testing.T) {
	th := style.NewTheme()
	s := NewMazeScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)

	wantCursor := int(math.Round(0.5 * float64(s.player.Total())))

	var r input.Router
	var ops op.Ops
	gtx := mazeTestGtxAt(t0)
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
	want := replayMaze(s.walls, s.player.Steps(), wantCursor)
	if !slices.Equal(s.visited, want.visited) ||
		!slices.Equal(s.frontier, want.frontier) ||
		!slices.Equal(s.path, want.path) {
		t.Fatal("timeline drag should rebuild state from replay")
	}
	if s.last != want.last || s.hasLast != want.hasLast {
		t.Fatalf("last after drag = %+v (hasLast=%v), want %+v %v", s.last, s.hasLast, want.last, want.hasLast)
	}
	if s.pulse != nil {
		t.Fatal("timeline drag should clear pulse")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(wantCursor)) > 1e-3 {
		t.Fatalf("timeline value after drag = %v, want %d", s.playbackBar.Timeline().Value(), wantCursor)
	}
}

func TestMazeScenePulseAnimation(t *testing.T) {
	th := style.NewTheme()
	s := newMazeSceneWith(openWalls(), 0, 1)
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep()
	if s.pulse == nil {
		t.Fatal("step should start pulse animation")
	}
	if s.pulse.duration != basePulseDuration {
		t.Fatalf("pulse duration = %v, want %v", s.pulse.duration, basePulseDuration)
	}
	if s.pulse.index != 0 {
		t.Fatalf("pulse index = %d, want 0", s.pulse.index)
	}

	mid := t0.Add(basePulseDuration / 2)
	if dims := s.Element(th)(mazeTestGtxAt(mid)); dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("mid-animation render size = %v, want positive", dims.Size)
	}
	s.Update(mazeTestGtxAt(mid))
	if s.pulse == nil {
		t.Fatal("pulse ended before duration")
	}
	s.Update(mazeTestGtxAt(t0.Add(basePulseDuration)))
	if s.pulse != nil {
		t.Fatal("pulse should end after duration")
	}

	fast := newMazeSceneWith(openWalls(), 0, 1)
	fast.now = t0
	fast.player.SetSpeed(t0, 2)
	fast.manualStep()
	if fast.pulse == nil || fast.pulse.duration != basePulseDuration/2 {
		t.Fatalf("2x pulse = %+v, want duration %v", fast.pulse, basePulseDuration/2)
	}
	fast.Update(mazeTestGtxAt(t0.Add(basePulseDuration / 2)))
	if fast.pulse != nil {
		t.Fatal("2x pulse should end after half duration")
	}

	s.manualStep()
	s.seek(0)
	if s.pulse != nil {
		t.Fatal("seek should clear pulse")
	}
}

func TestMazeSceneEditWall(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 2)
	s.manualStep()

	s.setEditMode(editWall)
	s.editCell(5)

	if !s.walls[5] {
		t.Fatal("editCell in wall mode should toggle wall on")
	}
	if !slices.Equal(s.player.Steps(), BFSSteps(s.walls, s.start, s.end)) {
		t.Fatal("steps should rebuild after wall edit")
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("cursor/playing after edit = %d/%v, want 0 false", s.player.Cursor(), s.player.Playing())
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after edit = %v, want 2", s.player.Speed())
	}
	if got := s.stats(); got != (mazeStats{}) {
		t.Fatalf("stats after edit = %+v, want zero", got)
	}
	if s.hasLast || s.last != (Step{}) || s.pulse != nil {
		t.Fatalf("step state after edit: last=%+v hasLast=%v pulse=%v", s.last, s.hasLast, s.pulse)
	}
	if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
		t.Fatalf("timeline value after edit = %v, want 0", s.playbackBar.Timeline().Value())
	}

	beforeSteps := s.player.Total()
	s.editCell(s.start)
	s.editCell(s.end)
	if s.walls[s.start] || s.walls[s.end] || s.player.Total() != beforeSteps {
		t.Fatal("wall mode should ignore start/end cells")
	}

	s.editCell(5)
	if s.walls[5] {
		t.Fatal("second editCell should toggle wall off")
	}
	s.editCell(-1)
	s.editCell(mazeCols * mazeRows)
}

func TestMazeSceneEditStartEnd(t *testing.T) {
	walls := openWalls()
	walls[5] = true
	walls[6] = true
	s := newMazeSceneWith(walls, 0, 1)
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 4)
	s.manualStep()

	s.setEditMode(editStart)
	s.editCell(5)

	if s.start != 5 {
		t.Fatalf("start after edit = %d, want 5", s.start)
	}
	if s.walls[5] {
		t.Fatal("moving start onto wall should clear wall")
	}
	if !slices.Equal(s.player.Steps(), BFSSteps(s.walls, s.start, s.end)) {
		t.Fatal("steps should rebuild after moving start")
	}
	if s.player.Cursor() != 0 || s.player.Speed() != 4 {
		t.Fatalf("cursor/speed after edit = %d/%v, want 0/4", s.player.Cursor(), s.player.Speed())
	}
	if got := s.stats(); got != (mazeStats{}) {
		t.Fatalf("stats after edit = %+v, want zero", got)
	}

	s.editCell(s.start)
	s.editCell(s.end)
	if s.start != 5 || s.end != 1 {
		t.Fatalf("start mode should ignore start/end: start=%d end=%d", s.start, s.end)
	}

	s.setEditMode(editEnd)
	s.editCell(6)
	if s.end != 6 || s.walls[6] {
		t.Fatalf("end after edit = %d wall=%v, want 6 false", s.end, s.walls[6])
	}
	if !slices.Equal(s.player.Steps(), BFSSteps(s.walls, s.start, s.end)) {
		t.Fatal("steps should rebuild after moving end")
	}

	s.editCell(s.start)
	s.editCell(s.end)
	if s.end != 6 {
		t.Fatalf("end mode should ignore start/end, end=%d", s.end)
	}
}

func TestMazeSceneNoPath(t *testing.T) {
	walls := openWalls()
	walls[1] = true
	walls[mazeCols] = true
	s := newMazeSceneWith(walls, 0, 2)

	for !s.player.Done() {
		s.manualStep()
	}
	if got := s.statusText(); got != "未找到路径" {
		t.Fatalf("statusText = %q, want 未找到路径", got)
	}
	if s.path[s.end] {
		t.Fatal("no-path search should not mark end in path")
	}
	if got := s.stats(); got.Path != 0 {
		t.Fatalf("stats path = %d, want 0", got.Path)
	}
	if s.last != (Step{Kind: Done}) {
		t.Fatalf("last = %+v, want Done", s.last)
	}

	s.setEditMode(editWall)
	s.editCell(1)
	if s.walls[1] {
		t.Fatal("editCell should remove wall at 1")
	}
	for !s.player.Done() {
		s.manualStep()
	}
	if got := s.statusText(); got != "寻路完成" {
		t.Fatalf("statusText after opening path = %q, want 寻路完成", got)
	}
}

func TestMazeSceneClickEditsCell(t *testing.T) {
	th := style.NewTheme()
	s := newMazeSceneWith(openWalls(), 0, 1)
	s.Element(th)(mazeTestGtxAt(time.Unix(100, 0)))

	target := 17
	center := cellCenter(t, s, target)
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
	if !s.walls[target] {
		t.Fatal("primary click should toggle wall by default")
	}
	if s.player.Cursor() != 0 {
		t.Fatalf("cursor after edit = %d, want 0", s.player.Cursor())
	}

	other := 18
	otherCenter := cellCenter(t, s, other)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: otherCenter,
	})
	if s.walls[other] {
		t.Fatal("secondary click should not edit maze")
	}

	s.setEditMode(editStart)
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
	if s.start != target || s.walls[target] {
		t.Fatalf("click with start mode: start=%d wall=%v, want %d false", s.start, s.walls[target], target)
	}
	if !slices.Equal(s.player.Steps(), BFSSteps(s.walls, s.start, s.end)) {
		t.Fatal("click edit should rebuild steps")
	}
}

func TestMazeSceneInspectText(t *testing.T) {
	th := style.NewTheme()
	s := newMazeSceneWith(openWalls(), 0, 1)
	s.Element(th)(mazeTestGtxAt(time.Unix(100, 0)))

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: cellCenter(t, s, 0),
	})
	if got := s.inspectText(); got != "编辑：墙体（点击切换） · 悬停 (0,0) 起点 · 起点不可改为墙体" {
		t.Fatalf("inspectText = %q", got)
	}

	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: cellCenter(t, s, 2),
	})
	if got := s.inspectText(); got != "编辑：墙体（点击切换） · 悬停 (2,0) 空地 · 点击添加墙体" {
		t.Fatalf("inspectText over empty cell in wall mode = %q", got)
	}
	s.walls[2] = true
	if got := s.inspectText(); got != "编辑：墙体（点击切换） · 悬停 (2,0) 墙壁 · 点击移除墙体" {
		t.Fatalf("inspectText over wall in wall mode = %q", got)
	}
	s.walls[2] = false

	s.setEditMode(editEnd)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: cellCenter(t, s, 0),
	})
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 (0,0) 起点 · 起点不可设为终点" {
		t.Fatalf("inspectText in end mode = %q", got)
	}
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: cellCenter(t, s, 2),
	})
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 (2,0) 空地 · 点击设为终点" {
		t.Fatalf("inspectText over empty cell = %q", got)
	}
	s.walls[2] = true
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 (2,0) 墙壁 · 点击清除墙体并设为终点" {
		t.Fatalf("inspectText over wall in end mode = %q", got)
	}
	s.walls[2] = false
	s.handlePointerEvent(pointer.Event{Kind: pointer.Leave})
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 滚轮缩放 · 拖动平移" {
		t.Fatalf("inspectText after Leave = %q", got)
	}
}

func TestMazeSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := newMazeSceneWith(openWalls(), 0, 1)
	s.Element(th)(mazeTestGtxAt(time.Unix(100, 0)))
	target := 17
	center := cellCenter(t, s, target)

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := mazeTestGtxAt(time.Unix(100, 0))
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
	if !s.walls[target] {
		t.Fatal("routed click should toggle wall")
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
	s.walls[target] = false
	before := s.camera.Offset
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
	if s.walls[target] {
		t.Fatal("routed Drag release should not toggle wall")
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != canvas.NoCell {
		t.Fatalf("hovered after routed Leave = %d, want NoCell", s.hovered)
	}
}

func TestMazeSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := NewMazeScene()

	cases := []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(560, 320), scale: 1},
		{size: image.Pt(1600, 1200), scale: 2},
	}

	var prev canvas.GridViewport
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

		for _, index := range []int{0, 16, 77, 133, mazeCols*mazeRows - 1} {
			center := cellCenter(t, s, index)
			if got := s.hitTestCell(center); got != index {
				t.Fatalf(
					"case %d (size %v scale %v): hit center of cell %d = %d, want %d",
					i,
					tc.size,
					tc.scale,
					index,
					got,
					index,
				)
			}
		}
		if got := s.hitTestCell(f32.Pt(0, 0)); got != canvas.NoCell {
			t.Fatalf("case %d: hit outside grid = %d, want NoCell", i, got)
		}
	}
}

func TestMazeSceneCycleSpeed(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)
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

func TestMazeSceneRenders(t *testing.T) {
	th := style.NewTheme()
	s := NewMazeScene()

	dims := s.Element(th)(mazeTestGtxAt(time.Time{}))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("scene size = %v, want positive", dims.Size)
	}
	if s.Name() != "maze" {
		t.Fatalf("Name = %q, want maze", s.Name())
	}
}

func TestMazeSceneButtonStates(t *testing.T) {
	s := newMazeSceneWith(openWalls(), 0, 1)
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
	if !s.wallButton.Active() || s.startButton.Active() || s.endButton.Active() {
		t.Fatalf(
			"initial edit mode buttons active: wall=%v start=%v end=%v",
			s.wallButton.Active(),
			s.startButton.Active(),
			s.endButton.Active(),
		)
	}

	s.setEditMode(editStart)
	s.syncButtons()
	if s.wallButton.Active() || !s.startButton.Active() || s.endButton.Active() {
		t.Fatalf(
			"start mode buttons active: wall=%v start=%v end=%v",
			s.wallButton.Active(),
			s.startButton.Active(),
			s.endButton.Active(),
		)
	}
	s.setEditMode(editEnd)
	s.syncButtons()
	if s.wallButton.Active() || s.startButton.Active() || !s.endButton.Active() {
		t.Fatalf(
			"end mode buttons active: wall=%v start=%v end=%v",
			s.wallButton.Active(),
			s.startButton.Active(),
			s.endButton.Active(),
		)
	}

	s.playbackBar.CycleSpeed(s.now)
	s.syncButtons()
	if s.playbackBar.SpeedButton().Text() != "速度 2x" || !s.playbackBar.SpeedButton().Active() {
		t.Fatalf("after speed cycle: active=%v text=%q", s.playbackBar.SpeedButton().Active(), s.playbackBar.SpeedButton().Text())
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

func TestMazeSceneThemeToggle(t *testing.T) {
	th := style.NewTheme()
	s := NewMazeScene()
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
	if !s.viewportValid {
		t.Fatal("dark render should keep viewport valid")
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

func TestMazeSceneCameraZoomPanAndReset(t *testing.T) {
	th := style.NewTheme()
	s := NewMazeScene()
	gtx := mazeTestGtxAt(time.Unix(100, 0))
	s.Element(th)(gtx)
	s.syncButtons()
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("initial zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}

	anchor := f32.Pt(400, 300)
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

	target := 17
	rect := s.viewport.CellRectAt(target)
	world := f32.Pt(float32(rect.Min.X+rect.Dx()/2), float32(rect.Min.Y+rect.Dy()/2))
	screen := s.camera.WorldToScreen(world)
	if got := s.hitTestCell(screen); got != target {
		t.Fatalf("zoomed hit test = %d, want %d", got, target)
	}
	if dims := s.Element(th)(gtx); dims.Size != gtx.Constraints.Max {
		t.Fatalf("zoomed render size = %v, want %v", dims.Size, gtx.Constraints.Max)
	}

	before := s.camera.Offset
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Drag,
		Source:   pointer.Mouse,
		Position: screen.Add(f32.Pt(24, 12)),
	})
	after := s.camera.Offset
	if after.X <= before.X || after.Y <= before.Y {
		t.Fatalf("offset after drag = %v, want > %v", after, before)
	}
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: screen.Add(f32.Pt(24, 12)),
	})
	if s.walls[target] {
		t.Fatal("drag release should not edit wall")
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
