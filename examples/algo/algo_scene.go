package main

import (
	"fmt"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/examples/internal/scene"
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/style"
)

const baseStepInterval = 400 * time.Millisecond

type algorithmChoice struct {
	title string
	steps func([]int) []Step
}

var algorithmChoices = []algorithmChoice{
	{title: "冒泡排序", steps: BubbleSteps},
	{title: "插入排序", steps: InsertionSteps},
	{title: "选择排序", steps: SelectionSteps},
}

// 编译期检查
var _ application.Scene = (*AlgoScene)(nil)

// AlgoScene
//
// 场景状态：步骤进度、交换动画与柱子交互（悬停、选中）。
type AlgoScene struct {
	initial []int
	values  []int
	sorted  []bool
	stats   stepStats

	last     Step
	hasLast  bool
	swapAnim *swapAnimation

	hovered  int
	selected int

	viewport      canvas.Viewport
	viewportValid bool

	camera canvas.CameraController

	algorithmIndex int
	player         *playback.Player[Step]
	now            time.Time
	theme          *style.Theme

	playbackBar     *component.PlaybackBar[Step]
	newDataButton   *component.Button
	sizeButton      *component.Button
	algorithmButton *component.Button
	themeButton     *component.Button
	zoomButton      *component.Button
}

// NewAlgoScene 创建带随机数据的场景。
func NewAlgoScene() *AlgoScene {
	return newAlgoSceneWithValues(randomValues(barCount))
}

func newAlgoSceneWithValues(values []int) *AlgoScene {
	initial := append([]int(nil), values...)
	s := &AlgoScene{
		initial:  initial,
		values:   append([]int(nil), initial...),
		sorted:   make([]bool, len(initial)),
		hovered:  canvas.NoBar,
		selected: canvas.NoBar,
		camera:   canvas.NewCameraController(),
		player:   playback.NewPlayer(algorithmChoices[0].steps(initial), baseStepInterval),
	}

	s.newDataButton = component.NewToolbarButton("新数据").OnClick(s.newData)
	s.sizeButton = component.NewToolbarButton("规模").OnClick(s.toggleSize)
	s.algorithmButton = component.NewToolbarButton("算法").OnClick(s.toggleAlgorithm)
	s.themeButton = component.NewToolbarButton("深色").OnClick(s.toggleTheme)
	s.zoomButton = component.NewToolbarButton("缩放 100%").OnClick(s.camera.Reset)
	s.playbackBar = component.NewPlaybackBar(s.player).
		OnPrev(s.stepBack).
		OnStep(s.manualStep).
		OnReset(s.reset).
		OnSeek(s.seek)

	return s
}

// Update
//
// Scene 生命周期：处理输入事件并按时间推进播放。
func (s *AlgoScene) Update(gtx layout.Context) {
	scene.Update(gtx, &s.now, s.player, s.playbackBar, scene.FrameHooks[Step]{
		Sync: s.syncButtons,
		UpdateControls: func(gtx layout.Context) {
			s.newDataButton.Update(gtx)
			s.sizeButton.Update(gtx)
			s.algorithmButton.Update(gtx)
			s.themeButton.Update(gtx)
			s.zoomButton.Update(gtx)
		},
		UpdateCanvas: s.handleCanvasInput,
		Apply:        s.applyStep,
		AfterTick: func(now time.Time) bool {
			if s.swapAnim != nil &&
				now.Sub(s.swapAnim.start) >= s.swapAnim.duration {
				s.swapAnim = nil
			}
			return s.swapAnim != nil
		},
	})
}

func (s *AlgoScene) manualStep() {
	scene.ManualStep(s.player, s.applyStep, s.playbackBar)
}

func (s *AlgoScene) stepBack() {
	scene.StepBack(s.player, s.replayTo, s.playbackBar)
}

func (s *AlgoScene) seek(cursor int) {
	scene.Seek(s.player, cursor, s.replayTo, s.playbackBar)
}

func (s *AlgoScene) replayTo(cursor int) {
	s.values, s.sorted, s.last, s.hasLast = replaySort(
		s.initial,
		s.player.Steps(),
		cursor,
	)
	s.stats = countSteps(s.player.Steps(), cursor)
	s.swapAnim = nil
}

func (s *AlgoScene) syncButtons() {
	s.playbackBar.Sync()
	s.sizeButton.SetText(fmt.Sprintf("规模 %d", len(s.values)))
	s.algorithmButton.
		SetText("算法 " + strings.TrimSuffix(s.algorithm().title, "排序")).
		SetActive(true)
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *AlgoScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *AlgoScene) reset() {
	scene.Reset(s.player, s.replayTo, s.playbackBar)
	s.selected = canvas.NoBar
}

func (s *AlgoScene) toggleAlgorithm() {
	s.setAlgorithm((s.algorithmIndex + 1) % len(algorithmChoices))
}

func (s *AlgoScene) newData() {
	s.replaceDataset(randomValues(len(s.initial)))
}

func (s *AlgoScene) toggleSize() {
	s.replaceDataset(randomValues(nextSize(len(s.initial))))
}

func (s *AlgoScene) replaceDataset(values []int) {
	initial := append([]int(nil), values...)
	s.initial = initial
	s.player = scene.RebuildPlayer(
		s.player,
		s.algorithm().steps(initial),
		baseStepInterval,
		s.now,
		s.playbackBar,
	)
	s.reset()
	s.hovered = canvas.NoBar
}

func (s *AlgoScene) setAlgorithm(index int) {
	if index < 0 || index >= len(algorithmChoices) || index == s.algorithmIndex {
		return
	}
	s.algorithmIndex = index
	s.player = scene.RebuildPlayer(
		s.player,
		algorithmChoices[index].steps(s.initial),
		baseStepInterval,
		s.now,
		s.playbackBar,
	)
	s.reset()
}

func (s *AlgoScene) algorithm() algorithmChoice {
	return algorithmChoices[s.algorithmIndex]
}

func (s *AlgoScene) canvasInput() scene.CanvasInput {
	return scene.CanvasInput{
		Camera:   &s.camera,
		Hovered:  &s.hovered,
		NoTarget: canvas.NoBar,
		HitTest:  s.hitTestBar,
		OnClick:  s.selectBar,
	}
}

func (s *AlgoScene) handleCanvasInput(gtx layout.Context) {
	s.canvasInput().Update(gtx)
}

func (s *AlgoScene) handlePointerEvent(pe pointer.Event) {
	s.canvasInput().HandlePointer(pe)
}

func (s *AlgoScene) selectBar(index int) {
	if index == canvas.NoBar {
		s.selected = canvas.NoBar
		return
	}
	s.player.Pause()
	s.selected = index
	s.hovered = index
}

func (s *AlgoScene) hitTestBar(pos f32.Point) int {
	if !s.viewportValid {
		return canvas.NoBar
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTestBar(world.Round(), s.values)
}

func (s *AlgoScene) validBar(index int) bool {
	return index >= 0 && index < len(s.values)
}

func (s *AlgoScene) applyStep(step Step) {
	s.last = step
	s.hasLast = true
	s.swapAnim = nil

	switch step.Kind {
	case Compare:
		s.stats.Comparisons++
	case Swap:
		s.stats.Swaps++
		s.values[step.I], s.values[step.J] = s.values[step.J], s.values[step.I]
		s.swapAnim = &swapAnimation{
			start:    s.now,
			duration: anim.DurationAtSpeed(baseSwapDuration, s.player.Speed()),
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

	speed := playback.SpeedText(s.player.Speed())

	if !s.hasLast {
		return fmt.Sprintf(
			"共 %d 步 · 速度 %s，点击「播放」或「单步」开始",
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

func (s *AlgoScene) statsLabels() []string {
	return []string{
		fmt.Sprintf("比较 %d", s.stats.Comparisons),
		fmt.Sprintf("交换 %d", s.stats.Swaps),
	}
}

func (s *AlgoScene) statsText() string {
	return strings.Join(s.statsLabels(), " · ")
}

func (s *AlgoScene) inspectText() string {
	parts := make([]string, 0, 2)
	if s.validBar(s.selected) {
		parts = append(
			parts,
			fmt.Sprintf("选中 [%d] = %d", s.selected, s.values[s.selected]),
		)
	}
	if s.validBar(s.hovered) {
		parts = append(
			parts,
			fmt.Sprintf("悬停 [%d] = %d", s.hovered, s.values[s.hovered]),
		)
	}
	if len(parts) == 0 {
		return "将指针移到柱子上查看数值，点击柱子暂停并选中 · 滚轮缩放 · 拖动平移"
	}
	return strings.Join(parts, " · ")
}

func (s *AlgoScene) barView() barView {
	return barView{
		values:   s.values,
		sorted:   s.sorted,
		last:     s.last,
		hasLast:  s.hasLast,
		anim:     s.swapAnim,
		hovered:  s.hovered,
		selected: s.selected,
	}
}

// Element
//
// Scene 生命周期：构建 UI Tree。
func (s *AlgoScene) Element(th *style.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s.theme = th
		s.syncButtons()

		dataActions := container.Row(
			container.Options{
				Spacing:   th.Spacing.Small,
				Alignment: layout.Middle,
			},
			s.newDataButton.Element(th),
			s.sizeButton.Element(th),
			s.algorithmButton.Element(th),
		)

		return scene.Page{
			Title:       s.algorithm().title,
			Stats:       s.statsLabels(),
			Transport:   s.playbackBar.TransportElement(th),
			Speed:       s.playbackBar.SpeedElement(th),
			Actions:     dataActions,
			Timeline:    s.playbackBar.TimelineElement(th),
			Meta:        fmt.Sprintf("%d 根 · 步骤 %d/%d", len(s.values), s.player.Cursor(), s.player.Total()),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport, s.viewportValid = fitBarsViewport(gtx, s.values)
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawBars(gtx, th, s.barView(), s.camera.Camera)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *AlgoScene) Name() string {
	return "algo"
}
