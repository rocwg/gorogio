package main

import (
	"fmt"
	"math/rand/v2"

	"gioui.org/layout"

	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/modifier"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const barCount = 20

// 编译期检查
var _ application.Scene = (*AlgoScene)(nil)

// AlgoScene
//
// M0 场景：显示柱子，点击「单步」执行下一个排序步骤。
type AlgoScene struct {
	values []int
	sorted []bool

	steps   []Step
	cursor  int
	last    Step
	hasLast bool

	stepButton *component.Button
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
	scene := &AlgoScene{
		values: append([]int(nil), values...),
		sorted: make([]bool, len(values)),
		steps:  BubbleSteps(values),
	}
	scene.stepButton = component.NewButton("单步").OnClick(scene.advance)
	return scene
}

// Update
//
// Scene 生命周期：处理输入事件。
func (s *AlgoScene) Update(
	gtx layout.Context,
) {
	s.stepButton.Update(gtx)
}

// advance 执行下一个排序步骤。
func (s *AlgoScene) advance() {
	if s.cursor >= len(s.steps) {
		return
	}

	step := s.steps[s.cursor]
	s.cursor++

	s.last = step
	s.hasLast = true

	switch step.Kind {
	case Swap:
		s.values[step.I], s.values[step.J] = s.values[step.J], s.values[step.I]
	case MarkSorted:
		s.sorted[step.I] = true
	}
}

func (s *AlgoScene) statusText() string {
	if !s.hasLast {
		return fmt.Sprintf("共 %d 步，点击「单步」开始", len(s.steps))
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

	return fmt.Sprintf("%s（%d/%d）", text, s.cursor, len(s.steps))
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
			return layout.Flex{
				Axis: layout.Vertical,
			}.Layout(
				gtx,
				layout.Rigid(primitive.H3(th, "冒泡排序")),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Rigid(
					container.Row(
						container.Options{
							Spacing:   th.Spacing.Large,
							Alignment: layout.Middle,
						},
						s.stepButton.Element(th),
						primitive.Body(th, s.statusText()),
					),
				),
				layout.Rigid(container.VerticalSpace(16)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						return drawBars(
							gtx,
							s.values,
							s.sorted,
							s.last,
							s.hasLast,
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
