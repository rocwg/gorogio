package main

import (
	"fmt"
	"image"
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
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const baseStepInterval = 120 * time.Millisecond

type editMode int

const (
	editWall editMode = iota
	editStart
	editEnd
)

func (m editMode) hint() string {
	switch m {
	case editStart:
		return "起点（点击移动）"
	case editEnd:
		return "终点（点击移动）"
	default:
		return "墙体（点击切换）"
	}
}

// 编译期检查
var _ application.Scene = (*MazeScene)(nil)

// MazeScene 是第二个算法可视化场景：网格迷宫 BFS 寻路。
type MazeScene struct {
	walls    []bool
	start    int
	end      int
	visited  []bool
	frontier []bool
	path     []bool

	last    Step
	hasLast bool
	pulse   *pulseAnimation

	mode    editMode
	hovered int

	viewport      canvas.GridViewport
	viewportValid bool

	camera canvas.CameraController

	player *playback.Player[Step]
	now    time.Time
	theme  *style.Theme

	playbackBar *component.PlaybackBar[Step]
	wallButton  *component.Button
	startButton *component.Button
	endButton   *component.Button
	themeButton *component.Button
	zoomButton  *component.Button
}

// NewMazeScene 创建带内置迷宫的 BFS 可视化场景。
func NewMazeScene() *MazeScene {
	walls, start, end := defaultMaze()
	return newMazeSceneWith(walls, start, end)
}

func newMazeSceneWith(walls []bool, start, end int) *MazeScene {
	wallsCopy := append([]bool(nil), walls...)
	if start >= 0 && start < len(wallsCopy) {
		wallsCopy[start] = false
	}
	if end >= 0 && end < len(wallsCopy) {
		wallsCopy[end] = false
	}

	s := &MazeScene{
		walls:   wallsCopy,
		start:   start,
		end:     end,
		hovered: canvas.NoCell,
		camera:  canvas.NewCameraController(),
		player:  playback.NewPlayer(BFSSteps(wallsCopy, start, end), baseStepInterval),
	}

	s.wallButton = component.NewToolbarButton("画墙").OnClick(func() {
		s.setEditMode(editWall)
	})
	s.startButton = component.NewToolbarButton("起点").OnClick(func() {
		s.setEditMode(editStart)
	})
	s.endButton = component.NewToolbarButton("终点").OnClick(func() {
		s.setEditMode(editEnd)
	})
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
func (s *MazeScene) Update(gtx layout.Context) {
	scene.Update(gtx, &s.now, s.player, s.playbackBar, scene.FrameHooks[Step]{
		Sync: s.syncButtons,
		UpdateControls: func(gtx layout.Context) {
			s.wallButton.Update(gtx)
			s.startButton.Update(gtx)
			s.endButton.Update(gtx)
			s.themeButton.Update(gtx)
			s.zoomButton.Update(gtx)
		},
		UpdateCanvas: s.handleCanvasInput,
		Apply:        s.applyStep,
		AfterTick: func(now time.Time) bool {
			if s.pulse != nil &&
				now.Sub(s.pulse.start) >= s.pulse.duration {
				s.pulse = nil
			}
			return s.pulse != nil
		},
	})
}

func (s *MazeScene) manualStep() {
	scene.ManualStep(s.player, s.applyStep, s.playbackBar)
}

func (s *MazeScene) stepBack() {
	scene.StepBack(s.player, s.replayTo, s.playbackBar)
}

func (s *MazeScene) seek(cursor int) {
	scene.Seek(s.player, cursor, s.replayTo, s.playbackBar)
}

func (s *MazeScene) replayTo(cursor int) {
	state := replayMaze(s.walls, s.player.Steps(), cursor)
	s.visited = state.visited
	s.frontier = state.frontier
	s.path = state.path
	s.last = state.last
	s.hasLast = state.hasLast
	s.pulse = nil
}

func (s *MazeScene) syncButtons() {
	s.playbackBar.Sync()
	s.wallButton.SetActive(s.mode == editWall)
	s.startButton.SetActive(s.mode == editStart)
	s.endButton.SetActive(s.mode == editEnd)
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *MazeScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *MazeScene) reset() {
	scene.Reset(s.player, s.replayTo, s.playbackBar)
}

func (s *MazeScene) setEditMode(mode editMode) {
	s.mode = mode
}

func (s *MazeScene) validCell(index int) bool {
	return index >= 0 && index < len(s.walls)
}

func (s *MazeScene) editCell(index int) {
	if !s.validCell(index) {
		return
	}

	switch s.mode {
	case editWall:
		if index == s.start || index == s.end {
			return
		}
		s.walls[index] = !s.walls[index]
	case editStart:
		if index == s.start || index == s.end {
			return
		}
		s.walls[index] = false
		s.start = index
	case editEnd:
		if index == s.start || index == s.end {
			return
		}
		s.walls[index] = false
		s.end = index
	default:
		return
	}

	s.rebuildMaze()
}

func (s *MazeScene) rebuildMaze() {
	s.player = scene.RebuildPlayer(
		s.player,
		BFSSteps(s.walls, s.start, s.end),
		baseStepInterval,
		s.now,
		s.playbackBar,
	)
	s.reset()
}

func (s *MazeScene) canvasInput() scene.CanvasInput {
	return scene.CanvasInput{
		Camera:   &s.camera,
		Hovered:  &s.hovered,
		NoTarget: canvas.NoCell,
		HitTest:  s.hitTestCell,
		OnClick:  s.editCell,
	}
}

func (s *MazeScene) handleCanvasInput(gtx layout.Context) {
	s.canvasInput().Update(gtx)
}

func (s *MazeScene) handlePointerEvent(pe pointer.Event) {
	s.canvasInput().HandlePointer(pe)
}

func (s *MazeScene) hitTestCell(pos f32.Point) int {
	if !s.viewportValid {
		return canvas.NoCell
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTest(world.Round())
}

func (s *MazeScene) applyStep(step Step) {
	s.last = step
	s.hasLast = true
	s.pulse = nil

	if s.validCell(step.Index) {
		switch step.Kind {
		case Discover:
			s.frontier[step.Index] = true
		case Visit:
			s.frontier[step.Index] = false
			s.visited[step.Index] = true
		case Path:
			s.path[step.Index] = true
		}
	}

	if step.Kind != Done && s.validCell(step.Index) {
		s.pulse = &pulseAnimation{
			start:    s.now,
			duration: anim.DurationAtSpeed(basePulseDuration, s.player.Speed()),
			index:    step.Index,
		}
	}
}

func (s *MazeScene) stats() mazeStats {
	return countMazeState(mazeState{
		visited:  s.visited,
		frontier: s.frontier,
		path:     s.path,
	})
}

func (s *MazeScene) statsLabels() []string {
	stats := s.stats()
	return []string{
		fmt.Sprintf("访问 %d", stats.Visited),
		fmt.Sprintf("边界 %d", stats.Frontier),
		fmt.Sprintf("路径 %d", stats.Path),
	}
}

func (s *MazeScene) statsText() string {
	return strings.Join(s.statsLabels(), " · ")
}

func cellLabel(index int) string {
	return fmt.Sprintf("(%d,%d)", index%mazeCols, index/mazeCols)
}

func (s *MazeScene) statusText() string {
	if s.player.Done() {
		if s.validCell(s.end) && s.path[s.end] {
			return "寻路完成"
		}
		return "未找到路径"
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
	case Discover:
		text = fmt.Sprintf("发现格子 %s", cellLabel(s.last.Index))
	case Visit:
		text = fmt.Sprintf("访问格子 %s", cellLabel(s.last.Index))
	case Path:
		text = fmt.Sprintf("回溯路径 %s", cellLabel(s.last.Index))
	case Done:
		return "寻路完成"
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

func (s *MazeScene) inspectText() string {
	text := "编辑：" + s.mode.hint()
	if !s.validCell(s.hovered) {
		return text + " · 滚轮缩放 · 拖动平移"
	}
	return fmt.Sprintf(
		"%s · 悬停 %s %s · %s",
		text,
		cellLabel(s.hovered),
		s.cellStateText(s.hovered),
		s.cellActionHint(s.hovered),
	)
}

func (s *MazeScene) cellActionHint(index int) string {
	switch s.mode {
	case editWall:
		switch {
		case index == s.start:
			return "起点不可改为墙体"
		case index == s.end:
			return "终点不可改为墙体"
		case s.walls[index]:
			return "点击移除墙体"
		default:
			return "点击添加墙体"
		}
	case editStart:
		switch {
		case index == s.start:
			return "当前起点"
		case index == s.end:
			return "终点不可设为起点"
		case s.walls[index]:
			return "点击清除墙体并设为起点"
		default:
			return "点击设为起点"
		}
	case editEnd:
		switch {
		case index == s.end:
			return "当前终点"
		case index == s.start:
			return "起点不可设为终点"
		case s.walls[index]:
			return "点击清除墙体并设为终点"
		default:
			return "点击设为终点"
		}
	default:
		return ""
	}
}

func (s *MazeScene) cellStateText(index int) string {
	switch {
	case index == s.start:
		return "起点"
	case index == s.end:
		return "终点"
	case s.walls[index]:
		return "墙壁"
	case s.path[index]:
		return "路径"
	case s.visited[index]:
		return "已访问"
	case s.frontier[index]:
		return "边界"
	default:
		return "空地"
	}
}

func mazeLegendItems(pal mazePalette) []primitive.LegendItem {
	return []primitive.LegendItem{
		{Color: pal.start, Label: "起点"},
		{Color: pal.end, Label: "终点"},
		{Color: pal.wall, Label: "墙壁"},
		{Color: pal.frontier, Label: "边界"},
		{Color: pal.visited, Label: "已访问"},
		{Color: pal.path, Label: "路径"},
		{Color: pal.empty, Label: "空地"},
	}
}

func (s *MazeScene) view() mazeView {
	return mazeView{
		walls:    s.walls,
		visited:  s.visited,
		frontier: s.frontier,
		path:     s.path,
		start:    s.start,
		end:      s.end,
		hovered:  s.hovered,
		pulse:    s.pulse,
	}
}

// Element 构建 UI Tree。
func (s *MazeScene) Element(th *style.Theme) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		s.theme = th
		s.syncButtons()
		pal := mazePaletteFor(th)

		editModes := container.Row(
			container.Options{
				Spacing:   th.Spacing.Small,
				Alignment: layout.Middle,
			},
			s.wallButton.Element(th),
			s.startButton.Element(th),
			s.endButton.Element(th),
		)

		return scene.Page{
			Title:       "迷宫寻路 · BFS",
			Stats:       s.statsLabels(),
			Transport:   s.playbackBar.TransportElement(th),
			Speed:       s.playbackBar.SpeedElement(th),
			Actions:     editModes,
			Timeline:    s.playbackBar.TimelineElement(th),
			Meta:        fmt.Sprintf("%d×%d · 步骤 %d/%d", mazeCols, mazeRows, s.player.Cursor(), s.player.Total()),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Legend:      primitive.Legend(th, mazeLegendItems(pal)),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport, s.viewportValid = canvas.FitGrid(
							image.Rectangle{Max: gtx.Constraints.Max},
							mazeCols,
							mazeRows,
							gtx.Dp(mazeGapDp),
						)
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawMaze(gtx, pal, s.view(), s.camera.Camera)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *MazeScene) Name() string {
	return "maze"
}
