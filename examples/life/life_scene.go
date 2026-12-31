package main

import (
	"fmt"
	"image"
	"strings"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/rocwg/gorogio/application"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/container"
	"github.com/rocwg/gorogio/examples/internal/scene"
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

	viewport      canvas.GridViewport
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

	s := &LifeScene{
		board:   board,
		hovered: canvas.NoCell,
		camera:  canvas.NewCameraController(),
		player:  playback.NewPlayer(LifeSteps(board), baseStepInterval),
	}

	s.clearButton = component.NewToolbarButton("清空").OnClick(s.clearBoard)
	s.sampleButton = component.NewToolbarButton("示例").OnClick(s.loadSample)
	s.themeButton = component.NewToolbarButton("深色").OnClick(s.toggleTheme)
	s.zoomButton = component.NewToolbarButton("缩放 100%").OnClick(s.camera.Reset)
	s.playbackBar = component.NewPlaybackBar(s.player).
		OnPrev(s.stepBack).
		OnStep(s.manualStep).
		OnReset(s.reset).
		OnSeek(s.seek)

	s.replayTo(0)
	s.playbackBar.Sync()
	return s
}

// Update 每一帧处理输入事件、推进播放并请求必要的重绘。
func (s *LifeScene) Update(gtx layout.Context) {
	scene.Update(gtx, &s.now, s.player, s.playbackBar, scene.FrameHooks[LifeStep]{
		Sync: s.syncButtons,
		UpdateControls: func(gtx layout.Context) {
			s.clearButton.Update(gtx)
			s.sampleButton.Update(gtx)
			s.themeButton.Update(gtx)
			s.zoomButton.Update(gtx)
		},
		UpdateCanvas: s.handleCanvasInput,
		Apply:        s.applyStep,
	})
}

func (s *LifeScene) manualStep() {
	scene.ManualStep(s.player, s.applyStep, s.playbackBar)
}

func (s *LifeScene) stepBack() {
	scene.StepBack(s.player, s.replayTo, s.playbackBar)
}

func (s *LifeScene) seek(cursor int) {
	scene.Seek(s.player, cursor, s.replayTo, s.playbackBar)
}

func (s *LifeScene) replayTo(cursor int) {
	s.state = replayLife(s.board, s.player.Steps(), cursor)
}

func (s *LifeScene) reset() {
	scene.Reset(s.player, s.replayTo, s.playbackBar)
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
	s.player = scene.RebuildPlayer(
		s.player,
		LifeSteps(s.board),
		baseStepInterval,
		s.now,
		s.playbackBar,
	)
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
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *LifeScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *LifeScene) canvasInput() scene.CanvasInput {
	return scene.CanvasInput{
		Camera:   &s.camera,
		Hovered:  &s.hovered,
		NoTarget: canvas.NoCell,
		HitTest:  s.hitTestCell,
		OnClick:  s.editCell,
	}
}

func (s *LifeScene) handleCanvasInput(gtx layout.Context) {
	s.canvasInput().Update(gtx)
}

func (s *LifeScene) handlePointerEvent(pe pointer.Event) {
	s.canvasInput().HandlePointer(pe)
}

func (s *LifeScene) hitTestCell(pos f32.Point) int {
	if !s.viewportValid {
		return canvas.NoCell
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

	speed := playback.SpeedText(s.player.Speed())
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
	return func(gtx layout.Context) layout.Dimensions {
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

		return scene.Page{
			Title:       "生命游戏 · Game of Life",
			Stats:       s.statsLabels(),
			Transport:   s.playbackBar.TransportElement(th),
			Speed:       s.playbackBar.SpeedElement(th),
			Actions:     editButtons,
			Timeline:    s.playbackBar.TimelineElement(th),
			Meta:        fmt.Sprintf("%d 列 × %d 行 · 代 %d/%d", lifeCols, lifeRows, s.player.Cursor(), s.player.Total()),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Legend:      primitive.Legend(th, lifeLegendItems(pal)),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport, s.viewportValid = canvas.FitGrid(
							image.Rectangle{Max: gtx.Constraints.Max},
							lifeCols,
							lifeRows,
							gtx.Dp(lifeGapDp),
						)
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawLife(gtx, pal, s.view(), s.camera.Camera)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *LifeScene) Name() string {
	return "life"
}
