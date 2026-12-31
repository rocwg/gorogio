package main

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"time"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/modifier"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const barCount = 20

var speedChoices = []struct {
	label string
	speed float64
}{
	{label: "1x", speed: 1},
	{label: "2x", speed: 2},
	{label: "4x", speed: 4},
}

// 编译期检查
var _ application.Scene = (*AlgoScene)(nil)

// AlgoScene
//
// M1 场景：支持单步与自动播放。
type AlgoScene struct {
	initial []int
	values  []int
	sorted  []bool

	last     Step
	hasLast  bool
	swapAnim *swapAnimation

	player *Player
	now    time.Time

	playButton   *component.Button
	stepButton   *component.Button
	resetButton  *component.Button
	speedButtons []*component.Button
}

// NewAlgoScene 创建带随机数据的场景。
func NewAlgoScene() *AlgoScene {
	values := make([]int, barCount)
	for i := range values {
		values[i] = rand.IntN(100) + 1
	}
	return newAlgoSceneWithValues(values)
}

func newAlgoSceneWithValues(values []int) *AlgoScene {
	initial := append([]int(nil), values...)
	scene := &AlgoScene{
		initial: initial,
		values:  append([]int(nil), initial...),
		sorted:  make([]bool, len(initial)),
		player:  NewPlayer(BubbleSteps(initial)),
	}

	scene.playButton = component.NewButton("播放/暂停").OnClick(func() {
		scene.player.Toggle(scene.now)
	})
	scene.stepButton = component.NewButton("单步").OnClick(scene.manualStep)
	scene.resetButton = component.NewButton("重置").OnClick(scene.reset)

	for _, choice := range speedChoices {
		speed := choice.speed
		scene.speedButtons = append(
			scene.speedButtons,
			component.NewButton(choice.label).OnClick(func() {
				scene.player.SetSpeed(scene.now, speed)
			}),
		)
	}

	return scene
}

// Update
//
// Scene 生命周期：处理输入事件并按时间推进播放。
func (s *AlgoScene) Update(
	gtx layout.Context,
) {
	s.now = gtx.Now

	s.playButton.Update(gtx)
	s.stepButton.Update(gtx)
	s.resetButton.Update(gtx)
	for _, button := range s.speedButtons {
		button.Update(gtx)
	}

	advanced, next, wake := s.player.Tick(gtx.Now)
	if advanced > 0 {
		start := s.player.Cursor() - advanced
		steps := s.player.Steps()
		for i := start; i < start+advanced; i++ {
			s.applyStep(steps[i], gtx.Now)
		}
	}

	if s.swapAnim != nil &&
		gtx.Now.Sub(s.swapAnim.start) >= s.swapAnim.duration {
		s.swapAnim = nil
	}

	if wake {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
	if s.swapAnim != nil {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(animationFrameGap)})
	}
}

func (s *AlgoScene) manualStep() {
	if step, ok := s.player.Step(); ok {
		s.applyStep(step, s.now)
	}
}

func (s *AlgoScene) reset() {
	s.player.Reset()
	copy(s.values, s.initial)
	clear(s.sorted)
	s.last = Step{}
	s.hasLast = false
	s.swapAnim = nil
}

func (s *AlgoScene) applyStep(step Step, now time.Time) {
	s.last = step
	s.hasLast = true
	s.swapAnim = nil

	switch step.Kind {
	case Swap:
		s.values[step.I], s.values[step.J] = s.values[step.J], s.values[step.I]
		s.swapAnim = &swapAnimation{
			start:    now,
			duration: swapDurationAtSpeed(s.player.Speed()),
			i:        step.I,
			j:        step.J,
		}
	case MarkSorted:
		s.sorted[step.I] = true
	}
}

func (s *AlgoScene) statusText() string {
	if s.player.Done() {
		return "排序完成"
	}

	speed := speedText(s.player.Speed())

	if !s.hasLast {
		return fmt.Sprintf(
			"共 %d 步 · 速度 %s，点击「播放/暂停」或「单步」开始",
			s.player.Total(),
			speed,
		)
	}

	var text string
	switch s.last.Kind {
	case Compare:
		text = fmt.Sprintf("比较 [%d] 和 [%d]", s.last.I, s.last.J)
	case Swap:
		text = fmt.Sprintf("交换 [%d] 和 [%d]", s.last.I, s.last.J)
	case MarkSorted:
		text = fmt.Sprintf("下标 [%d] 已就位", s.last.I)
	case Done:
		return "排序完成"
	}

	prefix := ""
	if s.player.Playing() {
		prefix = "播放中 · "
	}

	return fmt.Sprintf(
		"%s%s（%d/%d · %s）",
		prefix,
		text,
		s.player.Cursor(),
		s.player.Total(),
		speed,
	)
}

func speedText(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64) + "x"
}

// Element
//
// Scene 生命周期：构建 UI Tree。
func (s *AlgoScene) Element(
	th *style.Theme,
) layout.Widget {

	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			controls := make([]layout.Widget, 0, 3+len(s.speedButtons))
			controls = append(
				controls,
				s.playButton.Element(th),
				s.stepButton.Element(th),
				s.resetButton.Element(th),
			)
			for _, button := range s.speedButtons {
				controls = append(controls, button.Element(th))
			}

			return layout.Flex{
				Axis: layout.Vertical,
			}.Layout(
				gtx,
				layout.Rigid(primitive.H3(th, "冒泡排序")),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Rigid(
					container.Row(
						container.Options{
							Spacing:   th.Spacing.Medium,
							Alignment: layout.Middle,
						},
						controls...,
					),
				),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Rigid(primitive.Body(th, s.statusText())),
				layout.Rigid(container.VerticalSpace(16)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						return drawBars(
							gtx,
							th,
							s.values,
							s.sorted,
							s.last,
							s.hasLast,
							s.swapAnim,
						)
					},
				),
			)
		},
	)
}

func (s *AlgoScene) Name() string {
	return "algo"
}
