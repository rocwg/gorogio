package main

import "time"

const baseStepInterval = 400 * time.Millisecond

// Player
//
// 排序步骤播放状态机，不依赖 Gio。
//
// 时间完全由调用方注入，便于用假时间单测。
type Player struct {
	steps   []Step
	cursor  int
	playing bool
	speed   float64

	// next 是下一次应执行步骤的时刻，仅 playing 时有效。
	next time.Time
}

func NewPlayer(steps []Step) *Player {
	return &Player{
		steps: steps,
		speed: 1,
	}
}

func (p *Player) Steps() []Step {
	return p.steps
}

func (p *Player) Cursor() int {
	return p.cursor
}

func (p *Player) Total() int {
	return len(p.steps)
}

func (p *Player) Done() bool {
	return p.cursor >= len(p.steps)
}

func (p *Player) Playing() bool {
	return p.playing
}

func (p *Player) Speed() float64 {
	return p.speed
}

func (p *Player) interval() time.Duration {
	speed := p.speed
	if speed <= 0 {
		speed = 1
	}
	d := time.Duration(float64(baseStepInterval) / speed)
	if d <= 0 {
		d = time.Millisecond
	}
	return d
}

// Toggle 在播放和暂停之间切换。
//
// 开始播放时第一步立即到期，由随后的 Tick 推进。
func (p *Player) Toggle(now time.Time) {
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
func (p *Player) Pause() {
	p.playing = false
}

// Seek 跳到指定步骤位置并暂停；越界会夹到 [0, Total]。
func (p *Player) Seek(cursor int) {
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(p.steps) {
		cursor = len(p.steps)
	}
	p.cursor = cursor
	p.playing = false
	p.next = time.Time{}
}

// Step 手动前进一步，并暂停播放。
func (p *Player) Step() (Step, bool) {
	p.playing = false
	if p.Done() {
		return Step{}, false
	}
	step := p.steps[p.cursor]
	p.cursor++
	return step, true
}

// Reset 回到起点并暂停。
func (p *Player) Reset() {
	p.cursor = 0
	p.playing = false
	p.next = time.Time{}
}

// SetSpeed 调整播放速度；播放中会从当前时刻重新计时。
func (p *Player) SetSpeed(now time.Time, speed float64) {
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
func (p *Player) Tick(now time.Time) (advanced int, next time.Time, wake bool) {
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
