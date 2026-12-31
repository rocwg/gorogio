package main

import (
	"fmt"
	"strconv"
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
	s := &DijkstraScene{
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

	s.sourceButton = component.NewToolbarButton("起点").OnClick(func() {
		s.setEditMode(editSource)
	})
	s.targetButton = component.NewToolbarButton("终点").OnClick(func() {
		s.setEditMode(editTarget)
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
func (s *DijkstraScene) Update(gtx layout.Context) {
	scene.Update(gtx, &s.now, s.player, s.playbackBar, scene.FrameHooks[Step]{
		Sync: s.syncButtons,
		UpdateControls: func(gtx layout.Context) {
			s.sourceButton.Update(gtx)
			s.targetButton.Update(gtx)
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

func (s *DijkstraScene) manualStep() {
	scene.ManualStep(s.player, s.applyStep, s.playbackBar)
}

func (s *DijkstraScene) stepBack() {
	scene.StepBack(s.player, s.replayTo, s.playbackBar)
}

func (s *DijkstraScene) seek(cursor int) {
	scene.Seek(s.player, cursor, s.replayTo, s.playbackBar)
}

func (s *DijkstraScene) replayTo(cursor int) {
	s.state = replayDijkstra(s.graph, s.player.Steps(), cursor)
	s.pulse = nil
}

func (s *DijkstraScene) syncButtons() {
	s.playbackBar.Sync()
	s.sourceButton.SetActive(s.mode == editSource)
	s.targetButton.SetActive(s.mode == editTarget)
	scene.SyncChrome(s.theme, &s.camera, s.themeButton, s.zoomButton)
}

func (s *DijkstraScene) toggleTheme() {
	scene.ToggleTheme(s.theme)
}

func (s *DijkstraScene) reset() {
	scene.Reset(s.player, s.replayTo, s.playbackBar)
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
	s.player = scene.RebuildPlayer(
		s.player,
		DijkstraSteps(s.graph, s.source, s.target),
		baseStepInterval,
		s.now,
		s.playbackBar,
	)
	s.reset()
}

func (s *DijkstraScene) canvasInput() scene.CanvasInput {
	return scene.CanvasInput{
		Camera:   &s.camera,
		Hovered:  &s.hovered,
		NoTarget: noNode,
		HitTest:  s.hitTestNode,
		OnClick:  s.editNode,
	}
}

func (s *DijkstraScene) handleCanvasInput(gtx layout.Context) {
	s.canvasInput().Update(gtx)
}

func (s *DijkstraScene) handlePointerEvent(pe pointer.Event) {
	s.canvasInput().HandlePointer(pe)
}

func (s *DijkstraScene) hitTestNode(pos f32.Point) int {
	if !s.viewportValid {
		return noNode
	}
	world := s.camera.ScreenToWorld(pos)
	return s.viewport.HitTest(world)
}

func (s *DijkstraScene) applyStep(step Step) {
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
		start:    s.now,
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

	speed := playback.SpeedText(s.player.Speed())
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
	return func(gtx layout.Context) layout.Dimensions {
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

		return scene.Page{
			Title:       "图最短路 · Dijkstra",
			Stats:       s.statsLabels(),
			Transport:   s.playbackBar.TransportElement(th),
			Speed:       s.playbackBar.SpeedElement(th),
			Actions:     editModes,
			Timeline:    s.playbackBar.TimelineElement(th),
			Meta:        fmt.Sprintf("%d 节点 · %d 边 · 步骤 %d/%d", len(s.graph.Nodes), len(s.graph.Edges), s.player.Cursor(), s.player.Total()),
			ZoomButton:  s.zoomButton.Element(th),
			ThemeButton: s.themeButton.Element(th),
			Status:      s.statusText(),
			Inspect:     s.inspectText(),
			Legend:      primitive.Legend(th, graphLegendItems(pal)),
			Canvas: func(gtx layout.Context) layout.Dimensions {
				return scene.CanvasArea(
					gtx,
					&s.camera,
					func(gtx layout.Context) {
						s.viewport, s.viewportValid = fitGraphViewport(gtx, s.graph.Nodes)
					},
					func(gtx layout.Context) layout.Dimensions {
						return drawGraph(gtx, th, pal, s.view(), s.camera.Camera)
					},
				)
			},
		}.Layout(gtx, th)
	}
}

func (s *DijkstraScene) Name() string {
	return "dijkstra"
}
