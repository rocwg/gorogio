package main

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/modifier"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

var speedChoices = []float64{1, 2, 4}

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

	canvasTag     struct{}
	viewport      canvas.Viewport
	viewportValid bool
	canvasBounds  image.Rectangle
	contentBounds image.Rectangle

	camera canvas.Camera
	drag   canvas.DragGesture

	algorithmIndex int
	player         *Player
	now            time.Time
	theme          *style.Theme

	playButton      *component.Button
	prevButton      *component.Button
	stepButton      *component.Button
	resetButton     *component.Button
	newDataButton   *component.Button
	sizeButton      *component.Button
	algorithmButton *component.Button
	speedButton     *component.Button
	themeButton     *component.Button
	zoomButton      *component.Button
	timeline        *component.Slider
}

// NewAlgoScene 创建带随机数据的场景。
func NewAlgoScene() *AlgoScene {
	return newAlgoSceneWithValues(randomValues(barCount))
}

func newAlgoSceneWithValues(values []int) *AlgoScene {
	initial := append([]int(nil), values...)
	scene := &AlgoScene{
		initial:  initial,
		values:   append([]int(nil), initial...),
		sorted:   make([]bool, len(initial)),
		hovered:  canvas.NoBar,
		selected: canvas.NoBar,
		camera:   canvas.NewCamera(),
		player:   NewPlayer(algorithmChoices[0].steps(initial)),
	}

	scene.playButton = component.NewButton("播放").
		SetVariant(component.ButtonPrimary).
		SetCompact(true).
		OnClick(func() {
			scene.player.Toggle(scene.now)
		})
	scene.stepButton = newToolbarButton("单步").OnClick(scene.manualStep)
	scene.prevButton = newToolbarButton("上一步").OnClick(scene.stepBack)
	scene.resetButton = newToolbarButton("重置").OnClick(scene.reset)
	scene.newDataButton = newToolbarButton("新数据").OnClick(scene.newData)
	scene.sizeButton = newToolbarButton("规模").OnClick(scene.toggleSize)
	scene.algorithmButton = newToolbarButton("算法").OnClick(scene.toggleAlgorithm)
	scene.speedButton = newToolbarButton("速度").OnClick(scene.cycleSpeed)
	scene.themeButton = newToolbarButton("深色").OnClick(scene.toggleTheme)
	scene.zoomButton = newToolbarButton("缩放 100%").OnClick(scene.resetCamera)
	scene.timeline = component.NewSlider(0, float64(scene.player.Total()))
	scene.timeline.OnChange(func(value float64) {
		scene.seek(int(math.Round(value)))
	})

	return scene
}

// Update
//
// Scene 生命周期：处理输入事件并按时间推进播放。
func (s *AlgoScene) Update(
	gtx layout.Context,
) {
	s.now = gtx.Now
	s.syncButtons()

	s.playButton.Update(gtx)
	s.prevButton.Update(gtx)
	s.stepButton.Update(gtx)
	s.resetButton.Update(gtx)
	s.newDataButton.Update(gtx)
	s.sizeButton.Update(gtx)
	s.algorithmButton.Update(gtx)
	s.speedButton.Update(gtx)
	s.themeButton.Update(gtx)
	s.zoomButton.Update(gtx)
	s.timeline.Update(gtx)

	s.handleCanvasInput(gtx)

	advanced, next, wake := s.player.Tick(gtx.Now)
	if advanced > 0 {
		start := s.player.Cursor() - advanced
		steps := s.player.Steps()
		for i := start; i < start+advanced; i++ {
			s.applyStep(steps[i], gtx.Now)
		}
	}
	s.syncSlider()

	if s.swapAnim != nil &&
		gtx.Now.Sub(s.swapAnim.start) >= s.swapAnim.duration {
		s.swapAnim = nil
	}

	s.syncButtons()

	if wake {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
	if s.swapAnim != nil {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(anim.FrameInterval)})
	}
}

func (s *AlgoScene) manualStep() {
	if step, ok := s.player.Step(); ok {
		s.applyStep(step, s.now)
	}
	s.syncSlider()
}

func (s *AlgoScene) stepBack() {
	s.seek(s.player.Cursor() - 1)
}

func (s *AlgoScene) seek(cursor int) {
	s.player.Seek(cursor)
	s.replayTo(s.player.Cursor())
	s.syncSlider()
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

func (s *AlgoScene) syncSlider() {
	s.timeline.SetRange(0, float64(s.player.Total()))
	s.timeline.SetValue(float64(s.player.Cursor()))
}

func (s *AlgoScene) syncButtons() {
	if s.player.Playing() {
		s.playButton.SetText("暂停")
	} else {
		s.playButton.SetText("播放")
	}
	s.playButton.SetDisabled(s.player.Done())
	s.prevButton.SetDisabled(s.player.Cursor() <= 0)
	s.stepButton.SetDisabled(s.player.Done())
	s.resetButton.SetDisabled(s.player.Cursor() == 0 && !s.player.Playing())
	s.speedButton.SetText("速度 " + speedText(s.player.Speed())).SetActive(true)
	s.sizeButton.SetText(fmt.Sprintf("规模 %d", len(s.values)))
	s.algorithmButton.
		SetText("算法 " + strings.TrimSuffix(s.algorithm().title, "排序")).
		SetActive(true)
	if s.theme != nil && s.theme.Palette.IsDark() {
		s.themeButton.SetText("浅色")
	} else {
		s.themeButton.SetText("深色")
	}
	s.zoomButton.
		SetText(fmt.Sprintf("缩放 %d%%", int(math.Round(float64(s.camera.ZoomValue())*100)))).
		SetActive(!s.camera.IsDefault())
}

func (s *AlgoScene) toggleTheme() {
	if s.theme != nil {
		s.theme.TogglePalette()
	}
}

func (s *AlgoScene) resetCamera() {
	s.camera.Reset()
	s.clampCamera()
}

func (s *AlgoScene) clampCamera() {
	if s.viewportValid &&
		s.canvasBounds.Dx() > 0 && s.canvasBounds.Dy() > 0 {
		s.camera.Clamp(s.canvasBounds, s.contentBounds)
	}
}

func newToolbarButton(text string) *component.Button {
	return component.NewButton(text).
		SetVariant(component.ButtonSecondary).
		SetCompact(true)
}

func (s *AlgoScene) reset() {
	s.player.Reset()
	s.replayTo(0)
	s.selected = canvas.NoBar
	s.syncSlider()
}

func (s *AlgoScene) toggleAlgorithm() {
	s.setAlgorithm((s.algorithmIndex + 1) % len(algorithmChoices))
}

func (s *AlgoScene) cycleSpeed() {
	next := speedChoices[0]
	for _, speed := range speedChoices {
		if speed > s.player.Speed() {
			next = speed
			break
		}
	}
	s.player.SetSpeed(s.now, next)
}

func (s *AlgoScene) newData() {
	s.replaceDataset(randomValues(len(s.initial)))
}

func (s *AlgoScene) toggleSize() {
	s.replaceDataset(randomValues(nextSize(len(s.initial))))
}

func (s *AlgoScene) replaceDataset(values []int) {
	initial := append([]int(nil), values...)
	speed := s.player.Speed()
	s.initial = initial
	s.player = NewPlayer(s.algorithm().steps(initial))
	s.player.SetSpeed(s.now, speed)
	s.reset()
	s.hovered = canvas.NoBar
}

func (s *AlgoScene) setAlgorithm(index int) {
	if index < 0 || index >= len(algorithmChoices) || index == s.algorithmIndex {
		return
	}
	speed := s.player.Speed()
	s.algorithmIndex = index
	s.player = NewPlayer(algorithmChoices[index].steps(s.initial))
	s.player.SetSpeed(s.now, speed)
	s.reset()
}

func (s *AlgoScene) algorithm() algorithmChoice {
	return algorithmChoices[s.algorithmIndex]
}

func (s *AlgoScene) handleCanvasInput(gtx layout.Context) {
	filter := pointer.Filter{
		Target: &s.canvasTag,
		Kinds: pointer.Move |
			pointer.Drag |
			pointer.Enter |
			pointer.Leave |
			pointer.Cancel |
			pointer.Press |
			pointer.Release |
			pointer.Scroll,
		ScrollX: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
		ScrollY: pointer.ScrollRange{Min: -1 << 20, Max: 1 << 20},
	}
	for {
		ev, ok := gtx.Source.Event(filter)
		if !ok {
			return
		}
		pe, ok := ev.(pointer.Event)
		if !ok {
			continue
		}
		s.handlePointerEvent(pe)
	}
}

func (s *AlgoScene) handlePointerEvent(pe pointer.Event) {
	switch pe.Kind {
	case pointer.Enter:
		s.updateHover(pe.Position)
	case pointer.Move, pointer.Drag:
		s.updateHover(pe.Position)
		if delta, dragging := s.drag.Move(pe.Position); dragging {
			s.camera.Pan(delta)
			s.clampCamera()
		}
	case pointer.Leave:
		s.hovered = canvas.NoBar
	case pointer.Cancel:
		s.hovered = canvas.NoBar
		s.drag.Cancel()
	case pointer.Press:
		if pe.Source == pointer.Mouse && pe.Buttons != pointer.ButtonPrimary {
			return
		}
		s.drag.Press(pe.Position)
	case pointer.Release:
		if s.drag.Release() {
			s.selectAt(pe.Position)
		}
		s.updateHover(pe.Position)
	case pointer.Scroll:
		if factor := canvas.WheelZoomFactor(pe.Scroll.Y); factor != 1 {
			s.camera.ZoomAt(pe.Position, factor)
			s.clampCamera()
		}
		s.updateHover(pe.Position)
	}
}

func (s *AlgoScene) updateHover(pos f32.Point) {
	s.hovered = s.hitTestBar(pos)
}

func (s *AlgoScene) selectAt(pos f32.Point) {
	index := s.hitTestBar(pos)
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

func (s *AlgoScene) applyStep(step Step, now time.Time) {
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
			start:    now,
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

	speed := speedText(s.player.Speed())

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

func speedText(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64) + "x"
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
func (s *AlgoScene) Element(
	th *style.Theme,
) layout.Widget {

	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			s.theme = th
			s.syncButtons()

			playback := container.Row(
				container.Options{
					Spacing:   th.Spacing.Small,
					Alignment: layout.Middle,
				},
				s.playButton.Element(th),
				s.prevButton.Element(th),
				s.stepButton.Element(th),
				s.resetButton.Element(th),
			)
			dataActions := container.Row(
				container.Options{
					Spacing:   th.Spacing.Small,
					Alignment: layout.Middle,
				},
				s.newDataButton.Element(th),
				s.sizeButton.Element(th),
				s.algorithmButton.Element(th),
			)
			controls := container.Row(
				container.Options{Alignment: layout.Middle},
				playback,
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				s.speedButton.Element(th),
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				dataActions,
			)

			return layout.Flex{
				Axis: layout.Vertical,
			}.Layout(
				gtx,
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{
						Axis:      layout.Horizontal,
						Alignment: layout.Middle,
					}.Layout(
						gtx,
						container.Expand(primitive.H3(th, s.algorithm().title)),
						layout.Rigid(primitive.Chips(th, s.statsLabels()...)),
					)
				}),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Rigid(controls),
				layout.Rigid(container.VerticalSpace(4)),
				layout.Rigid(func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{
						Axis:      layout.Horizontal,
						Alignment: layout.Middle,
					}.Layout(
						gtx,
						container.Expand(s.timeline.Element(th)),
						layout.Rigid(container.HorizontalSpace(8)),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return primitive.Caption(
								th,
								fmt.Sprintf(
									"%d 根 · 步骤 %d/%d",
									len(s.values),
									s.player.Cursor(),
									s.player.Total(),
								),
							)(gtx)
						}),
						layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
						layout.Rigid(primitive.VerticalDivider(th)),
						layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
						layout.Rigid(s.zoomButton.Element(th)),
						layout.Rigid(container.HorizontalSpace(th.Spacing.Small)),
						layout.Rigid(s.themeButton.Element(th)),
					)
				}),
				layout.Rigid(container.VerticalSpace(4)),
				layout.Rigid(primitive.Body(th, s.statusText())),
				layout.Rigid(container.VerticalSpace(4)),
				layout.Rigid(primitive.Caption(th, s.inspectText())),
				layout.Rigid(container.VerticalSpace(12)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						size := gtx.Constraints.Max
						s.viewport, s.viewportValid = fitBarsViewport(gtx, s.values)
						if size.X > 0 && size.Y > 0 {
							s.canvasBounds = image.Rectangle{Max: size}
							s.contentBounds = s.canvasBounds
							s.clampCamera()
							defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
							event.Op(gtx.Ops, &s.canvasTag)
						}
						return drawBars(gtx, th, s.barView(), s.camera)
					},
				),
			)
		},
	)
}

func (s *AlgoScene) Name() string {
	return "algo"
}
