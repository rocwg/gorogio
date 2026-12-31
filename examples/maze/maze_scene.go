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

	canvasTag     struct{}
	viewport      gridViewport
	viewportValid bool
	canvasBounds  image.Rectangle
	contentBounds image.Rectangle

	camera canvas.Camera
	drag   canvas.DragGesture

	player *Player
	now    time.Time
	theme  *style.Theme

	playButton  *component.Button
	prevButton  *component.Button
	stepButton  *component.Button
	resetButton *component.Button
	speedButton *component.Button
	wallButton  *component.Button
	startButton *component.Button
	endButton   *component.Button
	themeButton *component.Button
	zoomButton  *component.Button
	timeline    *component.Slider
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

	scene := &MazeScene{
		walls:   wallsCopy,
		start:   start,
		end:     end,
		hovered: noCell,
		camera:  canvas.NewCamera(),
		player:  NewPlayer(BFSSteps(wallsCopy, start, end)),
	}

	scene.playButton = component.NewButton("播放").
		SetVariant(component.ButtonPrimary).
		SetCompact(true).
		OnClick(func() {
			scene.player.Toggle(scene.now)
		})
	scene.prevButton = newToolbarButton("上一步").OnClick(scene.stepBack)
	scene.stepButton = newToolbarButton("单步").OnClick(scene.manualStep)
	scene.resetButton = newToolbarButton("重置").OnClick(scene.reset)
	scene.speedButton = newToolbarButton("速度").OnClick(scene.cycleSpeed)
	scene.wallButton = newToolbarButton("画墙").OnClick(func() {
		scene.setEditMode(editWall)
	})
	scene.startButton = newToolbarButton("起点").OnClick(func() {
		scene.setEditMode(editStart)
	})
	scene.endButton = newToolbarButton("终点").OnClick(func() {
		scene.setEditMode(editEnd)
	})
	scene.themeButton = newToolbarButton("深色").OnClick(scene.toggleTheme)
	scene.zoomButton = newToolbarButton("缩放 100%").OnClick(scene.resetCamera)
	scene.timeline = component.NewSlider(0, float64(scene.player.Total()))
	scene.timeline.OnChange(func(value float64) {
		scene.seek(int(math.Round(value)))
	})

	scene.replayTo(0)
	scene.syncSlider()
	return scene
}

// Update 每一帧处理输入事件、推进播放并请求必要的重绘。
func (s *MazeScene) Update(gtx layout.Context) {
	s.now = gtx.Now
	s.syncButtons()

	s.playButton.Update(gtx)
	s.prevButton.Update(gtx)
	s.stepButton.Update(gtx)
	s.resetButton.Update(gtx)
	s.speedButton.Update(gtx)
	s.wallButton.Update(gtx)
	s.startButton.Update(gtx)
	s.endButton.Update(gtx)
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

	if s.pulse != nil &&
		gtx.Now.Sub(s.pulse.start) >= s.pulse.duration {
		s.pulse = nil
	}

	s.syncButtons()

	if wake {
		gtx.Execute(op.InvalidateCmd{At: next})
	}
	if s.pulse != nil {
		gtx.Execute(op.InvalidateCmd{At: gtx.Now.Add(anim.FrameInterval)})
	}
}

func (s *MazeScene) manualStep() {
	if step, ok := s.player.Step(); ok {
		s.applyStep(step, s.now)
	}
	s.syncSlider()
}

func (s *MazeScene) stepBack() {
	s.seek(s.player.Cursor() - 1)
}

func (s *MazeScene) seek(cursor int) {
	s.player.Seek(cursor)
	s.replayTo(s.player.Cursor())
	s.syncSlider()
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

func (s *MazeScene) syncSlider() {
	s.timeline.SetRange(0, float64(s.player.Total()))
	s.timeline.SetValue(float64(s.player.Cursor()))
}

func (s *MazeScene) syncButtons() {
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
	s.wallButton.SetActive(s.mode == editWall)
	s.startButton.SetActive(s.mode == editStart)
	s.endButton.SetActive(s.mode == editEnd)
	if s.theme != nil && s.theme.Palette.IsDark() {
		s.themeButton.SetText("浅色")
	} else {
		s.themeButton.SetText("深色")
	}
	s.zoomButton.
		SetText(fmt.Sprintf("缩放 %d%%", int(math.Round(float64(s.camera.ZoomValue())*100)))).
		SetActive(!s.camera.IsDefault())
}

func (s *MazeScene) toggleTheme() {
	if s.theme != nil {
		s.theme.TogglePalette()
	}
}

func (s *MazeScene) resetCamera() {
	s.camera.Reset()
	s.clampCamera()
}

func (s *MazeScene) clampCamera() {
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

func (s *MazeScene) reset() {
	s.player.Reset()
	s.replayTo(0)
	s.syncSlider()
}

func (s *MazeScene) cycleSpeed() {
	next := speedChoices[0]
	for _, speed := range speedChoices {
		if speed > s.player.Speed() {
			next = speed
			break
		}
	}
	s.player.SetSpeed(s.now, next)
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
	speed := s.player.Speed()
	s.player = NewPlayer(BFSSteps(s.walls, s.start, s.end))
	s.player.SetSpeed(s.now, speed)
	s.reset()
}

func (s *MazeScene) handleCanvasInput(gtx layout.Context) {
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

func (s *MazeScene) handlePointerEvent(pe pointer.Event) {
	switch pe.Kind {
	case pointer.Enter:
		s.hovered = s.hitTestCell(pe.Position)
	case pointer.Move, pointer.Drag:
		s.hovered = s.hitTestCell(pe.Position)
		if delta, dragging := s.drag.Move(pe.Position); dragging {
			s.camera.Pan(delta)
			s.clampCamera()
		}
	case pointer.Leave:
		s.hovered = noCell
	case pointer.Cancel:
		s.hovered = noCell
		s.drag.Cancel()
	case pointer.Press:
		if pe.Source == pointer.Mouse && pe.Buttons != pointer.ButtonPrimary {
			return
		}
		s.drag.Press(pe.Position)
	case pointer.Release:
		if s.drag.Release() {
			s.editCell(s.hitTestCell(pe.Position))
		}
		s.hovered = s.hitTestCell(pe.Position)
	case pointer.Scroll:
		if factor := canvas.WheelZoomFactor(pe.Scroll.Y); factor != 1 {
			s.camera.ZoomAt(pe.Position, factor)
			s.clampCamera()
		}
		s.hovered = s.hitTestCell(pe.Position)
	}
}

func (s *MazeScene) hitTestCell(pos f32.Point) int {
	if !s.viewportValid {
		return noCell
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTest(world.Round())
}

func (s *MazeScene) applyStep(step Step, now time.Time) {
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
			start:    now,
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

func speedText(speed float64) string {
	return strconv.FormatFloat(speed, 'f', -1, 64) + "x"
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
	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			s.theme = th
			s.syncButtons()
			pal := mazePaletteFor(th)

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
			editModes := container.Row(
				container.Options{
					Spacing:   th.Spacing.Small,
					Alignment: layout.Middle,
				},
				s.wallButton.Element(th),
				s.startButton.Element(th),
				s.endButton.Element(th),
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
				editModes,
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
						container.Expand(primitive.H3(th, "迷宫寻路 · BFS")),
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
									"%d×%d · 步骤 %d/%d",
									mazeCols,
									mazeRows,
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
				layout.Rigid(primitive.Legend(th, mazeLegendItems(pal))),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						size := gtx.Constraints.Max
						s.viewport, s.viewportValid = fitGridViewport(gtx, mazeCols, mazeRows)
						if size.X > 0 && size.Y > 0 {
							s.canvasBounds = image.Rectangle{Max: size}
							s.contentBounds = s.canvasBounds
							s.clampCamera()
							defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
							event.Op(gtx.Ops, &s.canvasTag)
						}
						return drawMaze(gtx, pal, s.view(), s.camera)
					},
				),
			)
		},
	)
}

func (s *MazeScene) Name() string {
	return "maze"
}
