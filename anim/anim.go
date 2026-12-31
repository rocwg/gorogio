// Package anim 提供与 UI 无关的动画时间与插值工具。
package anim

import (
	"math"
	"time"
)

// FrameInterval 是逐帧动画的推荐重绘间隔（约 60 FPS）。
const FrameInterval = 16 * time.Millisecond

// DurationAtSpeed 按播放倍速缩放基础时长。
//
// speed <= 0 时按 1x 处理；结果至少为 1ms；base <= 0 时返回 0。
func DurationAtSpeed(base time.Duration, speed float64) time.Duration {
	if base <= 0 {
		return 0
	}
	if speed <= 0 {
		speed = 1
	}
	d := time.Duration(float64(base) / speed)
	if d <= 0 {
		d = time.Millisecond
	}
	return d
}

// Progress 返回从 start 开始、经过 duration 的线性进度，范围 [0, 1]。
//
// duration <= 0 视为已完成，返回 1。
func Progress(now, start time.Time, duration time.Duration) float64 {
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

// EaseInOutCubic 缓入缓出三次曲线，输入自动截断到 [0, 1]。
func EaseInOutCubic(t float64) float64 {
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

// Lerp 在 a 与 b 之间按 t 线性插值。
func Lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}
