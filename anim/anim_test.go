package anim

import (
	"testing"
	"time"
)

func TestProgress(t *testing.T) {
	start := time.Unix(100, 0)
	duration := 200 * time.Millisecond

	cases := []struct {
		now  time.Time
		want float64
	}{
		{start.Add(-time.Millisecond), 0},
		{start, 0},
		{start.Add(100 * time.Millisecond), 0.5},
		{start.Add(200 * time.Millisecond), 1},
		{start.Add(time.Second), 1},
	}

	for _, tc := range cases {
		if got := Progress(tc.now, start, duration); got != tc.want {
			t.Fatalf("Progress(%v) = %v, want %v", tc.now.Sub(start), got, tc.want)
		}
	}

	if got := Progress(start, start, 0); got != 1 {
		t.Fatalf("zero duration progress = %v, want 1", got)
	}
}

func TestEaseInOutCubic(t *testing.T) {
	for _, tc := range []struct {
		in, want float64
	}{
		{-0.5, 0},
		{0, 0},
		{0.5, 0.5},
		{1, 1},
		{1.5, 1},
	} {
		if got := EaseInOutCubic(tc.in); got != tc.want {
			t.Fatalf("EaseInOutCubic(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}

	prev := -1.0
	for i := 0; i <= 20; i++ {
		v := EaseInOutCubic(float64(i) / 20)
		if v < prev {
			t.Fatalf("EaseInOutCubic not monotonic at %d/20: %v < %v", i, v, prev)
		}
		prev = v
	}
}

func TestLerp(t *testing.T) {
	if got := Lerp(2, 10, 0.25); got != 4 {
		t.Fatalf("Lerp(2,10,0.25) = %v, want 4", got)
	}
	if got := Lerp(10, 2, 0); got != 10 {
		t.Fatalf("Lerp(10,2,0) = %v, want 10", got)
	}
	if got := Lerp(10, 2, 1); got != 2 {
		t.Fatalf("Lerp(10,2,1) = %v, want 2", got)
	}
}

func TestDurationAtSpeed(t *testing.T) {
	const base = 280 * time.Millisecond

	cases := []struct {
		speed float64
		want  time.Duration
	}{
		{1, base},
		{2, base / 2},
		{4, base / 4},
		{0, base},
		{-1, base},
	}

	for _, tc := range cases {
		if got := DurationAtSpeed(base, tc.speed); got != tc.want {
			t.Fatalf("DurationAtSpeed(base, %v) = %v, want %v", tc.speed, got, tc.want)
		}
	}

	if got := DurationAtSpeed(0, 1); got != 0 {
		t.Fatalf("DurationAtSpeed(0, 1) = %v, want 0", got)
	}
	if got := DurationAtSpeed(time.Nanosecond, 1000); got != time.Millisecond {
		t.Fatalf("very fast duration = %v, want 1ms floor", got)
	}
}
