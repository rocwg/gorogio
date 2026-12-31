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

	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/modifier"
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const baseStepInterval = 220 * time.Millisecond

// 编译期检查
var _ application.Scene = (*LifeScene)(nil)

// LifeScene 是第四个算法可视化场景：Conway 生命游戏的有限代回放。
type LifeScene struct {
	board []bool
	state lifeState

	hovered int

	viewport      lifeViewport
	viewportValid bool

	camera canvas.CameraController

	player *playback.Player[LifeStep]
	now    time.Time
	theme  *style.Theme

	playbackBar  *component.PlaybackBar[LifeStep]
	clearButton  *component.Button
	sampleButton *component.Button
	themeButton  *component.Button
	zoomButton   *component.Button
}

// NewLifeScene 创建使用内置图案的生命游戏场景。
func NewLifeScene() *LifeScene {
	return newLifeSceneWith(defaultLifeBoard())
}

func newLifeSceneWith(initial []bool) *LifeScene {
	board := make([]bool, lifeCols*lifeRows)
	copy(board, initial)

	scene := &LifeScene{
		board:   board,
		hovered: noCell,
		camera:  canvas.NewCameraController(),
		player:  playback.NewPlayer(LifeSteps(board), baseStepInterval),
	}

	scene.clearButton = newToolbarButton("清空").OnClick(scene.clearBoard)
	scene.sampleButton = newToolbarButton("示例").OnClick(scene.loadSample)
	scene.themeButton = newToolbarButton("深色").OnClick(scene.toggleTheme)
	scene.zoomButton = newToolbarButton("缩放 100%").OnClick(scene.camera.Reset)
	scene.playbackBar = component.NewPlaybackBar(scene.player).
		OnPrev(scene.stepBack).
		OnStep(scene.manualStep).
		OnReset(scene.reset).
		OnSeek(scene.seek)

	scene.replayTo(0)
	scene.playbackBar.Sync()
	return scene
}

// Update 每一帧处理输入事件、推进播放并请求必要的重绘。
func (s *LifeScene) Update(gtx layout.Context) {
	s.now = gtx.Now
	s.syncButtons()

	s.playbackBar.Update(gtx)
	s.clearButton.Update(gtx)
	s.sampleButton.Update(gtx)
	s.themeButton.Update(gtx)
	s.zoomButton.Update(gtx)

	s.handleCanvasInput(gtx)

	advanced, next, wake := s.player.Tick(gtx.Now)
	if advanced > 0 {
		start := s.player.Cursor() - advanced
		steps := s.player.Steps()
		for i := start; i < start+advanced; i++ {
			s.applyStep(steps[i])
		}
	}
	s.playbackBar.Sync()
	s.syncButtons()

	if wake {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
}

func (s *LifeScene) manualStep() {
	if step, ok := s.player.Step(); ok {
		s.applyStep(step)
	}
	s.playbackBar.Sync()
}

func (s *LifeScene) stepBack() {
	s.seek(s.player.Cursor() - 1)
}

func (s *LifeScene) seek(cursor int) {
	s.player.Seek(cursor)
	s.replayTo(s.player.Cursor())
	s.playbackBar.Sync()
}

func (s *LifeScene) replayTo(cursor int) {
	s.state = replayLife(s.board, s.player.Steps(), cursor)
}

func (s *LifeScene) reset() {
	s.player.Reset()
	s.replayTo(0)
	s.playbackBar.Sync()
}

func (s *LifeScene) clearBoard() {
	clear(s.board)
	s.rebuildBoard()
}

func (s *LifeScene) loadSample() {
	copy(s.board, defaultLifeBoard())
	s.rebuildBoard()
}

func (s *LifeScene) rebuildBoard() {
	speed := s.player.Speed()
	s.player = playback.NewPlayer(LifeSteps(s.board), baseStepInterval)
	s.player.SetSpeed(s.now, speed)
	s.playbackBar.SetPlayer(s.player)
	s.reset()
}

func (s *LifeScene) validCell(index int) bool {
	return index >= 0 && index < len(s.board)
}

func (s *LifeScene) editCell(index int) {
	if !s.validCell(index) {
		return
	}

	cells := append([]bool(nil), s.state.cells...)
	if !validLifeIndex(index, len(cells)) {
		return
	}
	cells[index] = !cells[index]
	s.board = cells
	s.rebuildBoard()
}

func (s *LifeScene) syncButtons() {
	s.playbackBar.Sync()
	if s.theme != nil && s.theme.Palette.IsDark() {
		s.themeButton.SetText("浅色")
	} else {
		s.themeButton.SetText("深色")
	}
	s.zoomButton.
		SetText(fmt.Sprintf("缩放 %d%%", int(math.Round(float64(s.camera.ZoomValue())*100)))).
		SetActive(!s.camera.IsDefault())
}

func (s *LifeScene) toggleTheme() {
	if s.theme != nil {
		s.theme.TogglePalette()
	}
}

func newToolbarButton(text string) *component.Button {
	return component.NewButton(text).
		SetVariant(component.ButtonSecondary).
		SetCompact(true)
}

func (s *LifeScene) handleCanvasInput(gtx layout.Context) {
	s.camera.Update(gtx, s.handleCameraEvent)
}

func (s *LifeScene) handleCameraEvent(event canvas.CameraEvent) {
	switch event.Kind {
	case canvas.CameraHover:
		s.hovered = s.hitTestCell(event.Position)
	case canvas.CameraLeave:
		s.hovered = noCell
	case canvas.CameraClick:
		s.editCell(s.hitTestCell(event.Position))
	}
}

func (s *LifeScene) handlePointerEvent(pe pointer.Event) {
	for _, event := range s.camera.HandleEvent(pe) {
		s.handleCameraEvent(event)
	}
}

func (s *LifeScene) hitTestCell(pos f32.Point) int {
	if !s.viewportValid {
		return noCell
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTest(world.Round())
}

func (s *LifeScene) applyStep(step LifeStep) {
	s.state.apply(step)
}

func (s *LifeScene) stats() lifeStats {
	return countLifeState(s.state)
}

func (s *LifeScene) statsLabels() []string {
	stats := s.stats()
	return []string{
		fmt.Sprintf("第 %d 代", stats.Generation),
		fmt.Sprintf("存活 %d", stats.Alive),
		fmt.Sprintf("新生 %d", stats.Born),
		fmt.Sprintf("消散 %d", stats.Died),
	}
}

func (s *LifeScene) statsText() string {
	return strings.Join(s.statsLabels(), " · ")
}

func cellLabel(index int) string {
	return fmt.Sprintf("(%d,%d)", index%lifeCols, index/lifeCols)
}

func (s *LifeScene) statusText() string {
	if s.player.Done() {
		return fmt.Sprintf(
			"第 %d 代 · 存活 %d · 已达到预生成上限（重置或点击格子继续）",
			s.state.generation,
			s.state.alive,
		)
	}

	speed := speedText(s.player.Speed())
	if !s.state.hasLast {
		return fmt.Sprintf(
			"共 %d 代 · 速度 %s，点击「播放」或「单步」开始",
			s.player.Total(),
			speed,
		)
	}

	last := s.state.last
	text := fmt.Sprintf(
		"第 %d 代：存活 %d，新生 %d，消散 %d",
		last.Generation,
		s.state.alive,
		len(last.Born),
		len(last.Died),
	)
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

func (s *LifeScene) inspectText() string {
	if !s.validCell(s.hovered) || !validLifeIndex(s.hovered, len(s.state.cells)) {
		return "点击格子切换生死并重置 · 滚轮缩放 · 拖动平移"
	}

	state, action := "存活", "死亡"
	if !s.state.cells[s.hovered] {
		state, action = "死亡", "存活"
	}
	return fmt.Sprintf(
		"悬停 %s %s · 点击设为%s并重置",
		cellLabel(s.hovered),
		state,
		action,
	)
}

func lifeLegendItems(pal lifePalette) []primitive.LegendItem {
	return []primitive.LegendItem{
		{Color: pal.alive, Label: "存活"},
		{Color: pal.born, Label: "新生"},
		{Color: pal.died, Label: "消散"},
		{Color: pal.empty, Label: "死亡"},
	}
}

func (s *LifeScene) view() lifeView {
	return lifeView{
		cells:   s.state.cells,
		born:    s.state.born,
		died:    s.state.died,
		hovered: s.hovered,
	}
}

// Element 构建 UI Tree。
func (s *LifeScene) Element(th *style.Theme) layout.Widget {
	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			s.theme = th
			s.syncButtons()
			pal := lifePaletteFor(th)

			editButtons := container.Row(
				container.Options{
					Spacing:   th.Spacing.Small,
					Alignment: layout.Middle,
				},
				s.clearButton.Element(th),
				s.sampleButton.Element(th),
			)
			controls := container.Row(
				container.Options{Alignment: layout.Middle},
				s.playbackBar.TransportElement(th),
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				s.playbackBar.SpeedElement(th),
				container.HorizontalSpace(th.Spacing.Small),
				primitive.VerticalDivider(th),
				container.HorizontalSpace(th.Spacing.Small),
				editButtons,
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
						container.Expand(primitive.H3(th, "生命游戏 · Game of Life")),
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
						container.Expand(s.playbackBar.TimelineElement(th)),
						layout.Rigid(container.HorizontalSpace(8)),
						layout.Rigid(func(gtx layout.Context) layout.Dimensions {
							return primitive.Caption(
								th,
								fmt.Sprintf(
									"%d 列 × %d 行 · 代 %d/%d",
									lifeCols,
									lifeRows,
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
				layout.Rigid(container.VerticalSpace(8)),
				layout.Rigid(primitive.Legend(th, lifeLegendItems(pal))),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						size := gtx.Constraints.Max
						s.viewport, s.viewportValid = fitLifeViewport(gtx, lifeCols, lifeRows)
						if size.X > 0 && size.Y > 0 {
							bounds := image.Rectangle{Max: size}
							s.camera.SetBounds(bounds, bounds)
							defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
							event.Op(gtx.Ops, s.camera.Tag())
						}
						return drawLife(gtx, pal, s.view(), s.camera.Camera)
					},
				),
			)
		},
	)
}

func (s *LifeScene) Name() string {
	return "life"
}
