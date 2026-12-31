package main

import (
	"fmt"
	"image"
	"math"
	"reflect"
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

	"github.com/rocwg/gorogio/style"
)

func dijkstraTestGtxAt(now time.Time) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func dijkstraNodeCenter(t *testing.T, s *DijkstraScene, index int) f32.Point {
	t.Helper()
	if !s.viewportValid {
		t.Fatal("viewport not initialized; render scene first")
	}
	if !s.viewport.validNode(index) {
		t.Fatalf("node index %d out of range", index)
	}
	return s.viewport.Nodes[index]
}

func TestDijkstraSceneManualStepSolves(t *testing.T) {
	s := NewDijkstraScene()

	for !s.player.Done() {
		s.manualStep()
	}

	if !s.state.pathNodes[s.source] || !s.state.pathNodes[s.target] {
		t.Fatalf("path should include source %d and target %d", s.source, s.target)
	}
	wantPath := []int{0, 2, 3, 6, 5, 7}
	for i, ok := range s.state.pathNodes {
		if ok != slices.Contains(wantPath, i) {
			t.Fatalf("pathNodes[%d] = %v, want %v", i, ok, slices.Contains(wantPath, i))
		}
	}
	wantEdges := []int{1, 5, 7, 10, 11}
	for i, ok := range s.state.pathEdges {
		if ok != slices.Contains(wantEdges, i) {
			t.Fatalf("pathEdges[%d] = %v, want %v", i, ok, slices.Contains(wantEdges, i))
		}
	}
	if s.state.last != (Step{Kind: Done}) {
		t.Fatalf("last = %+v, want Done", s.state.last)
	}
	if got := s.statusText(); got != "最短路完成：A → H = 12" {
		t.Fatalf("statusText = %q, want 最短路完成：A → H = 12", got)
	}
	if got := s.statsText(); got != "已确定 8 · 边界 0 · 更新 11" {
		t.Fatalf("statsText = %q, want 已确定 8 · 边界 0 · 更新 11", got)
	}

	beforeCursor := s.player.Cursor()
	beforeStatus := s.statusText()
	s.manualStep()
	if s.player.Cursor() != beforeCursor || s.statusText() != beforeStatus {
		t.Fatal("manualStep after Done should be a no-op")
	}
}

func TestDijkstraSceneFirstSteps(t *testing.T) {
	s := NewDijkstraScene()

	if s.player.Total() != 27 {
		t.Fatalf("total steps = %d, want 27", s.player.Total())
	}
	wantInitial := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放」或「单步」开始", s.player.Total())
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("initial statusText = %q, want %q", got, wantInitial)
	}
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停节点查看距离 · 滚轮缩放 · 拖动平移" {
		t.Fatalf("initial inspectText = %q", got)
	}

	s.manualStep()
	if s.state.last != (Step{Kind: Visit, Node: 0, NewDist: 0}) {
		t.Fatalf("first step = %+v, want Visit A", s.state.last)
	}
	if !s.state.settled[0] || s.state.frontier[0] || s.state.dist[0] != 0 || s.state.active != 0 {
		t.Fatalf("after Visit A: dist=%v frontier=%v settled=%v active=%d", s.state.dist, s.state.frontier, s.state.settled, s.state.active)
	}
	if got := s.statusText(); got != "确定 A 最短距离 = 0（1/27 · 1x）" {
		t.Fatalf("status after first step = %q", got)
	}
	if got := s.statsText(); got != "已确定 1 · 边界 0 · 更新 0" {
		t.Fatalf("stats after first step = %q", got)
	}
	if s.pulse == nil || s.pulse.node != 0 || s.pulse.duration != basePulseDuration {
		t.Fatalf("pulse after Visit A = %+v", s.pulse)
	}

	s.manualStep()
	wantRelaxAB := Step{
		Kind:    Relax,
		From:    0,
		To:      1,
		Edge:    0,
		Weight:  4,
		OldDist: -1,
		NewDist: 4,
		Updated: true,
	}
	if s.state.last != wantRelaxAB {
		t.Fatalf("second step = %+v, want %+v", s.state.last, wantRelaxAB)
	}
	if s.state.dist[1] != 4 || !s.state.frontier[1] || s.state.settled[1] || s.state.active != 0 {
		t.Fatalf("after Relax A->B: dist=%v frontier=%v settled=%v active=%d", s.state.dist, s.state.frontier, s.state.settled, s.state.active)
	}
	if got := s.statusText(); got != "松弛 A → B (权重 4)：暂定 4（2/27 · 1x）" {
		t.Fatalf("status after second step = %q", got)
	}
	if got := s.statsText(); got != "已确定 1 · 边界 1 · 更新 1" {
		t.Fatalf("stats after second step = %q", got)
	}
	if s.pulse == nil || s.pulse.node != 1 {
		t.Fatalf("pulse after Relax A->B = %+v", s.pulse)
	}

	s.manualStep()
	if got := s.statusText(); got != "松弛 A → C (权重 2)：暂定 2（3/27 · 1x）" {
		t.Fatalf("status after third step = %q", got)
	}
	if got := s.statsText(); got != "已确定 1 · 边界 2 · 更新 2" {
		t.Fatalf("stats after third step = %q", got)
	}

	s.manualStep()
	if got := s.statusText(); got != "松弛 A → D (权重 8)：暂定 8（4/27 · 1x）" {
		t.Fatalf("status after fourth step = %q", got)
	}
	if got := s.statsText(); got != "已确定 1 · 边界 3 · 更新 3" {
		t.Fatalf("stats after fourth step = %q", got)
	}

	s.manualStep()
	if s.state.last != (Step{Kind: Visit, Node: 2, NewDist: 2}) {
		t.Fatalf("fifth step = %+v, want Visit C", s.state.last)
	}
	if !s.state.settled[2] || s.state.frontier[2] || s.state.active != 2 {
		t.Fatalf("after Visit C: frontier=%v settled=%v active=%d", s.state.frontier, s.state.settled, s.state.active)
	}
	if got := s.statusText(); got != "确定 C 最短距离 = 2（5/27 · 1x）" {
		t.Fatalf("status after fifth step = %q", got)
	}
	if got := s.statsText(); got != "已确定 2 · 边界 2 · 更新 3" {
		t.Fatalf("stats after fifth step = %q", got)
	}

	s.manualStep()
	if s.state.last != (Step{Kind: Relax, From: 2, To: 1, Edge: 3, Weight: 1, OldDist: 4, NewDist: 3, Updated: true}) {
		t.Fatalf("sixth step = %+v, want Relax C->B 4->3", s.state.last)
	}
	if got := s.statusText(); got != "松弛 C → B (权重 1)：4 → 3（6/27 · 1x）" {
		t.Fatalf("status after sixth step = %q", got)
	}
	if got := s.statsText(); got != "已确定 2 · 边界 2 · 更新 4" {
		t.Fatalf("stats after sixth step = %q", got)
	}
}

func TestDijkstraSceneAutoPlay(t *testing.T) {
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)

	s.now = t0
	s.player.Toggle(t0)

	s.Update(dijkstraTestGtxAt(t0))
	if s.state.last != (Step{Kind: Visit, Node: 0, NewDist: 0}) {
		t.Fatalf("last after first frame = %+v, want Visit A", s.state.last)
	}
	if got := s.statusText(); got != "播放中 · 确定 A 最短距离 = 0（1/27 · 1x）" {
		t.Fatalf("status while playing = %q", got)
	}
	if s.pulse == nil || s.pulse.node != 0 {
		t.Fatalf("pulse after first frame = %+v, want node 0", s.pulse)
	}

	s.Update(dijkstraTestGtxAt(t0.Add(baseStepInterval)))
	if s.state.last != (Step{Kind: Relax, From: 0, To: 1, Edge: 0, Weight: 4, OldDist: -1, NewDist: 4, Updated: true}) {
		t.Fatalf("last after interval = %+v, want Relax A->B", s.state.last)
	}
	if got := s.statusText(); got != "播放中 · 松弛 A → B (权重 4)：暂定 4（2/27 · 1x）" {
		t.Fatalf("status after interval = %q", got)
	}
	if s.pulse == nil || s.pulse.node != 1 {
		t.Fatalf("pulse after interval = %+v, want node 1", s.pulse)
	}

	s.Update(dijkstraTestGtxAt(t0.Add(baseStepInterval * 30)))
	if !s.player.Done() || s.player.Playing() {
		t.Fatalf("after long interval: done=%v playing=%v, want done and paused", s.player.Done(), s.player.Playing())
	}
	if s.pulse != nil {
		t.Fatalf("pulse after Done = %+v, want nil", s.pulse)
	}
	if got := s.statusText(); got != "最短路完成：A → H = 12" {
		t.Fatalf("final auto status = %q", got)
	}
}

func TestDijkstraSceneSeekRebuildsState(t *testing.T) {
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	target := 10
	for i := 0; i < target; i++ {
		s.manualStep()
	}
	want := replayDijkstra(s.graph, s.player.Steps(), target)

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
	if !reflect.DeepEqual(s.state, want) {
		t.Fatalf("state after seek mismatch:\ngot  %+v\nwant %+v", s.state, want)
	}
	if s.pulse != nil {
		t.Fatal("seek should clear pulse animation")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(target)) > 1e-3 {
		t.Fatalf("timeline value after seek = %v, want %d", s.playbackBar.Timeline().Value(), target)
	}

	s.seek(0)
	if s.state.hasLast || s.state.last != (Step{}) || s.player.Playing() {
		t.Fatalf("after seek(0): last=%+v hasLast=%v playing=%v", s.state.last, s.state.hasLast, s.player.Playing())
	}
	if s.state.active != noNode {
		t.Fatalf("active after seek(0) = %d, want noNode", s.state.active)
	}
	if got := s.stats(); got != (graphStats{}) {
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
	if !s.player.Done() || !s.state.pathNodes[s.target] || s.statusText() != "最短路完成：A → H = 12" {
		t.Fatalf("after seek(total): done=%v pathEnd=%v status=%q", s.player.Done(), s.state.pathNodes[s.target], s.statusText())
	}
	if s.state.last != (Step{Kind: Done}) {
		t.Fatalf("last at end = %+v, want Done", s.state.last)
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(total)) > 1e-3 {
		t.Fatalf("timeline value at end = %v, want %d", s.playbackBar.Timeline().Value(), total)
	}

	s.seek(total + 5)
	if s.player.Cursor() != total || !s.player.Done() {
		t.Fatalf("seek beyond total: cursor=%d done=%v, want %d true", s.player.Cursor(), s.player.Done(), total)
	}
}

func TestDijkstraSceneStepBack(t *testing.T) {
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep()
	s.manualStep()
	s.manualStep()
	if s.pulse == nil {
		t.Fatal("expected pulse after manual steps")
	}

	s.stepBack()
	if s.player.Cursor() != 2 || s.player.Playing() {
		t.Fatalf("after first stepBack: cursor=%d playing=%v, want 2 false", s.player.Cursor(), s.player.Playing())
	}
	if s.state.last != (Step{Kind: Relax, From: 0, To: 1, Edge: 0, Weight: 4, OldDist: -1, NewDist: 4, Updated: true}) {
		t.Fatalf("last after first stepBack = %+v", s.state.last)
	}
	if s.pulse != nil {
		t.Fatal("stepBack should clear pulse")
	}
	if !s.state.frontier[1] || s.state.frontier[2] || s.state.dist[1] != 4 || s.state.active != 0 {
		t.Fatalf("state after first stepBack: dist=%v frontier=%v active=%d", s.state.dist, s.state.frontier, s.state.active)
	}

	s.stepBack()
	if s.player.Cursor() != 1 || s.state.last != (Step{Kind: Visit, Node: 0, NewDist: 0}) {
		t.Fatalf("after second stepBack: cursor=%d last=%+v", s.player.Cursor(), s.state.last)
	}
	if s.state.dist[1] != noDistance || s.state.frontier[1] || !s.state.settled[0] {
		t.Fatalf("state after second stepBack: dist=%v frontier=%v settled=%v", s.state.dist, s.state.frontier, s.state.settled)
	}

	s.stepBack()
	if s.player.Cursor() != 0 || s.state.hasLast || s.state.last != (Step{}) {
		t.Fatalf("after third stepBack: cursor=%d last=%+v hasLast=%v", s.player.Cursor(), s.state.last, s.state.hasLast)
	}
	if s.state.active != noNode {
		t.Fatalf("active after third stepBack = %d, want noNode", s.state.active)
	}

	s.stepBack()
	if s.player.Cursor() != 0 || s.state.hasLast {
		t.Fatalf("stepBack at start changed state: cursor=%d hasLast=%v", s.player.Cursor(), s.state.hasLast)
	}

	s.player.Toggle(t0)
	s.stepBack()
	if s.player.Playing() {
		t.Fatal("stepBack at start should pause playback")
	}
}

func TestDijkstraSceneTimelineDragSeeks(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)

	wantCursor := int(math.Round(0.5 * float64(s.player.Total())))

	var r input.Router
	var ops op.Ops
	gtx := dijkstraTestGtxAt(t0)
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
	want := replayDijkstra(s.graph, s.player.Steps(), wantCursor)
	if !reflect.DeepEqual(s.state, want) {
		t.Fatal("timeline drag should rebuild state from replay")
	}
	if s.pulse != nil {
		t.Fatal("timeline drag should clear pulse")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(wantCursor)) > 1e-3 {
		t.Fatalf("timeline value after drag = %v, want %d", s.playbackBar.Timeline().Value(), wantCursor)
	}
}

func TestDijkstraScenePulseAnimation(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	s.manualStep()
	if s.pulse == nil {
		t.Fatal("step should start pulse animation")
	}
	if s.pulse.duration != basePulseDuration {
		t.Fatalf("pulse duration = %v, want %v", s.pulse.duration, basePulseDuration)
	}
	if s.pulse.node != 0 {
		t.Fatalf("pulse node = %d, want 0", s.pulse.node)
	}

	mid := t0.Add(basePulseDuration / 2)
	if dims := s.Element(th)(dijkstraTestGtxAt(mid)); dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("mid-animation render size = %v, want positive", dims.Size)
	}
	s.Update(dijkstraTestGtxAt(mid))
	if s.pulse == nil {
		t.Fatal("pulse ended before duration")
	}
	s.Update(dijkstraTestGtxAt(t0.Add(basePulseDuration)))
	if s.pulse != nil {
		t.Fatal("pulse should end after duration")
	}

	fast := NewDijkstraScene()
	fast.now = t0
	fast.player.SetSpeed(t0, 2)
	fast.manualStep()
	if fast.pulse == nil || fast.pulse.duration != basePulseDuration/2 {
		t.Fatalf("2x pulse = %+v, want duration %v", fast.pulse, basePulseDuration/2)
	}
	fast.Update(dijkstraTestGtxAt(t0.Add(basePulseDuration / 2)))
	if fast.pulse != nil {
		t.Fatal("2x pulse should end after half duration")
	}

	s.manualStep()
	s.seek(0)
	if s.pulse != nil {
		t.Fatal("seek should clear pulse")
	}
}

func TestDijkstraSceneEditSourceTarget(t *testing.T) {
	s := NewDijkstraScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 2)
	s.manualStep()

	oldPlayer := s.player
	s.setEditMode(editSource)
	s.editNode(1)

	if s.source != 1 {
		t.Fatalf("source after edit = %d, want 1", s.source)
	}
	if s.player == oldPlayer {
		t.Fatal("editing source should replace player")
	}
	if !slices.Equal(s.player.Steps(), DijkstraSteps(s.graph, s.source, s.target)) {
		t.Fatal("steps should rebuild after moving source")
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("cursor/playing after edit = %d/%v, want 0 false", s.player.Cursor(), s.player.Playing())
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after edit = %v, want 2", s.player.Speed())
	}
	if got := s.stats(); got != (graphStats{}) {
		t.Fatalf("stats after edit = %+v, want zero", got)
	}
	if s.state.hasLast || s.state.last != (Step{}) || s.pulse != nil {
		t.Fatalf("step state after edit: last=%+v hasLast=%v pulse=%v", s.state.last, s.state.hasLast, s.pulse)
	}
	if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
		t.Fatalf("timeline value after edit = %v, want 0", s.playbackBar.Timeline().Value())
	}

	beforeSteps := s.player.Total()
	s.editNode(1)
	s.editNode(s.target)
	s.editNode(-1)
	s.editNode(len(s.graph.Nodes))
	if s.source != 1 || s.player.Total() != beforeSteps {
		t.Fatal("source mode should ignore current endpoints and invalid nodes")
	}

	s.setEditMode(editTarget)
	s.editNode(s.source)
	s.editNode(s.target)
	if s.target != 7 {
		t.Fatalf("target mode should ignore current endpoints, target=%d", s.target)
	}
	s.editNode(2)
	if s.target != 2 {
		t.Fatalf("target after edit = %d, want 2", s.target)
	}
	if !slices.Equal(s.player.Steps(), DijkstraSteps(s.graph, s.source, s.target)) {
		t.Fatal("steps should rebuild after moving target")
	}
	if s.player.Speed() != 2 || s.player.Cursor() != 0 {
		t.Fatalf("after target edit: speed=%v cursor=%d, want 2/0", s.player.Speed(), s.player.Cursor())
	}

	s.setEditMode(editSource)
	s.editNode(s.target)
	if s.source != 1 {
		t.Fatalf("source mode should not move source onto target, source=%d", s.source)
	}

	s.playbackBar.CycleSpeed(t0)
	s.syncButtons()
	if s.player.Speed() != 4 {
		t.Fatalf("playback bar should drive replaced player, speed=%v want 4", s.player.Speed())
	}
	if got := s.playbackBar.SpeedButton().Text(); got != "速度 4x" {
		t.Fatalf("speed button text = %q, want 速度 4x", got)
	}
}

func TestDijkstraSceneNoPathAndRecover(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A", Pos: f32.Pt(0, 0)},
			{Label: "B", Pos: f32.Pt(100, 0)},
			{Label: "C", Pos: f32.Pt(200, 0)},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 4},
		},
	}
	s := newDijkstraSceneWith(g, 0, 2)

	for !s.player.Done() {
		s.manualStep()
	}
	if got := s.statusText(); got != "目标不可达" {
		t.Fatalf("statusText = %q, want 目标不可达", got)
	}
	if s.state.pathNodes[s.target] {
		t.Fatal("unreachable target should not be marked in path")
	}
	if got, want := s.stats(), (graphStats{Settled: 2, Updates: 1}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
	if got := s.statsText(); got != "已确定 2 · 边界 0 · 更新 1" {
		t.Fatalf("statsText = %q, want 已确定 2 · 边界 0 · 更新 1", got)
	}
	if s.state.last != (Step{Kind: Done}) {
		t.Fatalf("last = %+v, want Done", s.state.last)
	}

	s.setEditMode(editTarget)
	s.editNode(1)
	for !s.player.Done() {
		s.manualStep()
	}
	if got := s.statusText(); got != "最短路完成：A → B = 4" {
		t.Fatalf("statusText after moving target = %q", got)
	}
	if !s.state.pathNodes[0] || !s.state.pathNodes[1] {
		t.Fatalf("path after moving target = %v", s.state.pathNodes)
	}
}

func TestDijkstraSceneSourceEqualsTarget(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A", Pos: f32.Pt(0, 0)},
			{Label: "B", Pos: f32.Pt(100, 0)},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 1},
		},
	}
	s := newDijkstraSceneWith(g, 0, 0)
	if s.player.Total() != 3 {
		t.Fatalf("total steps = %d, want 3", s.player.Total())
	}

	s.manualStep()
	if got := s.statusText(); got != "确定 A 最短距离 = 0（1/3 · 1x）" {
		t.Fatalf("first status = %q", got)
	}
	s.manualStep()
	if got := s.statusText(); got != "回溯路径 A（2/3 · 1x）" {
		t.Fatalf("path status = %q", got)
	}
	if s.pulse == nil || s.pulse.node != 0 {
		t.Fatalf("path pulse = %+v, want node 0", s.pulse)
	}
	s.manualStep()
	if got := s.statusText(); got != "最短路完成：A → A = 0" {
		t.Fatalf("final status = %q", got)
	}
	if !s.state.pathNodes[0] {
		t.Fatal("source target node should be on path")
	}
}

func TestDijkstraSceneClickEditsNode(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0)))

	target := 3
	center := dijkstraNodeCenter(t, s, target)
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
	if s.source != target {
		t.Fatalf("source after click = %d, want %d", s.source, target)
	}
	if s.player.Cursor() != 0 {
		t.Fatalf("cursor after edit = %d, want 0", s.player.Cursor())
	}
	if !slices.Equal(s.player.Steps(), DijkstraSteps(s.graph, s.source, s.target)) {
		t.Fatal("click edit should rebuild steps")
	}

	other := 4
	otherCenter := dijkstraNodeCenter(t, s, other)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: otherCenter,
	})
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: otherCenter,
	})
	if s.source != target {
		t.Fatalf("secondary click changed source to %d, want %d", s.source, target)
	}

	s.setEditMode(editTarget)
	endCenter := dijkstraNodeCenter(t, s, 5)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: endCenter,
	})
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: endCenter,
	})
	if s.target != 5 {
		t.Fatalf("target after click = %d, want 5", s.target)
	}
}

func TestDijkstraSceneInspectText(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0)))

	moveTo := func(index int) {
		s.handlePointerEvent(pointer.Event{
			Kind:     pointer.Move,
			Source:   pointer.Mouse,
			Position: dijkstraNodeCenter(t, s, index),
		})
	}

	moveTo(0)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 A 起点 · 暂定距离 0 · 当前起点" {
		t.Fatalf("inspectText over source = %q", got)
	}
	moveTo(1)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 B 未访问 · 暂定距离 ∞ · 点击设为起点" {
		t.Fatalf("inspectText over unvisited node = %q", got)
	}
	moveTo(7)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 H 终点 · 暂定距离 ∞ · 终点不可设为起点" {
		t.Fatalf("inspectText over target in source mode = %q", got)
	}

	s.seek(5)
	moveTo(2)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 C 已确定 · 暂定距离 2 · 点击设为起点" {
		t.Fatalf("inspectText over settled node = %q", got)
	}

	s.seek(s.player.Total())
	moveTo(2)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 C 路径 · 暂定距离 2 · 点击设为起点" {
		t.Fatalf("inspectText over path node = %q", got)
	}

	s.seek(2)
	moveTo(1)
	if got := s.inspectText(); got != "编辑：起点（点击移动） · 悬停 B 边界 · 暂定距离 4 · 点击设为起点" {
		t.Fatalf("inspectText over frontier node = %q", got)
	}

	s.seek(0)
	s.setEditMode(editTarget)
	moveTo(0)
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 A 起点 · 暂定距离 0 · 起点不可设为终点" {
		t.Fatalf("inspectText over source in target mode = %q", got)
	}
	moveTo(7)
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 H 终点 · 暂定距离 ∞ · 当前终点" {
		t.Fatalf("inspectText over target in target mode = %q", got)
	}
	moveTo(1)
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 B 未访问 · 暂定距离 ∞ · 点击设为终点" {
		t.Fatalf("inspectText over unvisited node in target mode = %q", got)
	}

	s.seek(2)
	moveTo(1)
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停 B 边界 · 暂定距离 4 · 点击设为终点" {
		t.Fatalf("inspectText over frontier node in target mode = %q", got)
	}

	s.handlePointerEvent(pointer.Event{Kind: pointer.Leave})
	if got := s.inspectText(); got != "编辑：终点（点击移动） · 悬停节点查看距离 · 滚轮缩放 · 拖动平移" {
		t.Fatalf("inspectText after Leave = %q", got)
	}
}

func TestDijkstraSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0)))
	target := 3
	center := dijkstraNodeCenter(t, s, target)

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := dijkstraTestGtxAt(time.Unix(100, 0))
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
	if s.source != target {
		t.Fatalf("routed click source = %d, want %d", s.source, target)
	}

	other := 4
	otherCenter := dijkstraNodeCenter(t, s, other)
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonSecondary,
		Position: otherCenter,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: otherCenter,
	})
	s.handleCanvasInput(gtx)
	if s.source != target {
		t.Fatalf("routed secondary click changed source to %d, want %d", s.source, target)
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

	world := s.viewport.Nodes[target]
	screen := s.camera.WorldToScreen(world)
	before := s.camera.Offset
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: screen,
	})
	s.handleCanvasInput(gtx)
	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Position: screen.Add(f32.Pt(24, 12)),
	})
	s.handleCanvasInput(gtx)
	if after := s.camera.Offset; after.X <= before.X || after.Y <= before.Y {
		t.Fatalf("offset after routed Drag = %v, want > %v", after, before)
	}
	r.Queue(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: screen.Add(f32.Pt(24, 12)),
	})
	s.handleCanvasInput(gtx)
	if s.source != target {
		t.Fatalf("routed drag release changed source to %d, want %d", s.source, target)
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != noNode {
		t.Fatalf("hovered after routed Leave = %d, want noNode", s.hovered)
	}
}

func TestDijkstraSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	if got := s.hitTestNode(f32.Pt(0, 0)); got != noNode {
		t.Fatalf("hitTest before render = %d, want noNode", got)
	}

	cases := []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(1000, 760), scale: 1},
		{size: image.Pt(1600, 1200), scale: 2},
	}

	var prev graphViewport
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
		if i > 0 && reflect.DeepEqual(s.viewport, prev) {
			t.Fatalf("case %d: viewport unchanged after resize/DPI change: %+v", i, s.viewport)
		}
		prev = s.viewport

		for _, index := range []int{0, 2, 4, 7} {
			center := dijkstraNodeCenter(t, s, index)
			if got := s.hitTestNode(center); got != index {
				t.Fatalf(
					"case %d (size %v scale %v): hit center of node %d = %d, want %d",
					i,
					tc.size,
					tc.scale,
					index,
					got,
					index,
				)
			}
		}
		if got := s.hitTestNode(f32.Pt(0, 0)); got != noNode {
			t.Fatalf("case %d: hit outside graph = %d, want noNode", i, got)
		}
	}
}

func TestDijkstraSceneCycleSpeed(t *testing.T) {
	s := NewDijkstraScene()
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

func TestDijkstraSceneRenders(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()

	dims := s.Element(th)(dijkstraTestGtxAt(time.Time{}))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("scene size = %v, want positive", dims.Size)
	}
	if s.Name() != "dijkstra" {
		t.Fatalf("Name = %q, want dijkstra", s.Name())
	}
}

func TestDijkstraSceneButtonStates(t *testing.T) {
	s := NewDijkstraScene()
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
	if !s.sourceButton.Active() || s.targetButton.Active() {
		t.Fatalf("initial edit mode buttons active: source=%v target=%v", s.sourceButton.Active(), s.targetButton.Active())
	}
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("initial zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}
	if s.themeButton.Text() != "深色" {
		t.Fatalf("initial theme button = %q, want 深色", s.themeButton.Text())
	}

	s.setEditMode(editTarget)
	s.syncButtons()
	if s.sourceButton.Active() || !s.targetButton.Active() {
		t.Fatalf("target mode buttons active: source=%v target=%v", s.sourceButton.Active(), s.targetButton.Active())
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

func TestDijkstraSceneThemeToggle(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0)))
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
	darkGtx := dijkstraTestGtxAt(time.Unix(100, 0))
	if dims := s.Element(th)(darkGtx); dims.Size != darkGtx.Constraints.Max {
		t.Fatalf("dark render size = %v, want %v", dims.Size, darkGtx.Constraints.Max)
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

func TestDijkstraSceneCameraZoomPanAndReset(t *testing.T) {
	th := style.NewTheme()
	s := NewDijkstraScene()
	s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0)))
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

	target := 3
	world := s.viewport.Nodes[target]
	screen := s.camera.WorldToScreen(world)
	if got := s.hitTestNode(screen); got != target {
		t.Fatalf("zoomed hit test = %d, want %d", got, target)
	}
	if dims := s.Element(th)(dijkstraTestGtxAt(time.Unix(100, 0))); dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("zoomed render size = %v, want positive", dims.Size)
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
	if s.source != 0 {
		t.Fatalf("drag release should not edit source, source=%d", s.source)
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
