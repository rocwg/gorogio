package main

import (
	"fmt"
	"image"
	"math"
	"reflect"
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

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/style"
)

func lifeTestGtxAt(now time.Time) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Now:         now,
		Ops:         new(op.Ops),
	}
}

func lifeCellCenter(t *testing.T, s *LifeScene, index int) f32.Point {
	t.Helper()
	if !s.viewportValid {
		t.Fatal("viewport not initialized; render scene first")
	}
	if !s.viewport.ValidCell(index) {
		t.Fatalf("cell index %d out of range", index)
	}
	rect := s.viewport.CellRectAt(index)
	return f32.Pt(
		float32((rect.Min.X+rect.Max.X)/2),
		float32((rect.Min.Y+rect.Max.Y)/2),
	)
}

func TestLifeSceneManualStepToEnd(t *testing.T) {
	s := NewLifeScene()

	if s.player.Total() != lifeGenerations {
		t.Fatalf("total steps = %d, want %d", s.player.Total(), lifeGenerations)
	}
	wantInitial := fmt.Sprintf(
		"共 %d 代 · 速度 1x，点击「播放」或「单步」开始",
		s.player.Total(),
	)
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("initial statusText = %q, want %q", got, wantInitial)
	}
	if got := s.inspectText(); got != "点击格子切换生死并重置 · 滚轮缩放 · 拖动平移" {
		t.Fatalf("initial inspectText = %q", got)
	}
	if got := s.statsText(); got != "第 0 代 · 存活 58 · 新生 0 · 消散 0" {
		t.Fatalf("initial statsText = %q", got)
	}

	for generation := 1; !s.player.Done(); generation++ {
		s.manualStep()
		if s.player.Cursor() != generation || s.state.generation != generation {
			t.Fatalf(
				"after step %d: cursor=%d state.generation=%d",
				generation,
				s.player.Cursor(),
				s.state.generation,
			)
		}
	}

	total := s.player.Total()
	if s.player.Cursor() != total || s.state.generation != total {
		t.Fatalf("final cursor/generation = %d/%d, want %d", s.player.Cursor(), s.state.generation, total)
	}
	wantDone := fmt.Sprintf(
		"第 %d 代 · 存活 %d · 已达到预生成上限（重置或点击格子继续）",
		s.state.generation,
		s.state.alive,
	)
	if got := s.statusText(); got != wantDone {
		t.Fatalf("done statusText = %q, want %q", got, wantDone)
	}
	last := s.state.last
	wantLabels := []string{
		fmt.Sprintf("第 %d 代", s.state.generation),
		fmt.Sprintf("存活 %d", s.state.alive),
		fmt.Sprintf("新生 %d", len(last.Born)),
		fmt.Sprintf("消散 %d", len(last.Died)),
	}
	if got := s.statsLabels(); !reflect.DeepEqual(got, wantLabels) {
		t.Fatalf("done statsLabels = %v, want %v", got, wantLabels)
	}
	if got := s.statsText(); got != strings.Join(wantLabels, " · ") {
		t.Fatalf("done statsText = %q", got)
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(total)) > 1e-3 {
		t.Fatalf("timeline value at done = %v, want %d", s.playbackBar.Timeline().Value(), total)
	}

	beforeCursor := s.player.Cursor()
	beforeStatus := s.statusText()
	beforeGeneration := s.state.generation
	beforeAlive := s.state.alive
	s.manualStep()
	if s.player.Cursor() != beforeCursor ||
		s.statusText() != beforeStatus ||
		s.state.generation != beforeGeneration ||
		s.state.alive != beforeAlive {
		t.Fatal("manualStep after Done should be a no-op")
	}
}

func TestLifeSceneInitialAndFirstStep(t *testing.T) {
	s := NewLifeScene()
	first := s.player.Steps()[0]

	s.manualStep()
	if !reflect.DeepEqual(s.state.last, first) {
		t.Fatalf("first step = %+v, want %+v", s.state.last, first)
	}
	if s.state.generation != 1 || !s.state.hasLast {
		t.Fatalf("state after first step: generation=%d hasLast=%v", s.state.generation, s.state.hasLast)
	}
	if s.state.alive != 58-len(first.Died)+len(first.Born) {
		t.Fatalf(
			"alive after first step = %d, want %d",
			s.state.alive,
			58-len(first.Died)+len(first.Born),
		)
	}
	if len(first.Born) == 0 || len(first.Died) == 0 {
		t.Fatalf("default board should have births and deaths in first step: born=%d died=%d", len(first.Born), len(first.Died))
	}

	born := make(map[int]bool, len(first.Born))
	for _, index := range first.Born {
		born[index] = true
	}
	died := make(map[int]bool, len(first.Died))
	for _, index := range first.Died {
		died[index] = true
	}
	for index := range s.state.cells {
		if s.state.born[index] != born[index] {
			t.Fatalf("born marker[%d] = %v, want %v", index, s.state.born[index], born[index])
		}
		if s.state.died[index] != died[index] {
			t.Fatalf("died marker[%d] = %v, want %v", index, s.state.died[index], died[index])
		}
		if born[index] && !s.state.cells[index] {
			t.Fatalf("born cell %d should be alive", index)
		}
		if died[index] && s.state.cells[index] {
			t.Fatalf("died cell %d should be dead", index)
		}
	}

	wantStatus := fmt.Sprintf(
		"第 1 代：存活 %d，新生 %d，消散 %d（1/%d · 1x）",
		s.state.alive,
		len(first.Born),
		len(first.Died),
		s.player.Total(),
	)
	if got := s.statusText(); got != wantStatus {
		t.Fatalf("status after first step = %q, want %q", got, wantStatus)
	}
	wantLabels := []string{
		"第 1 代",
		fmt.Sprintf("存活 %d", s.state.alive),
		fmt.Sprintf("新生 %d", len(first.Born)),
		fmt.Sprintf("消散 %d", len(first.Died)),
	}
	if got := s.statsLabels(); !reflect.DeepEqual(got, wantLabels) {
		t.Fatalf("statsLabels after first step = %v, want %v", got, wantLabels)
	}
	if math.Abs(s.playbackBar.Timeline().Value()-1) > 1e-3 {
		t.Fatalf("timeline value after first step = %v, want 1", s.playbackBar.Timeline().Value())
	}
}

func TestLifeSceneAutoPlay(t *testing.T) {
	s := NewLifeScene()
	t0 := time.Unix(100, 0)

	s.now = t0
	s.player.Toggle(t0)

	s.Update(lifeTestGtxAt(t0))
	if s.player.Cursor() != 1 || s.state.generation != 1 {
		t.Fatalf("after first frame: cursor=%d generation=%d, want 1", s.player.Cursor(), s.state.generation)
	}
	first := s.player.Steps()[0]
	wantPlaying := fmt.Sprintf(
		"播放中 · 第 1 代：存活 %d，新生 %d，消散 %d（1/%d · 1x）",
		s.state.alive,
		len(first.Born),
		len(first.Died),
		s.player.Total(),
	)
	if got := s.statusText(); got != wantPlaying {
		t.Fatalf("status while playing = %q, want %q", got, wantPlaying)
	}

	s.Update(lifeTestGtxAt(t0.Add(baseStepInterval)))
	if s.player.Cursor() != 2 || s.state.generation != 2 {
		t.Fatalf("after interval: cursor=%d generation=%d, want 2", s.player.Cursor(), s.state.generation)
	}
	if got := s.statusText(); !strings.HasPrefix(got, "播放中 · 第 2 代：") {
		t.Fatalf("playing status after interval = %q", got)
	}

	s.Update(lifeTestGtxAt(t0.Add(baseStepInterval * 60)))
	if !s.player.Done() || s.player.Playing() {
		t.Fatalf("after long interval: done=%v playing=%v, want done and paused", s.player.Done(), s.player.Playing())
	}
	if s.player.Cursor() != s.player.Total() || s.state.generation != s.player.Total() {
		t.Fatalf(
			"after long interval: cursor=%d generation=%d total=%d",
			s.player.Cursor(),
			s.state.generation,
			s.player.Total(),
		)
	}
	wantDone := fmt.Sprintf(
		"第 %d 代 · 存活 %d · 已达到预生成上限（重置或点击格子继续）",
		s.state.generation,
		s.state.alive,
	)
	if got := s.statusText(); got != wantDone {
		t.Fatalf("final auto status = %q, want %q", got, wantDone)
	}
}

func TestLifeSceneSeekAndStepBack(t *testing.T) {
	s := NewLifeScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	for i := 0; i < 10; i++ {
		s.manualStep()
	}
	s.player.Toggle(t0)
	if !s.player.Playing() {
		t.Fatal("expected playing before seek")
	}

	target := 4
	s.seek(target)
	if s.player.Cursor() != target || s.player.Playing() {
		t.Fatalf(
			"after seek: cursor=%d playing=%v, want %d false",
			s.player.Cursor(),
			s.player.Playing(),
			target,
		)
	}
	want := replayLife(s.board, s.player.Steps(), target)
	if !reflect.DeepEqual(s.state, want) {
		t.Fatal("state after seek mismatch")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(target)) > 1e-3 {
		t.Fatalf("timeline value after seek = %v, want %d", s.playbackBar.Timeline().Value(), target)
	}

	for cursor := target - 1; cursor >= 0; cursor-- {
		s.stepBack()
		if s.player.Cursor() != cursor || s.player.Playing() {
			t.Fatalf("after stepBack: cursor=%d playing=%v, want %d false", s.player.Cursor(), s.player.Playing(), cursor)
		}
		want = replayLife(s.board, s.player.Steps(), cursor)
		if !reflect.DeepEqual(s.state, want) {
			t.Fatalf("state after stepBack to %d mismatch", cursor)
		}
	}

	if s.state.hasLast || s.state.last.Generation != 0 || s.state.generation != 0 {
		t.Fatalf("at start: generation=%d last=%+v hasLast=%v", s.state.generation, s.state.last, s.state.hasLast)
	}
	if got := countLifeState(s.state); got != (lifeStats{Alive: 58}) {
		t.Fatalf("stats at start = %+v, want alive 58", got)
	}
	if got := s.statusText(); got != fmt.Sprintf(
		"共 %d 代 · 速度 1x，点击「播放」或「单步」开始",
		s.player.Total(),
	) {
		t.Fatalf("initial status after stepBack = %q", got)
	}

	s.player.Toggle(t0)
	s.stepBack()
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("stepBack at start: cursor=%d playing=%v, want 0 false", s.player.Cursor(), s.player.Playing())
	}

	total := s.player.Total()
	s.seek(total + 10)
	if s.player.Cursor() != total || !s.player.Done() {
		t.Fatalf("seek beyond total: cursor=%d done=%v, want %d true", s.player.Cursor(), s.player.Done(), total)
	}
	if !reflect.DeepEqual(s.state, replayLife(s.board, s.player.Steps(), total)) {
		t.Fatal("state after seek to end mismatch")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(total)) > 1e-3 {
		t.Fatalf("timeline value at end = %v, want %d", s.playbackBar.Timeline().Value(), total)
	}

	s.seek(-5)
	if s.player.Cursor() != 0 || s.player.Done() {
		t.Fatalf("seek below zero: cursor=%d done=%v, want 0 false", s.player.Cursor(), s.player.Done())
	}
	if !reflect.DeepEqual(s.state, replayLife(s.board, s.player.Steps(), 0)) {
		t.Fatal("state after seek below zero mismatch")
	}
}

func TestLifeSceneTimelineDragSeeks(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.Toggle(t0)

	wantCursor := int(math.Round(0.5 * float64(s.player.Total())))

	var r input.Router
	var ops op.Ops
	gtx := lifeTestGtxAt(t0)
	gtx.Constraints = layout.Exact(image.Pt(200, 60))
	gtx.Ops = &ops
	gtx.Source = r.Source()

	s.playbackBar.Timeline().Element(th)(gtx)
	r.Frame(&ops)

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
	want := replayLife(s.board, s.player.Steps(), wantCursor)
	if !reflect.DeepEqual(s.state, want) {
		t.Fatal("timeline drag should rebuild state from replay")
	}
	if math.Abs(s.playbackBar.Timeline().Value()-float64(wantCursor)) > 1e-3 {
		t.Fatalf("timeline value after drag = %v, want %d", s.playbackBar.Timeline().Value(), wantCursor)
	}
}

func TestLifeSceneEditCellRebuildsFromCurrentState(t *testing.T) {
	s := NewLifeScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 2)
	s.manualStep()
	s.manualStep()

	index := 5*lifeCols + 5
	if s.state.cells[index] {
		t.Fatalf("test cell %d should be dead before edit", index)
	}
	expected := append([]bool(nil), s.state.cells...)
	expected[index] = true
	oldPlayer := s.player

	s.editCell(index)
	if !reflect.DeepEqual(s.board, expected) {
		t.Fatal("editing cell should adopt current visible generation as new seed")
	}
	if s.player == oldPlayer {
		t.Fatal("editing cell should replace player")
	}
	if !reflect.DeepEqual(s.player.Steps(), LifeSteps(expected)) {
		t.Fatal("steps should rebuild from edited board")
	}
	if s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf("cursor/playing after edit = %d/%v, want 0 false", s.player.Cursor(), s.player.Playing())
	}
	if s.player.Speed() != 2 {
		t.Fatalf("speed after edit = %v, want 2", s.player.Speed())
	}
	if s.player.Total() != lifeGenerations {
		t.Fatalf("total after edit = %d, want %d", s.player.Total(), lifeGenerations)
	}
	if !reflect.DeepEqual(s.state, newLifeState(expected)) {
		t.Fatal("state after edit should reset to edited seed")
	}
	if got := s.stats(); got != (lifeStats{Generation: 0, Alive: countLifeAlive(expected)}) {
		t.Fatalf("stats after edit = %+v", got)
	}
	if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
		t.Fatalf("timeline value after edit = %v, want 0", s.playbackBar.Timeline().Value())
	}
	wantStatus := fmt.Sprintf(
		"共 %d 代 · 速度 2x，点击「播放」或「单步」开始",
		lifeGenerations,
	)
	if got := s.statusText(); got != wantStatus {
		t.Fatalf("status after edit = %q, want %q", got, wantStatus)
	}

	aliveIndex := -1
	for i, alive := range s.board {
		if alive {
			aliveIndex = i
			break
		}
	}
	if aliveIndex < 0 {
		t.Fatal("edited board should have a live cell")
	}
	expected2 := append([]bool(nil), s.board...)
	expected2[aliveIndex] = false
	beforeAlive := countLifeAlive(s.board)

	s.player.Toggle(t0)
	oldPlayer = s.player
	s.editCell(aliveIndex)
	if s.board[aliveIndex] || !reflect.DeepEqual(s.board, expected2) {
		t.Fatal("editing live cell should toggle it to dead")
	}
	if s.player == oldPlayer {
		t.Fatal("toggling live cell should replace player")
	}
	if s.player.Playing() || s.player.Cursor() != 0 || s.player.Speed() != 2 {
		t.Fatalf(
			"after live-cell edit: playing=%v cursor=%d speed=%v",
			s.player.Playing(),
			s.player.Cursor(),
			s.player.Speed(),
		)
	}
	if got := s.state.alive; got != beforeAlive-1 {
		t.Fatalf("alive after toggling live cell = %d, want %d", got, beforeAlive-1)
	}

	playerBefore := s.player
	boardBefore := append([]bool(nil), s.board...)
	stateBefore := s.state
	s.editCell(-1)
	s.editCell(len(s.board))
	if s.player != playerBefore || !reflect.DeepEqual(s.board, boardBefore) || !reflect.DeepEqual(s.state, stateBefore) {
		t.Fatal("invalid cell indexes should be ignored")
	}
}

func TestLifeSceneClearAndSample(t *testing.T) {
	s := NewLifeScene()
	t0 := time.Unix(100, 0)
	s.now = t0
	s.player.SetSpeed(t0, 4)
	s.manualStep()

	oldPlayer := s.player
	s.clearBoard()
	if s.player == oldPlayer {
		t.Fatal("clear should replace player")
	}
	if countLifeAlive(s.board) != 0 {
		t.Fatal("clear should empty the board")
	}
	if s.player.Total() != lifeGenerations {
		t.Fatalf("clear total = %d, want %d", s.player.Total(), lifeGenerations)
	}
	if s.player.Speed() != 4 || s.player.Cursor() != 0 || s.player.Playing() {
		t.Fatalf(
			"after clear: speed=%v cursor=%d playing=%v",
			s.player.Speed(),
			s.player.Cursor(),
			s.player.Playing(),
		)
	}
	if got := s.stats(); got != (lifeStats{}) {
		t.Fatalf("stats after clear = %+v, want zero", got)
	}
	if math.Abs(s.playbackBar.Timeline().Value()) > 1e-3 {
		t.Fatalf("timeline value after clear = %v, want 0", s.playbackBar.Timeline().Value())
	}
	wantInitial := fmt.Sprintf(
		"共 %d 代 · 速度 4x，点击「播放」或「单步」开始",
		lifeGenerations,
	)
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("status after clear = %q, want %q", got, wantInitial)
	}

	s.manualStep()
	if s.state.generation != 1 || s.state.alive != 0 {
		t.Fatalf("empty board after step: generation=%d alive=%d", s.state.generation, s.state.alive)
	}
	if len(s.state.last.Born) != 0 || len(s.state.last.Died) != 0 {
		t.Fatalf("empty board step changes: born=%d died=%d", len(s.state.last.Born), len(s.state.last.Died))
	}
	if got := s.statusText(); got != "第 1 代：存活 0，新生 0，消散 0（1/40 · 4x）" {
		t.Fatalf("empty board status = %q", got)
	}

	s.loadSample()
	if !reflect.DeepEqual(s.board, defaultLifeBoard()) {
		t.Fatal("loadSample should restore default board")
	}
	if s.player.Speed() != 4 || s.player.Cursor() != 0 || s.player.Playing() || s.player.Total() != lifeGenerations {
		t.Fatalf(
			"after loadSample: speed=%v cursor=%d playing=%v total=%d",
			s.player.Speed(),
			s.player.Cursor(),
			s.player.Playing(),
			s.player.Total(),
		)
	}
	if got := s.state.alive; got != 58 {
		t.Fatalf("alive after loadSample = %d, want 58", got)
	}
	if got := s.statusText(); got != wantInitial {
		t.Fatalf("status after loadSample = %q, want %q", got, wantInitial)
	}

	s.playbackBar.CycleSpeed(t0)
	if s.player.Speed() != 1 {
		t.Fatalf("speed after cycle from 4x = %v, want 1", s.player.Speed())
	}
	s.syncButtons()
	if got := s.playbackBar.SpeedButton().Text(); got != "速度 1x" {
		t.Fatalf("speed button after cycle = %q, want 速度 1x", got)
	}
}

func TestLifeSceneClickEditsCellAndSecondaryIgnored(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	s.Element(th)(lifeTestGtxAt(time.Unix(100, 0)))

	index := 5*lifeCols + 5
	if s.board[index] {
		t.Fatalf("test cell %d should be dead", index)
	}
	center := lifeCellCenter(t, s, index)
	oldPlayer := s.player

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
	if !s.board[index] {
		t.Fatalf("cell %d should be alive after click", index)
	}
	if s.player == oldPlayer || s.player.Cursor() != 0 {
		t.Fatalf("click edit should rebuild player at cursor 0: cursor=%d", s.player.Cursor())
	}
	if s.state.generation != 0 || s.state.alive != 59 {
		t.Fatalf("state after click: generation=%d alive=%d, want 0/59", s.state.generation, s.state.alive)
	}

	other := 5*lifeCols + 6
	otherCenter := lifeCellCenter(t, s, other)
	playerAfter := s.player
	boardAfter := append([]bool(nil), s.board...)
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
	if s.player != playerAfter || !reflect.DeepEqual(s.board, boardAfter) {
		t.Fatal("secondary click should not edit board")
	}
}

func TestLifeSceneInspectText(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	s.Element(th)(lifeTestGtxAt(time.Unix(100, 0)))

	moveTo := func(index int) {
		s.handlePointerEvent(pointer.Event{
			Kind:     pointer.Move,
			Source:   pointer.Mouse,
			Position: lifeCellCenter(t, s, index),
		})
	}

	aliveIndex := 7*lifeCols + 17
	deadIndex := 7*lifeCols + 20
	moveTo(aliveIndex)
	if got := s.inspectText(); got != "悬停 (17,7) 存活 · 点击设为死亡并重置" {
		t.Fatalf("inspectText over live cell = %q", got)
	}
	moveTo(deadIndex)
	if got := s.inspectText(); got != "悬停 (20,7) 死亡 · 点击设为存活并重置" {
		t.Fatalf("inspectText over dead cell = %q", got)
	}
	s.handlePointerEvent(pointer.Event{Kind: pointer.Leave})
	if got := s.inspectText(); got != "点击格子切换生死并重置 · 滚轮缩放 · 拖动平移" {
		t.Fatalf("inspectText after Leave = %q", got)
	}

	s.clearBoard()
	moveTo(aliveIndex)
	if got := s.inspectText(); got != "悬停 (17,7) 死亡 · 点击设为存活并重置" {
		t.Fatalf("inspectText after clear = %q", got)
	}
	s.seek(1)
	moveTo(aliveIndex)
	if got := s.inspectText(); got != "悬停 (17,7) 死亡 · 点击设为存活并重置" {
		t.Fatalf("inspectText after empty generation = %q", got)
	}
}

func TestLifeSceneCanvasInputViaRouter(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	s.Element(th)(lifeTestGtxAt(time.Unix(100, 0)))
	target := 7*lifeCols + 20
	if s.board[target] {
		t.Fatalf("target cell %d should be dead", target)
	}
	center := lifeCellCenter(t, s, target)

	var r input.Router
	var ops op.Ops
	area := clip.Rect{Max: image.Pt(800, 600)}.Push(&ops)
	event.Op(&ops, s.camera.Tag())
	area.Pop()
	gtx := lifeTestGtxAt(time.Unix(100, 0))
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
	if !s.board[target] || s.player.Cursor() != 0 || s.state.generation != 0 {
		t.Fatalf(
			"routed click: alive=%v cursor=%d generation=%d",
			s.board[target],
			s.player.Cursor(),
			s.state.generation,
		)
	}

	other := 7*lifeCols + 21
	otherCenter := lifeCellCenter(t, s, other)
	playerAfterClick := s.player
	boardAfterClick := append([]bool(nil), s.board...)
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
	if s.player != playerAfterClick || !reflect.DeepEqual(s.board, boardAfterClick) {
		t.Fatal("routed secondary click changed board")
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

	world := lifeCellCenter(t, s, target)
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
	if s.player != playerAfterClick || !reflect.DeepEqual(s.board, boardAfterClick) {
		t.Fatal("routed drag release changed board")
	}

	r.Queue(pointer.Event{Kind: pointer.Move, Source: pointer.Mouse, Position: f32.Pt(900, 900)})
	s.handleCanvasInput(gtx)
	if s.hovered != canvas.NoCell {
		t.Fatalf("hovered after routed Leave = %d, want NoCell", s.hovered)
	}
}

func TestLifeSceneHitTestAfterResizeAndDPI(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	if got := s.hitTestCell(f32.Pt(0, 0)); got != canvas.NoCell {
		t.Fatalf("hitTest before render = %d, want NoCell", got)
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
		if i > 0 && reflect.DeepEqual(s.viewport, prev) {
			t.Fatalf("case %d: viewport unchanged after resize/DPI change: %+v", i, s.viewport)
		}
		prev = s.viewport

		for _, index := range []int{0, 7*lifeCols + 17, 20*lifeCols + 20, lifeCols*lifeRows - 1} {
			center := lifeCellCenter(t, s, index)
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
		if got := s.hitTestCell(f32.Pt(-10, -10)); got != canvas.NoCell {
			t.Fatalf("case %d: hit outside grid = %d, want NoCell", i, got)
		}
	}
}

func TestLifeSceneCycleSpeed(t *testing.T) {
	s := NewLifeScene()
	t0 := time.Unix(100, 0)
	s.now = t0

	if s.player.Speed() != 1 {
		t.Fatalf("initial speed = %v, want 1", s.player.Speed())
	}
	for i, want := range []float64{2, 4, 1, 2} {
		s.playbackBar.CycleSpeed(t0)
		if s.player.Speed() != want {
			t.Fatalf("after cycle %d: speed = %v, want %v", i+1, s.player.Speed(), want)
		}
	}
	s.syncButtons()
	if got := s.playbackBar.SpeedButton().Text(); got != "速度 2x" {
		t.Fatalf("speed button text = %q, want 速度 2x", got)
	}
	s.manualStep()
	if got := s.statusText(); !strings.HasSuffix(got, "（1/40 · 2x）") {
		t.Fatalf("status at 2x = %q", got)
	}
}

func TestLifeSceneRenders(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()

	dims := s.Element(th)(lifeTestGtxAt(time.Time{}))
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("scene size = %v, want positive", dims.Size)
	}
	if s.Name() != "life" {
		t.Fatalf("Name = %q, want life", s.Name())
	}
}

func TestLifeSceneButtonStates(t *testing.T) {
	s := NewLifeScene()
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
	if s.clearButton.Text() != "清空" || s.clearButton.Disabled() {
		t.Fatalf("clear button: text=%q disabled=%v", s.clearButton.Text(), s.clearButton.Disabled())
	}
	if s.sampleButton.Text() != "示例" || s.sampleButton.Disabled() {
		t.Fatalf("sample button: text=%q disabled=%v", s.sampleButton.Text(), s.sampleButton.Disabled())
	}
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("initial zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}
	if s.themeButton.Text() != "深色" {
		t.Fatalf("initial theme button = %q, want 深色", s.themeButton.Text())
	}

	s.playbackBar.CycleSpeed(t0)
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
	if s.playbackBar.SpeedButton().Text() != "速度 2x" {
		t.Fatalf("speed button after reset = %q, want 速度 2x", s.playbackBar.SpeedButton().Text())
	}

	s.manualStep()
	s.clearBoard()
	s.syncButtons()
	if !s.playbackBar.PrevButton().Disabled() || !s.playbackBar.ResetButton().Disabled() {
		t.Fatal("clear should reset transport state")
	}
	if s.playbackBar.PlayButton().Disabled() || s.playbackBar.StepButton().Disabled() {
		t.Fatal("play/step should be enabled after clear")
	}
	if s.playbackBar.SpeedButton().Text() != "速度 2x" {
		t.Fatalf("speed button after clear = %q, want 速度 2x", s.playbackBar.SpeedButton().Text())
	}
}

func TestLifeSceneThemeToggle(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	s.Element(th)(lifeTestGtxAt(time.Unix(100, 0)))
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
	darkGtx := lifeTestGtxAt(time.Unix(100, 0))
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

func TestLifeSceneCameraZoomPanAndReset(t *testing.T) {
	th := style.NewTheme()
	s := NewLifeScene()
	s.Element(th)(lifeTestGtxAt(time.Unix(100, 0)))
	s.syncButtons()
	if s.zoomButton.Text() != "缩放 100%" || s.zoomButton.Active() {
		t.Fatalf("initial zoom button: active=%v text=%q", s.zoomButton.Active(), s.zoomButton.Text())
	}

	anchor := f32.Pt(400, 300)
	s.handlePointerEvent(pointer.Event{
		Kind:     pointer.Scroll,
		Source:   pointer.Mouse,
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

	target := 14*lifeCols + 21
	world := lifeCellCenter(t, s, target)
	screen := s.camera.WorldToScreen(world)
	if got := s.hitTestCell(screen); got != target {
		t.Fatalf("zoomed hit test = %d, want %d", got, target)
	}
	if dims := s.Element(th)(lifeTestGtxAt(time.Unix(100, 0))); dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("zoomed render size = %v, want positive", dims.Size)
	}

	world = lifeCellCenter(t, s, target)
	screen = s.camera.WorldToScreen(world)
	playerBefore := s.player
	boardBefore := append([]bool(nil), s.board...)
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
	if s.player != playerBefore || !reflect.DeepEqual(s.board, boardBefore) {
		t.Fatal("drag release should not edit board")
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
