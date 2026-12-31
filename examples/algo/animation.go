package main

import (
	"math"
	"time"
)

const (
	baseSwapDuration  = 280 * time.Millisecond
	animationFrameGap = 16 * time.Millisecond
)

// swapAnimation 描述一次交换步骤的位移动画。
//
// 步骤应用后 values 已是交换后的结果，绘制时据此把两根柱从原位置滑到新位置。
type swapAnimation struct {
	start    time.Time
	duration time.Duration
	i, j     int
}

func swapDurationAtSpeed(speed float64) time.Duration {
	if speed <= 0 {
		speed = 1
	}
	d := time.Duration(float64(baseSwapDuration) / speed)
	if d <= 0 {
		d = time.Millisecond
	}
	return d
}

func progress(now, start time.Time, duration time.Duration) float64 {
	if duration <= 0 {
		return 1
	}
	t := float64(now.Sub(start)) / float64(duration)
	if t < 0 {
		return 0
	}
	if t > 1 {
		return 1
	}
	return t
}

func easeInOutCubic(t float64) float64 {
	if t <= 0 {
		return 0
	}
	if t >= 1 {
		return 1
	}
	if t < 0.5 {
		return 4 * t * t * t
	}
	return 1 - math.Pow(-2*t+2, 3)/2
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
