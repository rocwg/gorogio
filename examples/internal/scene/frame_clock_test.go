package scene

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/op"

	"github.com/rocwg/gorogio/anim"
)

func TestFrameClockTickCapAndSpeed(t *testing.T) {
	var clock FrameClock
	t0 := time.Unix(100, 0)

	if got := clock.Speed(); got != 1 {
		t.Fatalf("zero value speed = %v, want 1", got)
	}
	if got := clock.Tick(t0); got != 0 {
		t.Fatalf("first tick = %v, want 0", got)
	}
	if !clock.Last().Equal(t0) {
		t.Fatalf("last = %v, want %v", clock.Last(), t0)
	}
	if got := clock.Tick(t0.Add(25 * time.Millisecond)); !almostEqual(got, 0.025) {
		t.Fatalf("25ms tick = %v, want 0.025", got)
	}

	// 2 秒间隔应截断到 100ms。
	if got := clock.Tick(t0.Add(2*time.Second + 25*time.Millisecond)); !almostEqual(got, 0.1) {
		t.Fatalf("capped tick = %v, want 0.1", got)
	}

	if got := clock.CycleSpeed(); got != 2 {
		t.Fatalf("first cycle = %v, want 2", got)
	}
	next := t0.Add(2*time.Second + 50*time.Millisecond)
	if got := clock.Tick(next); !almostEqual(got, 0.05) {
		t.Fatalf("2x 25ms tick = %v, want 0.05", got)
	}
	if got := clock.CycleSpeed(); got != 4 {
		t.Fatalf("second cycle = %v, want 4", got)
	}
	if got := clock.CycleSpeed(); got != 1 {
		t.Fatalf("third cycle = %v, want 1", got)
	}
	if !clock.Last().Equal(next) {
		t.Fatalf("last = %v, want %v", clock.Last(), next)
	}
}

func TestFrameClockNonPositiveDelta(t *testing.T) {
	var clock FrameClock
	t0 := time.Unix(200, 0)
	clock.Tick(t0)

	t1 := t0.Add(40 * time.Millisecond)
	if got := clock.Tick(t1); !almostEqual(got, 0.04) {
		t.Fatalf("40ms tick = %v, want 0.04", got)
	}
	if got := clock.Tick(t1); got != 0 {
		t.Fatalf("same-time tick = %v, want 0", got)
	}
	backwards := t1.Add(-30 * time.Millisecond)
	if got := clock.Tick(backwards); got != 0 {
		t.Fatalf("backwards tick = %v, want 0", got)
	}
	if !clock.Last().Equal(backwards) {
		t.Fatalf("last after backwards tick = %v, want %v", clock.Last(), backwards)
	}
	if got := clock.Tick(t0.Add(2 * time.Second)); !almostEqual(got, 0.1) {
		t.Fatalf("tick after backwards timestamp = %v, want capped 0.1", got)
	}
}

func TestRequestFrame(t *testing.T) {
	t0 := time.Unix(300, 0)
	var router input.Router
	gtx := testGtx(image.Pt(100, 80))
	gtx.Now = t0
	gtx.Source = router.Source()

	RequestFrame(gtx, false)
	router.Frame(new(op.Ops))
	if _, wake := router.WakeupTime(); wake {
		t.Fatal("inactive RequestFrame should not schedule a frame")
	}

	RequestFrame(gtx, true)
	router.Frame(new(op.Ops))
	at, wake := router.WakeupTime()
	if !wake || !at.Equal(t0.Add(anim.FrameInterval)) {
		t.Fatalf("wakeup = %v/%v, want %v/true", at, wake, t0.Add(anim.FrameInterval))
	}
}
