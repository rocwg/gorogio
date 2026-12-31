package component

import (
	"math"
	"strconv"
	"time"

	"gioui.org/layout"

	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/style"
)

var playbackSpeedChoices = []float64{1, 2, 4}

// PlaybackBar 将播放器状态映射为回放控制组件。
//
// 负责播放/暂停、上一步、单步、重置、速度与时间线；
// 上一步、单步、重置与跳转通过回调交给场景执行。
type PlaybackBar[T any] struct {
	player *playback.Player[T]

	playButton  *Button
	prevButton  *Button
	stepButton  *Button
	resetButton *Button
	speedButton *Button
	timeline    *Slider

	onPrev  func()
	onStep  func()
	onReset func()
	onSeek  func(int)

	now time.Time
}

// 编译期检查
var _ Component = (*PlaybackBar[struct{}])(nil)

// NewPlaybackBar 创建绑定播放器的回放控制组件。
func NewPlaybackBar[T any](player *playback.Player[T]) *PlaybackBar[T] {
	b := &PlaybackBar[T]{player: player}

	b.playButton = NewButton("播放").
		SetVariant(ButtonPrimary).
		SetCompact(true).
		OnClick(func() {
			b.player.Toggle(b.now)
		})
	b.prevButton = newToolbarButton("上一步").OnClick(func() {
		if b.onPrev != nil {
			b.onPrev()
		}
	})
	b.stepButton = newToolbarButton("单步").OnClick(func() {
		if b.onStep != nil {
			b.onStep()
		}
	})
	b.resetButton = newToolbarButton("重置").OnClick(func() {
		if b.onReset != nil {
			b.onReset()
		}
	})
	b.speedButton = newToolbarButton("速度").OnClick(func() {
		b.CycleSpeed(b.now)
	})
	b.timeline = NewSlider(0, float64(player.Total()))
	b.timeline.OnChange(func(value float64) {
		if b.onSeek != nil {
			b.onSeek(int(math.Round(value)))
		}
	})

	b.Sync()
	return b
}

func newToolbarButton(text string) *Button {
	return NewButton(text).
		SetVariant(ButtonSecondary).
		SetCompact(true)
}

// OnPrev 注册上一步回调。
func (b *PlaybackBar[T]) OnPrev(handler func()) *PlaybackBar[T] {
	b.onPrev = handler
	return b
}

// OnStep 注册单步回调。
func (b *PlaybackBar[T]) OnStep(handler func()) *PlaybackBar[T] {
	b.onStep = handler
	return b
}

// OnReset 注册重置回调。
func (b *PlaybackBar[T]) OnReset(handler func()) *PlaybackBar[T] {
	b.onReset = handler
	return b
}

// OnSeek 注册时间线跳转回调。
func (b *PlaybackBar[T]) OnSeek(handler func(int)) *PlaybackBar[T] {
	b.onSeek = handler
	return b
}

// SetPlayer 切换绑定的播放器并同步控件状态。
func (b *PlaybackBar[T]) SetPlayer(player *playback.Player[T]) *PlaybackBar[T] {
	b.player = player
	b.Sync()
	return b
}

// PlayButton 返回播放/暂停按钮。
func (b *PlaybackBar[T]) PlayButton() *Button {
	return b.playButton
}

// PrevButton 返回上一步按钮。
func (b *PlaybackBar[T]) PrevButton() *Button {
	return b.prevButton
}

// StepButton 返回单步按钮。
func (b *PlaybackBar[T]) StepButton() *Button {
	return b.stepButton
}

// ResetButton 返回重置按钮。
func (b *PlaybackBar[T]) ResetButton() *Button {
	return b.resetButton
}

// SpeedButton 返回速度按钮。
func (b *PlaybackBar[T]) SpeedButton() *Button {
	return b.speedButton
}

// Timeline 返回时间线滑块。
func (b *PlaybackBar[T]) Timeline() *Slider {
	return b.timeline
}

// CycleSpeed 切换到下一档播放速度。
func (b *PlaybackBar[T]) CycleSpeed(now time.Time) {
	next := playbackSpeedChoices[0]
	for _, speed := range playbackSpeedChoices {
		if speed > b.player.Speed() {
			next = speed
			break
		}
	}
	b.player.SetSpeed(now, next)
}

// Sync 将播放器状态同步到按钮文案、禁用态与时间线位置。
func (b *PlaybackBar[T]) Sync() {
	if b.player.Playing() {
		b.playButton.SetText("暂停")
	} else {
		b.playButton.SetText("播放")
	}
	b.playButton.SetDisabled(b.player.Done())
	b.prevButton.SetDisabled(b.player.Cursor() <= 0)
	b.stepButton.SetDisabled(b.player.Done())
	b.resetButton.SetDisabled(b.player.Cursor() == 0 && !b.player.Playing())
	b.speedButton.
		SetText("速度 " + playbackSpeedText(b.player.Speed())).
		SetActive(true)
	b.timeline.SetRange(0, float64(b.player.Total()))
	b.timeline.SetValue(float64(b.player.Cursor()))
}

// Update 处理回放控件的输入事件。
func (b *PlaybackBar[T]) Update(gtx layout.Context) {
	b.now = gtx.Now
	b.Sync()

	b.playButton.Update(gtx)
	b.prevButton.Update(gtx)
	b.stepButton.Update(gtx)
	b.resetButton.Update(gtx)
	b.speedButton.Update(gtx)
	b.timeline.Update(gtx)

	b.Sync()
}

// Element 构建完整的回放控制条。
func (b *PlaybackBar[T]) Element(th *style.Theme) layout.Widget {
	return container.Column(
		container.Options{Spacing: th.Spacing.Small},
		container.Row(
			container.Options{
				Spacing:   th.Spacing.Small,
				Alignment: layout.Middle,
			},
			b.TransportElement(th),
			b.SpeedElement(th),
		),
		b.TimelineElement(th),
	)
}

// TransportElement 构建播放/上一步/单步/重置按钮组。
func (b *PlaybackBar[T]) TransportElement(th *style.Theme) layout.Widget {
	return container.Row(
		container.Options{
			Spacing:   th.Spacing.Small,
			Alignment: layout.Middle,
		},
		b.playButton.Element(th),
		b.prevButton.Element(th),
		b.stepButton.Element(th),
		b.resetButton.Element(th),
	)
}

// SpeedElement 构建速度按钮。
func (b *PlaybackBar[T]) SpeedElement(th *style.Theme) layout.Widget {
	return b.speedButton.Element(th)
}

// TimelineElement 构建时间线滑块。
func (b *PlaybackBar[T]) TimelineElement(th *style.Theme) layout.Widget {
	return b.timeline.Element(th)
}

func playbackSpeedText(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64) + "x"
}
