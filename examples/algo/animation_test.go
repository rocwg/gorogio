package main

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
		if got := progress(tc.now, start, duration); got != tc.want {
			t.Fatalf("progress(%v) = %v, want %v", tc.now.Sub(start), got, tc.want)
		}
	}

	if got := progress(start, start, 0); got != 1 {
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
		if got := easeInOutCubic(tc.in); got != tc.want {
			t.Fatalf("easeInOutCubic(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}

	prev := -1.0
	for i := 0; i <= 20; i++ {
		v := easeInOutCubic(float64(i) / 20)
		if v < prev {
			t.Fatalf("easeInOutCubic not monotonic at %d/20: %v < %v", i, v, prev)
		}
		prev = v
	}

	if got := lerp(2, 10, 0.25); got != 4 {
		t.Fatalf("lerp(2,10,0.25) = %v, want 4", got)
	}
}

func TestSwapDurationAtSpeed(t *testing.T) {
	cases := []struct {
		speed float64
		want  time.Duration
	}{
		{1, baseSwapDuration},
		{2, baseSwapDuration / 2},
		{4, baseSwapDuration / 4},
		{0, baseSwapDuration},
		{-1, baseSwapDuration},
	}

	for _, tc := range cases {
		if got := swapDurationAtSpeed(tc.speed); got != tc.want {
			t.Fatalf("swapDurationAtSpeed(%v) = %v, want %v", tc.speed, got, tc.want)
		}
	}
}
