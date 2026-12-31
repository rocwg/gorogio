package main

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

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

	wantInitial := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放/暂停」或「单步」开始", s.player.Total())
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
	want := fmt.Sprintf("共 %d 步 · 速度 1x，点击「播放/暂停」或「单步」开始", s.player.Total())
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
