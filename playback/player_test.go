package playback

import (
	"testing"
	"time"
)

const baseStepInterval = 400 * time.Millisecond

// makeSteps 生成 n 步测试序列。
func makeSteps(n int) []int {
	steps := make([]int, n)
	for i := range steps {
		steps[i] = i
	}
	return steps
}

func TestSpeedText(t *testing.T) {
	for _, tc := range []struct {
		speed float64
		want  string
	}{
		{speed: 1, want: "1x"},
		{speed: 2, want: "2x"},
		{speed: 1.5, want: "1.5x"},
		{speed: 0.25, want: "0.25x"},
	} {
		if got := SpeedText(tc.speed); got != tc.want {
			t.Fatalf("SpeedText(%v) = %q, want %q", tc.speed, got, tc.want)
		}
	}
}

func TestClampCursor(t *testing.T) {
	for _, tc := range []struct {
		cursor int
		total  int
		want   int
	}{
		{cursor: -5, total: 10, want: 0},
		{cursor: 0, total: 10, want: 0},
		{cursor: 4, total: 10, want: 4},
		{cursor: 10, total: 10, want: 10},
		{cursor: 12, total: 10, want: 10},
		{cursor: 3, total: 0, want: 0},
	} {
		if got := ClampCursor(tc.cursor, tc.total); got != tc.want {
			t.Fatalf("ClampCursor(%d, %d) = %d, want %d", tc.cursor, tc.total, got, tc.want)
		}
	}
}

func TestPlayerPlaysAndStopsAtDone(t *testing.T) {
	p := NewPlayer(makeSteps(3), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	if p.Playing() || p.Done() {
		t.Fatal("new player should be paused and not done")
	}
	if p.Total() != 3 || p.Cursor() != 0 {
		t.Fatalf("new player total/cursor = %d/%d, want 3/0", p.Total(), p.Cursor())
	}

	p.Toggle(t0)
	if !p.Playing() {
		t.Fatal("player should be playing after Toggle")
	}

	adv, next, wake := p.Tick(t0)
	if adv != 1 || !wake || !next.Equal(t0.Add(baseStepInterval)) {
		t.Fatalf("first Tick = (%d, %v, %v), want (1, %v, true)", adv, next, wake, t0.Add(baseStepInterval))
	}

	adv, next, wake = p.Tick(t0.Add(baseStepInterval - time.Millisecond))
	if adv != 0 || !wake || !next.Equal(t0.Add(baseStepInterval)) {
		t.Fatalf("early Tick = (%d, %v, %v), want (0, %v, true)", adv, next, wake, t0.Add(baseStepInterval))
	}

	adv, next, wake = p.Tick(t0.Add(baseStepInterval))
	if adv != 1 || !wake || !next.Equal(t0.Add(2*baseStepInterval)) {
		t.Fatalf("second Tick = (%d, %v, %v), want (1, %v, true)", adv, next, wake, t0.Add(2*baseStepInterval))
	}

	adv, next, wake = p.Tick(t0.Add(2 * baseStepInterval))
	if adv != 1 || wake || !next.IsZero() {
		t.Fatalf("final Tick = (%d, %v, %v), want (1, zero, false)", adv, next, wake)
	}
	if p.Playing() || !p.Done() {
		t.Fatal("player should stop and be done after final step")
	}
}

func TestPlayerPauseStopsWake(t *testing.T) {
	p := NewPlayer(makeSteps(4), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)

	adv, _, wake := p.Tick(t0.Add(100 * time.Millisecond))
	if adv != 0 || !wake {
		t.Fatalf("Tick before due = (%d, %v), want (0, true)", adv, wake)
	}

	p.Toggle(t0.Add(100 * time.Millisecond))
	if p.Playing() {
		t.Fatal("player should be paused after second Toggle")
	}

	adv, next, wake := p.Tick(t0.Add(time.Second))
	if adv != 0 || wake || !next.IsZero() {
		t.Fatalf("paused Tick = (%d, %v, %v), want (0, zero, false)", adv, next, wake)
	}
	if p.Cursor() != 1 {
		t.Fatalf("cursor = %d, want 1", p.Cursor())
	}
}

func TestPlayerPause(t *testing.T) {
	p := NewPlayer(makeSteps(4), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)

	p.Pause()
	if p.Playing() {
		t.Fatal("player should be paused after Pause")
	}
	adv, next, wake := p.Tick(t0.Add(time.Second))
	if adv != 0 || wake || !next.IsZero() {
		t.Fatalf("Tick after Pause = (%d, %v, %v), want (0, zero, false)", adv, next, wake)
	}
	if p.Cursor() != 1 {
		t.Fatalf("cursor = %d, want 1", p.Cursor())
	}

	p.Toggle(t0.Add(time.Second))
	if !p.Playing() {
		t.Fatal("Toggle should resume playback after Pause")
	}
}

func TestPlayerStepPausesAndAdvances(t *testing.T) {
	p := NewPlayer(makeSteps(4), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)

	step, ok := p.Step()
	if !ok {
		t.Fatal("Step returned false")
	}
	if step != p.Steps()[1] {
		t.Fatalf("step = %+v, want %+v", step, p.Steps()[1])
	}
	if p.Playing() {
		t.Fatal("manual Step should pause playback")
	}
	if p.Cursor() != 2 {
		t.Fatalf("cursor = %d, want 2", p.Cursor())
	}
}

func TestPlayerReset(t *testing.T) {
	p := NewPlayer(makeSteps(3), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)
	p.Tick(t0.Add(baseStepInterval))
	if p.Cursor() != 2 {
		t.Fatalf("cursor = %d, want 2", p.Cursor())
	}

	p.Reset()
	if p.Cursor() != 0 || p.Playing() || p.Done() {
		t.Fatalf("after Reset: cursor=%d playing=%v done=%v", p.Cursor(), p.Playing(), p.Done())
	}

	adv, next, wake := p.Tick(t0.Add(time.Hour))
	if adv != 0 || wake || !next.IsZero() {
		t.Fatalf("Tick after Reset = (%d, %v, %v), want (0, zero, false)", adv, next, wake)
	}

	step, ok := p.Step()
	if !ok || step != p.Steps()[0] || p.Cursor() != 1 {
		t.Fatalf("Step after Reset = (%+v, %v), cursor=%d", step, ok, p.Cursor())
	}
}

func TestPlayerSpeed(t *testing.T) {
	p := NewPlayer(makeSteps(5), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.SetSpeed(t0, 2)
	if p.Speed() != 2 {
		t.Fatalf("speed = %v, want 2", p.Speed())
	}

	p.Toggle(t0)
	adv, next, wake := p.Tick(t0)
	if adv != 1 || !wake || !next.Equal(t0.Add(baseStepInterval/2)) {
		t.Fatalf("2x first Tick = (%d, %v, %v), want (1, %v, true)", adv, next, wake, t0.Add(baseStepInterval/2))
	}

	now := t0.Add(baseStepInterval/2 + 50*time.Millisecond)
	p.SetSpeed(now, 4)
	_, next, wake = p.Tick(now)
	want := now.Add(baseStepInterval / 4)
	if !wake || !next.Equal(want) {
		t.Fatalf("after SetSpeed(4) at %v: next=%v wake=%v, want %v true", now, next, wake, want)
	}

	p.SetSpeed(now, 0)
	if p.Speed() != 4 {
		t.Fatalf("invalid speed changed speed to %v", p.Speed())
	}
}

func TestPlayerCatchUp(t *testing.T) {
	p := NewPlayer(makeSteps(6), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	adv, next, wake := p.Tick(t0.Add(2 * baseStepInterval))
	if adv != 3 {
		t.Fatalf("advanced = %d, want 3 (due at t0, t0+1, t0+2 intervals)", adv)
	}
	if !wake || !next.Equal(t0.Add(3*baseStepInterval)) {
		t.Fatalf("next = %v, wake = %v, want %v true", next, wake, t0.Add(3*baseStepInterval))
	}
	if p.Cursor() != 3 {
		t.Fatalf("cursor = %d, want 3", p.Cursor())
	}
}

func TestPlayerSeek(t *testing.T) {
	p := NewPlayer(makeSteps(5), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)
	if p.Cursor() != 1 || !p.Playing() {
		t.Fatalf("before Seek: cursor=%d playing=%v, want 1 true", p.Cursor(), p.Playing())
	}

	p.Seek(3)
	if p.Cursor() != 3 || p.Playing() {
		t.Fatalf("after Seek(3): cursor=%d playing=%v, want 3 false", p.Cursor(), p.Playing())
	}
	adv, next, wake := p.Tick(t0.Add(time.Second))
	if adv != 0 || wake || !next.IsZero() {
		t.Fatalf("Tick after Seek = (%d, %v, %v), want (0, zero, false)", adv, next, wake)
	}

	p.Seek(-10)
	if p.Cursor() != 0 || p.Playing() {
		t.Fatalf("after Seek(-10): cursor=%d playing=%v, want 0 false", p.Cursor(), p.Playing())
	}

	p.Seek(99)
	if p.Cursor() != p.Total() || !p.Done() || p.Playing() {
		t.Fatalf("after Seek(99): cursor=%d done=%v playing=%v", p.Cursor(), p.Done(), p.Playing())
	}

	step, ok := p.Step()
	if ok {
		t.Fatalf("Step at end after Seek returned %+v, want false", step)
	}

	p.Seek(2)
	step, ok = p.Step()
	if !ok || step != p.Steps()[2] || p.Cursor() != 3 {
		t.Fatalf("Step after Seek(2) = (%+v, %v), cursor=%d", step, ok, p.Cursor())
	}
}

func TestPlayerToggleWhenDone(t *testing.T) {
	p := NewPlayer(makeSteps(1), baseStepInterval)
	t0 := time.Unix(1_700_000_000, 0)

	p.Toggle(t0)
	p.Tick(t0)

	if !p.Done() {
		t.Fatal("player should be done after consuming Done")
	}

	p.Toggle(t0.Add(time.Second))
	if p.Playing() {
		t.Fatal("Toggle on done player should not start playback")
	}

	if _, ok := p.Step(); ok {
		t.Fatal("Step on done player should return false")
	}
}
