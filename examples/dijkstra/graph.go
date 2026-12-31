package main

import (
	"image"
	"image/color"
	"math"
	"strconv"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"

	"github.com/rocwg/gorogio/anim"
	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/draw"
	"github.com/rocwg/gorogio/style"
)

const (
	noNode     = -1
	noEdge     = -1
	noDistance = -1

	graphMarginDp          = unit.Dp(44)
	graphNodeRadiusDp      = unit.Dp(20)
	graphEdgeWidthDp       = unit.Dp(2)
	graphActiveEdgeWidthDp = unit.Dp(4)
	graphPathEdgeWidthDp   = unit.Dp(4)
	graphRingGapDp         = unit.Dp(3)
	graphRingWidthDp       = unit.Dp(2)
	graphPulseWidthDp      = unit.Dp(3)
	graphPulseSpreadDp     = unit.Dp(10)
	graphNodeLabelSize     = unit.Sp(13)
	graphEdgeLabelSize     = unit.Sp(10)
	graphEdgeLabelPadXDp   = unit.Dp(4)
	graphEdgeLabelPadYDp   = unit.Dp(1)
)

type graphNode struct {
	Label string
	Pos   f32.Point
}

type graphEdge struct {
	From   int
	To     int
	Weight int
}

type weightedGraph struct {
	Nodes []graphNode
	Edges []graphEdge
}

// defaultGraph 返回内置的加权无向图，A 为默认起点，H 为默认终点。
func defaultGraph() weightedGraph {
	return weightedGraph{
		Nodes: []graphNode{
			{Label: "A", Pos: f32.Pt(80, 190)},
			{Label: "B", Pos: f32.Pt(235, 75)},
			{Label: "C", Pos: f32.Pt(255, 205)},
			{Label: "D", Pos: f32.Pt(230, 315)},
			{Label: "E", Pos: f32.Pt(430, 80)},
			{Label: "F", Pos: f32.Pt(445, 195)},
			{Label: "G", Pos: f32.Pt(420, 315)},
			{Label: "H", Pos: f32.Pt(600, 190)},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 4},
			{From: 0, To: 2, Weight: 2},
			{From: 0, To: 3, Weight: 8},
			{From: 1, To: 2, Weight: 1},
			{From: 1, To: 4, Weight: 5},
			{From: 2, To: 3, Weight: 2},
			{From: 2, To: 5, Weight: 7},
			{From: 3, To: 6, Weight: 3},
			{From: 4, To: 5, Weight: 2},
			{From: 4, To: 7, Weight: 7},
			{From: 5, To: 6, Weight: 1},
			{From: 5, To: 7, Weight: 4},
			{From: 6, To: 7, Weight: 6},
		},
	}
}

var (
	graphNodeColor       = color.NRGBA{R: 0x60, G: 0x7D, B: 0x8B, A: 0xFF}
	graphNodeLabelColor  = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	graphEdgeColor       = color.NRGBA{R: 0x90, G: 0xA4, B: 0xAE, A: 0xFF}
	graphActiveEdgeColor = color.NRGBA{R: 0xFB, G: 0x8C, B: 0x00, A: 0xFF}
	graphEdgeLabelBg     = color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	graphEdgeLabelText   = color.NRGBA{R: 0x45, G: 0x5A, B: 0x64, A: 0xFF}
	graphStartColor      = color.NRGBA{R: 0x00, G: 0x89, B: 0x7B, A: 0xFF}
	graphEndColor        = color.NRGBA{R: 0xE5, G: 0x39, B: 0x35, A: 0xFF}
	graphSettledColor    = color.NRGBA{R: 0x1E, G: 0x88, B: 0xE5, A: 0xFF}
	graphFrontierColor   = color.NRGBA{R: 0xEF, G: 0x6C, B: 0x00, A: 0xFF}
	graphPathColor       = color.NRGBA{R: 0x43, G: 0xA0, B: 0x47, A: 0xFF}
	graphHoverColor      = color.NRGBA{R: 0x0D, G: 0x47, B: 0xA1, A: 0xFF}
	graphPulseColor      = color.NRGBA{R: 0xFF, G: 0x70, B: 0x43, A: 0xFF}
)

type graphPalette struct {
	node          color.NRGBA
	nodeLabel     color.NRGBA
	edge          color.NRGBA
	edgeActive    color.NRGBA
	edgeLabelBg   color.NRGBA
	edgeLabelText color.NRGBA
	start         color.NRGBA
	end           color.NRGBA
	settled       color.NRGBA
	frontier      color.NRGBA
	path          color.NRGBA
	hover         color.NRGBA
	pulse         color.NRGBA
}

var (
	lightGraphPalette = graphPalette{
		node:          graphNodeColor,
		nodeLabel:     graphNodeLabelColor,
		edge:          graphEdgeColor,
		edgeActive:    graphActiveEdgeColor,
		edgeLabelBg:   graphEdgeLabelBg,
		edgeLabelText: graphEdgeLabelText,
		start:         graphStartColor,
		end:           graphEndColor,
		settled:       graphSettledColor,
		frontier:      graphFrontierColor,
		path:          graphPathColor,
		hover:         graphHoverColor,
		pulse:         graphPulseColor,
	}
	darkGraphPalette = graphPalette{
		node:          color.NRGBA{R: 0x64, G: 0x74, B: 0x8B, A: 0xFF},
		nodeLabel:     color.NRGBA{R: 0xF8, G: 0xFA, B: 0xFC, A: 0xFF},
		edge:          color.NRGBA{R: 0x54, G: 0x6E, B: 0x7A, A: 0xFF},
		edgeActive:    color.NRGBA{R: 0xFF, G: 0xB7, B: 0x4D, A: 0xFF},
		edgeLabelBg:   color.NRGBA{R: 0x1E, G: 0x26, B: 0x33, A: 0xFF},
		edgeLabelText: color.NRGBA{R: 0xCF, G: 0xD8, B: 0xDC, A: 0xFF},
		start:         color.NRGBA{R: 0x26, G: 0xA6, B: 0x9A, A: 0xFF},
		end:           color.NRGBA{R: 0xEF, G: 0x53, B: 0x50, A: 0xFF},
		settled:       color.NRGBA{R: 0x42, G: 0xA5, B: 0xF5, A: 0xFF},
		frontier:      color.NRGBA{R: 0xFF, G: 0xA7, B: 0x26, A: 0xFF},
		path:          color.NRGBA{R: 0x66, G: 0xBB, B: 0x6A, A: 0xFF},
		hover:         color.NRGBA{R: 0x90, G: 0xCA, B: 0xF9, A: 0xFF},
		pulse:         color.NRGBA{R: 0xFF, G: 0x8A, B: 0x65, A: 0xFF},
	}
)

func graphPaletteFor(th *style.Theme) graphPalette {
	if th.Palette.IsDark() {
		return darkGraphPalette
	}
	return lightGraphPalette
}

type graphViewport struct {
	Nodes  []f32.Point
	Radius float32
}

func (vp graphViewport) valid() bool {
	return len(vp.Nodes) > 0 && vp.Radius > 0
}

func (vp graphViewport) validNode(index int) bool {
	return vp.valid() && index >= 0 && index < len(vp.Nodes)
}

func (vp graphViewport) HitTest(p f32.Point) int {
	if !vp.valid() {
		return noNode
	}
	best := noNode
	bestDist := vp.Radius * vp.Radius
	for i, center := range vp.Nodes {
		dx := p.X - center.X
		dy := p.Y - center.Y
		d2 := dx*dx + dy*dy
		if d2 > bestDist {
			continue
		}
		if best == noNode || d2 < bestDist {
			best = i
			bestDist = d2
		}
	}
	return best
}

func fitGraphViewport(gtx layout.Context, nodes []graphNode) (graphViewport, bool) {
	if len(nodes) == 0 {
		return graphViewport{}, false
	}
	size := gtx.Constraints.Max
	if size.X <= 0 || size.Y <= 0 {
		return graphViewport{}, false
	}

	margin := float32(gtx.Dp(graphMarginDp))
	radius := float32(gtx.Dp(graphNodeRadiusDp))
	if radius <= 0 || margin < radius {
		return graphViewport{}, false
	}
	availW := float32(size.X) - 2*margin
	availH := float32(size.Y) - 2*margin
	if availW <= 0 || availH <= 0 {
		return graphViewport{}, false
	}

	minX, maxX := nodes[0].Pos.X, nodes[0].Pos.X
	minY, maxY := nodes[0].Pos.Y, nodes[0].Pos.Y
	for _, node := range nodes[1:] {
		minX = min(minX, node.Pos.X)
		maxX = max(maxX, node.Pos.X)
		minY = min(minY, node.Pos.Y)
		maxY = max(maxY, node.Pos.Y)
	}
	spanX := maxX - minX
	spanY := maxY - minY

	var scale float32
	switch {
	case spanX > 0 && spanY > 0:
		scale = min(availW/spanX, availH/spanY)
	case spanX > 0:
		scale = availW / spanX
	case spanY > 0:
		scale = availH / spanY
	default:
		scale = 1
	}
	if scale <= 0 {
		return graphViewport{}, false
	}

	width := spanX * scale
	height := spanY * scale
	offsetX := (float32(size.X)-width)/2 - minX*scale
	offsetY := (float32(size.Y)-height)/2 - minY*scale

	centers := make([]f32.Point, len(nodes))
	for i, node := range nodes {
		centers[i] = f32.Pt(
			node.Pos.X*scale+offsetX,
			node.Pos.Y*scale+offsetY,
		)
	}
	return graphViewport{Nodes: centers, Radius: radius}, true
}

type graphView struct {
	graph   weightedGraph
	state   graphState
	source  int
	target  int
	hovered int
	pulse   *pulseAnimation
}

func nodeColorAt(index int, view graphView, pal graphPalette) color.NRGBA {
	switch {
	case index == view.source:
		return pal.start
	case index == view.target:
		return pal.end
	case validGraphIndex(index, len(view.state.pathNodes)) && view.state.pathNodes[index]:
		return pal.path
	case validGraphIndex(index, len(view.state.settled)) && view.state.settled[index]:
		return pal.settled
	case validGraphIndex(index, len(view.state.frontier)) && view.state.frontier[index]:
		return pal.frontier
	default:
		return pal.node
	}
}

func edgeStyle(
	index int,
	view graphView,
	pal graphPalette,
	gtx layout.Context,
) (color.NRGBA, float32) {
	if validGraphIndex(index, len(view.state.pathEdges)) && view.state.pathEdges[index] {
		return pal.path, float32(gtx.Dp(graphPathEdgeWidthDp))
	}
	if view.state.hasLast &&
		view.state.last.Kind == Relax &&
		view.state.last.Edge == index {
		return pal.edgeActive, float32(gtx.Dp(graphActiveEdgeWidthDp))
	}
	return pal.edge, float32(gtx.Dp(graphEdgeWidthDp))
}

func drawGraph(
	gtx layout.Context,
	th *style.Theme,
	pal graphPalette,
	view graphView,
	cam canvas.Camera,
) layout.Dimensions {
	size := gtx.Constraints.Max
	vp, ok := fitGraphViewport(gtx, view.graph.Nodes)
	if !ok {
		return layout.Dimensions{Size: size}
	}
	defer op.Affine(cam.Affine()).Push(gtx.Ops).Pop()

	for i, edge := range view.graph.Edges {
		if !validGraphEdge(view.graph, edge) {
			continue
		}
		from := vp.Nodes[edge.From]
		to := vp.Nodes[edge.To]
		col, width := edgeStyle(i, view, pal, gtx)
		draw.StrokeLine(gtx.Ops, from, to, width, col)
	}

	padX := gtx.Dp(graphEdgeLabelPadXDp)
	padY := gtx.Dp(graphEdgeLabelPadYDp)
	for _, edge := range view.graph.Edges {
		if !validGraphEdge(view.graph, edge) {
			continue
		}
		mid := vp.Nodes[edge.From].Add(vp.Nodes[edge.To]).Mul(0.5)
		drawBadgeLabel(
			gtx,
			th,
			mid,
			strconv.Itoa(edge.Weight),
			graphEdgeLabelSize,
			pal.edgeLabelBg,
			pal.edgeLabelText,
			padX,
			padY,
		)
	}

	for i, center := range vp.Nodes {
		draw.FillCircle(gtx.Ops, center, vp.Radius, nodeColorAt(i, view, pal))
		drawCenteredLabel(
			gtx,
			th,
			center,
			view.graph.Nodes[i].Label,
			graphNodeLabelSize,
			pal.nodeLabel,
		)
	}

	ringGap := float32(gtx.Dp(graphRingGapDp))
	ringWidth := float32(gtx.Dp(graphRingWidthDp))
	if vp.validNode(view.state.active) {
		draw.StrokeCircle(
			gtx.Ops,
			vp.Nodes[view.state.active],
			vp.Radius+ringGap,
			ringWidth,
			pal.pulse,
		)
	}
	if vp.validNode(view.hovered) {
		draw.StrokeCircle(
			gtx.Ops,
			vp.Nodes[view.hovered],
			vp.Radius+ringGap,
			ringWidth,
			pal.hover,
		)
	}

	if view.pulse != nil && vp.validNode(view.pulse.node) {
		raw := anim.Progress(gtx.Now, view.pulse.start, view.pulse.duration)
		if raw < 1 {
			t := anim.EaseInOutCubic(raw)
			radius := vp.Radius + ringGap + float32(gtx.Dp(graphPulseSpreadDp))*float32(t)
			width := float32(gtx.Dp(graphPulseWidthDp)) * float32(1-t)
			if width >= 0.5 {
				draw.StrokeCircle(
					gtx.Ops,
					vp.Nodes[view.pulse.node],
					radius,
					width,
					pal.pulse,
				)
			}
		}
	}

	return layout.Dimensions{Size: size}
}

func drawCenteredLabel(
	gtx layout.Context,
	th *style.Theme,
	center f32.Point,
	text string,
	size unit.Sp,
	col color.NRGBA,
) {
	label := material.Label(th.Material, size, text)
	label.Color = col
	label.MaxLines = 1

	measureGtx := gtx
	measureGtx.Constraints = layout.Constraints{
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}
	macro := op.Record(gtx.Ops)
	dims := label.Layout(measureGtx)
	call := macro.Stop()

	x := int(math.Round(float64(center.X))) - dims.Size.X/2
	y := int(math.Round(float64(center.Y))) - dims.Size.Y/2
	defer op.Offset(image.Pt(x, y)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}

func drawBadgeLabel(
	gtx layout.Context,
	th *style.Theme,
	center f32.Point,
	text string,
	size unit.Sp,
	background, foreground color.NRGBA,
	padX, padY int,
) {
	label := material.Label(th.Material, size, text)
	label.Color = foreground
	label.MaxLines = 1

	measureGtx := gtx
	measureGtx.Constraints = layout.Constraints{
		Max: image.Pt(gtx.Constraints.Max.X, gtx.Constraints.Max.Y),
	}
	macro := op.Record(gtx.Ops)
	dims := label.Layout(measureGtx)
	call := macro.Stop()

	width := dims.Size.X + 2*padX
	height := dims.Size.Y + 2*padY
	if width <= 0 || height <= 0 {
		return
	}
	x := int(math.Round(float64(center.X))) - width/2
	y := int(math.Round(float64(center.Y))) - height/2
	rect := image.Rect(x, y, x+width, y+height)
	radius := max(1, height/2)
	defer clip.UniformRRect(rect, radius).Push(gtx.Ops).Pop()
	paint.Fill(gtx.Ops, background)
	defer op.Offset(image.Pt(x+padX, y+padY)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
}
