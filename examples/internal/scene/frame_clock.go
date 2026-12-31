package scene

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/rocwg/gorogio/anim"
)

const maxFrameDelta = 100 * time.Millisecond

var frameSpeedChoices = []float64{1, 2, 4}

// FrameClock 为实时场景提供带帧间隔上限和倍速的时钟。
// 零值可用，默认 1x；Tick 返回按倍速缩放后的秒数。
type FrameClock struct {
	last  time.Time
	speed float64
}

// Speed 返回当前倍速，零值按 1x 处理。
func (c FrameClock) Speed() float64 {
	if c.speed <= 0 {
		return frameSpeedChoices[0]
	}
	return c.speed
}

// CycleSpeed 在 1x、2x、4x 之间循环切换并返回新倍速。
func (c *FrameClock) CycleSpeed() float64 {
	current := c.Speed()
	next := frameSpeedChoices[0]
	for _, speed := range frameSpeedChoices {
		if speed > current {
			next = speed
			break
		}
	}
	c.speed = next
	return next
}

// Tick 记录当前时间并返回距上一帧的有效秒数；首帧与时间回退返回 0，
// 帧间隔超过上限时截断，结果乘以当前倍速。
func (c *FrameClock) Tick(now time.Time) float64 {
	var seconds float64
	if !c.last.IsZero() && now.After(c.last) {
		delta := now.Sub(c.last)
		if delta > maxFrameDelta {
			delta = maxFrameDelta
		}
		seconds = delta.Seconds() * c.Speed()
	}
	c.last = now
	return seconds
}

// Last 返回最近一次 Tick 的时间。
func (c FrameClock) Last() time.Time {
	return c.last
}

// RequestFrame 在场景活跃时按动画帧间隔安排下一帧重绘。
func RequestFrame(gtx layout.Context, active bool) {
	if active {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(anim.FrameInterval)})
	}
}
