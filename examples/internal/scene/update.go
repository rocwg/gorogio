package scene

import (
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/playback"
)

// FrameHooks 描述回放场景每帧的固定流程与场景差异点。
type FrameHooks[T any] struct {
	Sync           func()
	UpdateControls func(layout.Context)
	UpdateCanvas   func(layout.Context)
	Apply          func(T)
	AfterTick      func(time.Time) bool
}

// Update 执行回放场景的公共帧流程：同步、输入、推进播放、动画清理与重绘请求。
func Update[T any](
	gtx layout.Context,
	now *time.Time,
	player *playback.Player[T],
	bar *component.PlaybackBar[T],
	hooks FrameHooks[T],
) {
	*now = gtx.Now
	hooks.Sync()

	bar.Update(gtx)
	hooks.UpdateControls(gtx)
	hooks.UpdateCanvas(gtx)

	next, wake := Advance(player, gtx.Now, hooks.Apply)
	bar.Sync()

	animating := false
	if hooks.AfterTick != nil {
		animating = hooks.AfterTick(gtx.Now)
	}
	hooks.Sync()

	if wake {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
	if animating {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(anim.FrameInterval)})
	}
}

// Advance 从播放器取出到期的全部步骤并按顺序应用。
func Advance[T any](player *playback.Player[T], now time.Time, apply func(T)) (next time.Time, wake bool) {
	advanced, next, wake := player.Tick(now)
	if advanced > 0 {
		start := player.Cursor() - advanced
		steps := player.Steps()
		for i := start; i < start+advanced; i++ {
			apply(steps[i])
		}
	}
	return next, wake
}

// ManualStep 暂停播放并前进一步。
func ManualStep[T any](player *playback.Player[T], apply func(T), bar *component.PlaybackBar[T]) {
	if step, ok := player.Step(); ok {
		apply(step)
	}
	bar.Sync()
}

// Seek 跳转到指定游标并重放对应状态。
func Seek[T any](player *playback.Player[T], cursor int, replay func(int), bar *component.PlaybackBar[T]) {
	player.Seek(cursor)
	replay(player.Cursor())
	bar.Sync()
}

// StepBack 回退到上一步并重放对应状态。
func StepBack[T any](player *playback.Player[T], replay func(int), bar *component.PlaybackBar[T]) {
	Seek(player, player.Cursor()-1, replay, bar)
}

// Reset 回到起始状态并重放。
func Reset[T any](player *playback.Player[T], replay func(int), bar *component.PlaybackBar[T]) {
	player.Reset()
	replay(0)
	bar.Sync()
}

// RebuildPlayer 用新步骤重建播放器，保留原速度并重新绑定回放控制条。
func RebuildPlayer[T any](
	player *playback.Player[T],
	steps []T,
	baseInterval time.Duration,
	now time.Time,
	bar *component.PlaybackBar[T],
) *playback.Player[T] {
	next := playback.NewPlayer(steps, baseInterval)
	next.SetSpeed(now, player.Speed())
	bar.SetPlayer(next)
	return next
}
