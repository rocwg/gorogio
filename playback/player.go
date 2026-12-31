// Package playback 提供与 UI 无关的步骤序列回放控制。
package playback

import (
	"strconv"
	"time"
)

// Player 按固定基础间隔回放任意步骤序列的状态机。
//
// 时间完全由调用方注入，便于用假时间单测。
type Player[T any] struct {
	steps        []T
	baseInterval time.Duration
	cursor       int
	playing      bool
	speed        float64

	// next 是下一次应执行步骤的时刻，仅 playing 时有效。
	next time.Time
}

// SpeedText 格式化播放速度用于界面展示。
func SpeedText(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64) + "x"
}

// ClampCursor 将游标夹到 [0, total] 区间。
func ClampCursor(cursor, total int) int {
	if cursor < 0 {
		return 0
	}
	if cursor > total {
		return total
	}
	return cursor
}

// NewPlayer 创建暂停在起点的回放控制器。
//
// baseInterval 是 1x 速度下相邻步骤的间隔；<= 0 时按 1ms 处理。
func NewPlayer[T any](steps []T, baseInterval time.Duration) *Player[T] {
	return &Player[T]{
		steps:        steps,
		baseInterval: baseInterval,
		speed:        1,
	}
}

func (p *Player[T]) Steps() []T {
	return p.steps
}

func (p *Player[T]) Cursor() int {
	return p.cursor
}

func (p *Player[T]) Total() int {
	return len(p.steps)
}

func (p *Player[T]) Done() bool {
	return p.cursor >= len(p.steps)
}

func (p *Player[T]) Playing() bool {
	return p.playing
}

func (p *Player[T]) Speed() float64 {
	return p.speed
}

func (p *Player[T]) interval() time.Duration {
	speed := p.speed
	if speed <= 0 {
		speed = 1
	}
	d := time.Duration(float64(p.baseInterval) / speed)
	if d <= 0 {
		d = time.Millisecond
	}
	return d
}

// Toggle 在播放和暂停之间切换。
//
// 开始播放时第一步立即到期，由随后的 Tick 推进。
func (p *Player[T]) Toggle(now time.Time) {
	if p.playing {
		p.playing = false
		return
	}
	if p.Done() {
		return
	}
	p.playing = true
	p.next = now
}

// Pause 暂停播放；未在播放时无操作。
func (p *Player[T]) Pause() {
	p.playing = false
}

// Seek 跳到指定步骤位置并暂停；越界会夹到 [0, Total]。
func (p *Player[T]) Seek(cursor int) {
	p.cursor = ClampCursor(cursor, len(p.steps))
	p.playing = false
	p.next = time.Time{}
}

// Step 手动前进一步，并暂停播放。
func (p *Player[T]) Step() (T, bool) {
	p.playing = false
	if p.Done() {
		var zero T
		return zero, false
	}
	step := p.steps[p.cursor]
	p.cursor++
	return step, true
}

// Reset 回到起点并暂停。
func (p *Player[T]) Reset() {
	p.cursor = 0
	p.playing = false
	p.next = time.Time{}
}

// SetSpeed 调整播放速度；播放中会从当前时刻重新计时。
func (p *Player[T]) SetSpeed(now time.Time, speed float64) {
	if speed <= 0 || speed == p.speed {
		return
	}
	p.speed = speed
	if p.playing && !p.Done() {
		p.next = now.Add(p.interval())
	}
}

// Tick 根据当前时刻推进播放。
//
// 返回：
//   - advanced: 本次推进的步骤数
//   - next: 下一次需要刷新的时刻
//   - wake: 是否需要在 next 请求重绘
func (p *Player[T]) Tick(now time.Time) (advanced int, next time.Time, wake bool) {
	if !p.playing {
		return 0, time.Time{}, false
	}
	if p.Done() {
		p.playing = false
		return 0, time.Time{}, false
	}

	for !p.Done() && !p.next.After(now) {
		p.cursor++
		advanced++
		p.next = p.next.Add(p.interval())
	}

	if p.Done() {
		p.playing = false
		return advanced, time.Time{}, false
	}

	return advanced, p.next, true
}
