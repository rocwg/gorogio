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
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/primitive"
	"github.com/rocwg/gorogio/style"
)

const baseStepInterval = 400 * time.Millisecond

type editMode int

const (
	editSource editMode = iota
	editTarget
)

func (m editMode) hint() string {
	switch m {
	case editTarget:
		return "终点（点击移动）"
	default:
		return "起点（点击移动）"
	}
}

// 编译期检查
var _ application.Scene = (*DijkstraScene)(nil)

// DijkstraScene 是第三个算法可视化场景：加权图 Dijkstra 最短路回放。
type DijkstraScene struct {
	graph  weightedGraph
	source int
	target int

	state graphState
	pulse *pulseAnimation

	mode    editMode
	hovered int

	viewport      graphViewport
	viewportValid bool

	camera canvas.CameraController

	player *playback.Player[Step]
	now    time.Time
	theme  *style.Theme

	playbackBar  *component.PlaybackBar[Step]
	sourceButton *component.Button
	targetButton *component.Button
	themeButton  *component.Button
	zoomButton   *component.Button
}

// NewDijkstraScene 创建使用内置加权图的 Dijkstra 可视化场景。
func NewDijkstraScene() *DijkstraScene {
	g := defaultGraph()
	return newDijkstraSceneWith(g, 0, len(g.Nodes)-1)
}

func newDijkstraSceneWith(g weightedGraph, source, target int) *DijkstraScene {
	scene := &DijkstraScene{
		graph:   g,
		source:  source,
		target:  target,
		hovered: noNode,
		camera:  canvas.NewCameraController(),
		player: playback.NewPlayer(
			DijkstraSteps(g, source, target),
			baseStepInterval,
		),
	}

	scene.sourceButton = newToolbarButton("起点").OnClick(func() {
		scene.setEditMode(editSource)
	})
	scene.targetButton = newToolbarButton("终点").OnClick(func() {
		scene.setEditMode(editTarget)
	})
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
func (s *DijkstraScene) Update(gtx layout.Context) {
	s.now = gtx.Now
	s.syncButtons()

	s.playbackBar.Update(gtx)
	s.sourceButton.Update(gtx)
	s.targetButton.Update(gtx)
	s.themeButton.Update(gtx)
	s.zoomButton.Update(gtx)

	s.handleCanvasInput(gtx)

	advanced, next, wake := s.player.Tick(gtx.Now)
	if advanced > 0 {
		start := s.player.Cursor() - advanced
		steps := s.player.Steps()
		for i := start; i < start+advanced; i++ {
			s.applyStep(steps[i], gtx.Now)
		}
	}
	s.playbackBar.Sync()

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

func (s *DijkstraScene) manualStep() {
	if step, ok := s.player.Step(); ok {
		s.applyStep(step, s.now)
	}
	s.playbackBar.Sync()
}

func (s *DijkstraScene) stepBack() {
	s.seek(s.player.Cursor() - 1)
}

func (s *DijkstraScene) seek(cursor int) {
	s.player.Seek(cursor)
	s.replayTo(s.player.Cursor())
	s.playbackBar.Sync()
}

func (s *DijkstraScene) replayTo(cursor int) {
	s.state = replayDijkstra(s.graph, s.player.Steps(), cursor)
	s.pulse = nil
}

func (s *DijkstraScene) syncButtons() {
	s.playbackBar.Sync()
	s.sourceButton.SetActive(s.mode == editSource)
	s.targetButton.SetActive(s.mode == editTarget)
	if s.theme != nil && s.theme.Palette.IsDark() {
		s.themeButton.SetText("浅色")
	} else {
		s.themeButton.SetText("深色")
	}
	s.zoomButton.
		SetText(fmt.Sprintf("缩放 %d%%", int(math.Round(float64(s.camera.ZoomValue())*100)))).
		SetActive(!s.camera.IsDefault())
}

func (s *DijkstraScene) toggleTheme() {
	if s.theme != nil {
		s.theme.TogglePalette()
	}
}

func newToolbarButton(text string) *component.Button {
	return component.NewButton(text).
		SetVariant(component.ButtonSecondary).
		SetCompact(true)
}

func (s *DijkstraScene) reset() {
	s.player.Reset()
	s.replayTo(0)
	s.playbackBar.Sync()
}

func (s *DijkstraScene) setEditMode(mode editMode) {
	s.mode = mode
}

func (s *DijkstraScene) validNode(index int) bool {
	return index >= 0 && index < len(s.graph.Nodes)
}

func (s *DijkstraScene) editNode(index int) {
	if !s.validNode(index) {
		return
	}

	switch s.mode {
	case editSource:
		if index == s.source || index == s.target {
			return
		}
		s.source = index
	case editTarget:
		if index == s.source || index == s.target {
			return
		}
		s.target = index
	default:
		return
	}

	s.rebuildGraph()
}

func (s *DijkstraScene) rebuildGraph() {
	speed := s.player.Speed()
	s.player = playback.NewPlayer(
		DijkstraSteps(s.graph, s.source, s.target),
		baseStepInterval,
	)
	s.player.SetSpeed(s.now, speed)
	s.playbackBar.SetPlayer(s.player)
	s.reset()
}

func (s *DijkstraScene) handleCanvasInput(gtx layout.Context) {
	s.camera.Update(gtx, s.handleCameraEvent)
}

func (s *DijkstraScene) handleCameraEvent(event canvas.CameraEvent) {
	switch event.Kind {
	case canvas.CameraHover:
		s.hovered = s.hitTestNode(event.Position)
	case canvas.CameraLeave:
		s.hovered = noNode
	case canvas.CameraClick:
		s.editNode(s.hitTestNode(event.Position))
	}
}

func (s *DijkstraScene) handlePointerEvent(pe pointer.Event) {
	for _, event := range s.camera.HandleEvent(pe) {
		s.handleCameraEvent(event)
	}
}

func (s *DijkstraScene) hitTestNode(pos f32.Point) int {
	if !s.viewportValid {
		return noNode
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTest(world)
}

func (s *DijkstraScene) applyStep(step Step, now time.Time) {
	s.state.apply(step)
	s.pulse = nil
	if step.Kind == Done {
		return
	}

	node := step.Node
	if step.Kind == Relax || step.Kind == Path {
		node = step.To
	}
	if !s.validNode(node) {
		return
	}
	s.pulse = &pulseAnimation{
		start:    now,
		duration: anim.DurationAtSpeed(basePulseDuration, s.player.Speed()),
		node:     node,
	}
}

func (s *DijkstraScene) stats() graphStats {
	return countGraphState(s.state)
}

func (s *DijkstraScene) statsLabels() []string {
	stats := s.stats()
	return []string{
		fmt.Sprintf("已确定 %d", stats.Settled),
		fmt.Sprintf("边界 %d", stats.Frontier),
		fmt.Sprintf("更新 %d", stats.Updates),
	}
}

func (s *DijkstraScene) statsText() string {
	return strings.Join(s.statsLabels(), " · ")
}

func (s *DijkstraScene) labelAt(index int) string {
	if !s.validNode(index) {
		return "?"
	}
	return s.graph.Nodes[index].Label
}

func (s *DijkstraScene) statusText() string {
	if s.player.Done() {
		if s.validNode(s.target) && s.state.pathNodes[s.target] {
			return fmt.Sprintf(
				"最短路完成：%s → %s = %d",
				s.labelAt(s.source),
				s.labelAt(s.target),
				s.state.dist[s.target],
			)
		}
		return "目标不可达"
	}

	speed := speedText(s.player.Speed())
	if !s.state.hasLast {
		return fmt.Sprintf(
			"共 %d 步 · 速度 %s，点击「播放」或「单步」开始",
			s.player.Total(),
			speed,
		)
	}

	last := s.state.last
	var text string
	switch last.Kind {
	case Visit:
		text = fmt.Sprintf(
			"确定 %s 最短距离 = %d",
			s.labelAt(last.Node),
			last.NewDist,
		)
	case Relax:
		from, to := s.labelAt(last.From), s.labelAt(last.To)
		if last.Updated {
			if last.OldDist == noDistance {
				text = fmt.Sprintf(
					"松弛 %s → %s (权重 %d)：暂定 %d",
					from,
					to,
					last.Weight,
					last.NewDist,
				)
			} else {
				text = fmt.Sprintf(
					"松弛 %s → %s (权重 %d)：%d → %d",
					from,
					to,
					last.Weight,
					last.OldDist,
					last.NewDist,
				)
			}
		} else {
			text = fmt.Sprintf(
				"检查 %s → %s (权重 %d)：保持 %d",
				from,
				to,
				last.Weight,
				last.NewDist,
			)
		}
	case Path:
		if last.From == noNode {
			text = fmt.Sprintf("回溯路径 %s", s.labelAt(last.To))
		} else {
			text = fmt.Sprintf(
				"回溯路径 %s → %s",
				s.labelAt(last.From),
				s.labelAt(last.To),
			)
		}
	case Done:
		if s.validNode(s.target) && s.state.pathNodes[s.target] {
			return fmt.Sprintf(
				"最短路完成：%s → %s = %d",
				s.labelAt(s.source),
				s.labelAt(s.target),
				s.state.dist[s.target],
			)
		}
		return "目标不可达"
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

func (s *DijkstraScene) inspectText() string {
	text := "编辑：" + s.mode.hint()
	if !s.validNode(s.hovered) {
		return text + " · 悬停节点查看距离 · 滚轮缩放 · 拖动平移"
	}

	dist := "∞"
	if d := s.distanceAt(s.hovered); d >= 0 {
		dist = strconv.Itoa(d)
	}
	return fmt.Sprintf(
		"%s · 悬停 %s %s · 暂定距离 %s · %s",
		text,
		s.labelAt(s.hovered),
		s.nodeStateText(s.hovered),
		dist,
		s.nodeActionHint(s.hovered),
	)
}

func (s *DijkstraScene) distanceAt(index int) int {
	if !validGraphIndex(index, len(s.state.dist)) {
		return noDistance
	}
	if index == s.source && s.state.dist[index] == noDistance {
		return 0
	}
	return s.state.dist[index]
}

func (s *DijkstraScene) nodeStateText(index int) string {
	switch {
	case index == s.source:
		return "起点"
	case index == s.target:
		return "终点"
	case validGraphIndex(index, len(s.state.pathNodes)) && s.state.pathNodes[index]:
		return "路径"
	case validGraphIndex(index, len(s.state.settled)) && s.state.settled[index]:
		return "已确定"
	case validGraphIndex(index, len(s.state.frontier)) && s.state.frontier[index]:
		return "边界"
	default:
		return "未访问"
	}
}

func (s *DijkstraScene) nodeActionHint(index int) string {
	switch s.mode {
	case editSource:
		switch {
		case index == s.source:
			return "当前起点"
		case index == s.target:
			return "终点不可设为起点"
		default:
			return "点击设为起点"
		}
	case editTarget:
		switch {
		case index == s.target:
			return "当前终点"
		case index == s.source:
			return "起点不可设为终点"
		default:
			return "点击设为终点"
		}
	default:
		return ""
	}
}

func graphLegendItems(pal graphPalette) []primitive.LegendItem {
	return []primitive.LegendItem{
		{Color: pal.start, Label: "起点"},
		{Color: pal.end, Label: "终点"},
		{Color: pal.settled, Label: "已确定"},
		{Color: pal.frontier, Label: "边界"},
		{Color: pal.path, Label: "路径"},
		{Color: pal.node, Label: "未访问"},
	}
}

func (s *DijkstraScene) view() graphView {
	return graphView{
		graph:   s.graph,
		state:   s.state,
		source:  s.source,
		target:  s.target,
		hovered: s.hovered,
		pulse:   s.pulse,
	}
}

// Element 构建 UI Tree。
func (s *DijkstraScene) Element(th *style.Theme) layout.Widget {
	return modifier.Padding(
		24,
		func(gtx layout.Context) layout.Dimensions {
			s.theme = th
			s.syncButtons()
			pal := graphPaletteFor(th)

			editModes := container.Row(
				container.Options{
					Spacing:   th.Spacing.Small,
					Alignment: layout.Middle,
				},
				s.sourceButton.Element(th),
				s.targetButton.Element(th),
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
						container.Expand(primitive.H3(th, "图最短路 · Dijkstra")),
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
									"%d 节点 · %d 边 · 步骤 %d/%d",
									len(s.graph.Nodes),
									len(s.graph.Edges),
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
				layout.Rigid(primitive.Legend(th, graphLegendItems(pal))),
				layout.Rigid(container.VerticalSpace(8)),
				layout.Flexed(
					1,
					func(gtx layout.Context) layout.Dimensions {
						size := gtx.Constraints.Max
						s.viewport, s.viewportValid = fitGraphViewport(gtx, s.graph.Nodes)
						if size.X > 0 && size.Y > 0 {
							bounds := image.Rectangle{Max: size}
							s.camera.SetBounds(bounds, bounds)
							defer clip.Rect{Max: size}.Push(gtx.Ops).Pop()
							event.Op(gtx.Ops, s.camera.Tag())
						}
						return drawGraph(gtx, th, pal, s.view(), s.camera.Camera)
					},
				),
			)
		},
	)
}

func (s *DijkstraScene) Name() string {
	return "dijkstra"
}
