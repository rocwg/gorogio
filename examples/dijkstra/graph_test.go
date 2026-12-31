package main

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/style"
)

func TestDefaultGraphData(t *testing.T) {
	g := defaultGraph()
	if len(g.Nodes) != 8 || len(g.Edges) != 13 {
		t.Fatalf("graph = %d nodes / %d edges, want 8/13", len(g.Nodes), len(g.Edges))
	}
	seenLabels := map[string]bool{}
	for i, node := range g.Nodes {
		if node.Label == "" || seenLabels[node.Label] {
			t.Fatalf("node %d has empty or duplicate label %q", i, node.Label)
		}
		seenLabels[node.Label] = true
	}
	for i, edge := range g.Edges {
		if !validGraphEdge(g, edge) {
			t.Fatalf("edge %d invalid: %+v", i, edge)
		}
		if edge.Weight <= 0 {
			t.Fatalf("edge %d weight = %d, want positive", i, edge.Weight)
		}
	}
}

func TestFitGraphViewportCenteredAndScaled(t *testing.T) {
	g := defaultGraph()
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	vp, ok := fitGraphViewport(gtx, g.Nodes)
	if !ok {
		t.Fatal("viewport should be valid")
	}
	if len(vp.Nodes) != len(g.Nodes) || vp.Radius <= 0 {
		t.Fatalf("viewport = %+v", vp)
	}

	minX, maxX := vp.Nodes[0].X, vp.Nodes[0].X
	minY, maxY := vp.Nodes[0].Y, vp.Nodes[0].Y
	for _, center := range vp.Nodes[1:] {
		minX = min(minX, center.X)
		maxX = max(maxX, center.X)
		minY = min(minY, center.Y)
		maxY = max(maxY, center.Y)
	}
	if mathAbs((minX+maxX)-800) > 0.01 || mathAbs((minY+maxY)-600) > 0.01 {
		t.Fatalf("centers not centered: x=[%v,%v] y=[%v,%v]", minX, maxX, minY, maxY)
	}
	if minX <= 0 || maxX >= 800 || minY <= 0 || maxY >= 600 {
		t.Fatalf("centers outside canvas: x=[%v,%v] y=[%v,%v]", minX, maxX, minY, maxY)
	}

	if _, ok := fitGraphViewport(layout.Context{}, g.Nodes); ok {
		t.Fatal("zero size viewport should be invalid")
	}
	gtx.Constraints = layout.Exact(image.Pt(50, 50))
	if _, ok := fitGraphViewport(gtx, g.Nodes); ok {
		t.Fatal("tiny canvas should be invalid")
	}
	if _, ok := fitGraphViewport(gtx, nil); ok {
		t.Fatal("empty graph should be invalid")
	}

	scaledGtx := layout.Context{
		Constraints: layout.Exact(image.Pt(1600, 1200)),
		Metric:      unit.Metric{PxPerDp: 2, PxPerSp: 2},
		Ops:         new(op.Ops),
	}
	scaled, ok := fitGraphViewport(scaledGtx, g.Nodes)
	if !ok || scaled.Radius <= vp.Radius {
		t.Fatalf("scaled viewport = %+v, want larger radius than %v", scaled, vp.Radius)
	}

	single, ok := fitGraphViewport(gtx, []graphNode{{Label: "A", Pos: f32.Pt(10, 20)}})
	if ok {
		t.Fatalf("tiny canvas single node should be invalid, got %+v", single)
	}
	singleGtx := layout.Context{
		Constraints: layout.Exact(image.Pt(200, 200)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	single, ok = fitGraphViewport(singleGtx, []graphNode{{Label: "A", Pos: f32.Pt(10, 20)}})
	if !ok || single.Nodes[0] != (f32.Point{X: 100, Y: 100}) {
		t.Fatalf("single node viewport = %+v, want center (100,100)", single)
	}
}

func TestGraphViewportHitTest(t *testing.T) {
	g := defaultGraph()
	for _, tc := range []struct {
		size  image.Point
		scale float32
	}{
		{size: image.Pt(800, 600), scale: 1},
		{size: image.Pt(1200, 900), scale: 2},
		{size: image.Pt(560, 320), scale: 1},
	} {
		gtx := layout.Context{
			Constraints: layout.Exact(tc.size),
			Metric:      unit.Metric{PxPerDp: tc.scale, PxPerSp: tc.scale},
			Ops:         new(op.Ops),
		}
		vp, ok := fitGraphViewport(gtx, g.Nodes)
		if !ok {
			t.Fatalf("size %v scale %v: viewport invalid", tc.size, tc.scale)
		}
		for i, center := range vp.Nodes {
			if got := vp.HitTest(center); got != i {
				t.Fatalf("size %v scale %v: hit center of %d = %d", tc.size, tc.scale, i, got)
			}
			edge := center.Add(f32.Pt(vp.Radius+2, 0))
			if got := vp.HitTest(edge); got == i {
				t.Fatalf("size %v scale %v: hit outside radius of %d", tc.size, tc.scale, i)
			}
		}
		if got := vp.HitTest(f32.Pt(0, 0)); got != noNode {
			t.Fatalf("size %v scale %v: hit outside canvas = %d, want noNode", tc.size, tc.scale, got)
		}
	}

	overlap := graphViewport{
		Nodes:  []f32.Point{f32.Pt(0, 0), f32.Pt(8, 0)},
		Radius: 10,
	}
	if got := overlap.HitTest(f32.Pt(7, 0)); got != 1 {
		t.Fatalf("overlap nearest hit = %d, want 1", got)
	}
	if got := (graphViewport{}).HitTest(f32.Pt(0, 0)); got != noNode {
		t.Fatalf("invalid viewport hit = %d, want noNode", got)
	}
}

func TestNodeColorAtPriority(t *testing.T) {
	view := graphView{
		state:   newGraphState(7, 0),
		source:  0,
		target:  1,
		hovered: noNode,
	}
	view.state.settled[4] = true
	view.state.frontier[4] = true
	view.state.pathNodes[4] = true
	view.state.settled[3] = true
	view.state.frontier[3] = true
	view.state.frontier[2] = true
	view.state.frontier[5] = true
	view.state.pathNodes[5] = true

	cases := []struct {
		index int
		want  color.NRGBA
	}{
		{index: 0, want: graphStartColor},
		{index: 1, want: graphEndColor},
		{index: 4, want: graphPathColor},
		{index: 3, want: graphSettledColor},
		{index: 2, want: graphFrontierColor},
		{index: 6, want: graphNodeColor},
	}
	for _, tc := range cases {
		if got := nodeColorAt(tc.index, view, lightGraphPalette); got != tc.want {
			t.Fatalf("nodeColorAt(%d) = %v, want %v", tc.index, got, tc.want)
		}
	}
	if got := nodeColorAt(5, view, lightGraphPalette); got != graphPathColor {
		t.Fatalf("path/frontier overlap color = %v, want path", got)
	}
}

func TestGraphPaletteFollowsTheme(t *testing.T) {
	th := style.NewTheme()
	if got := graphPaletteFor(th); got != lightGraphPalette {
		t.Fatalf("light graph palette = %+v, want lightGraphPalette", got)
	}
	th.SetPalette(style.DarkPalette())
	if got := graphPaletteFor(th); got != darkGraphPalette {
		t.Fatalf("dark graph palette = %+v, want darkGraphPalette", got)
	}
	if darkGraphPalette == lightGraphPalette {
		t.Fatal("dark graph palette should differ from light palette")
	}
}

func TestGraphLegendItems(t *testing.T) {
	for _, tc := range []struct {
		name string
		pal  graphPalette
	}{
		{name: "light", pal: lightGraphPalette},
		{name: "dark", pal: darkGraphPalette},
	} {
		items := graphLegendItems(tc.pal)
		want := []struct {
			label string
			col   color.NRGBA
		}{
			{label: "起点", col: tc.pal.start},
			{label: "终点", col: tc.pal.end},
			{label: "已确定", col: tc.pal.settled},
			{label: "边界", col: tc.pal.frontier},
			{label: "路径", col: tc.pal.path},
			{label: "未访问", col: tc.pal.node},
		}
		if len(items) != len(want) {
			t.Fatalf("%s legend items = %d, want %d", tc.name, len(items), len(want))
		}
		for i, wantItem := range want {
			if items[i].Label != wantItem.label || items[i].Color != wantItem.col {
				t.Fatalf("%s legend[%d] = %q/%v, want %q/%v", tc.name, i, items[i].Label, items[i].Color, wantItem.label, wantItem.col)
			}
		}
	}
}

func TestDrawGraphRenders(t *testing.T) {
	g := defaultGraph()
	steps := DijkstraSteps(g, 0, len(g.Nodes)-1)
	state := replayDijkstra(g, steps, 16)
	for _, pal := range []struct {
		name string
		pal  graphPalette
	}{
		{name: "light", pal: lightGraphPalette},
		{name: "dark", pal: darkGraphPalette},
	} {
		for _, scale := range []float32{1, 2} {
			th := style.NewTheme()
			if pal.name == "dark" {
				th.SetPalette(style.DarkPalette())
			}
			gtx := layout.Context{
				Constraints: layout.Exact(image.Pt(int(800*scale), int(600*scale))),
				Metric:      unit.Metric{PxPerDp: scale, PxPerSp: scale},
				Now:         time.Unix(100, 0),
				Ops:         new(op.Ops),
			}
			view := graphView{
				graph:   g,
				state:   state,
				source:  0,
				target:  7,
				hovered: 1,
				pulse: &pulseAnimation{
					start:    time.Unix(100, 0),
					duration: basePulseDuration,
					node:     2,
				},
			}
			dims := drawGraph(gtx, th, pal.pal, view, canvas.NewCamera())
			if dims.Size != gtx.Constraints.Max {
				t.Fatalf("%s scale %v: dims = %v, want %v", pal.name, scale, dims.Size, gtx.Constraints.Max)
			}
		}
	}

	gtx := layout.Context{Ops: new(op.Ops)}
	if dims := drawGraph(gtx, style.NewTheme(), lightGraphPalette, graphView{graph: g}, canvas.NewCamera()); dims.Size != (image.Point{}) {
		t.Fatalf("empty constraints dims = %v, want zero", dims.Size)
	}
}

func TestEdgeStyle(t *testing.T) {
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(800, 600)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	view := graphView{
		state: newGraphState(3, 2),
	}
	view.state.pathEdges[0] = true
	view.state.hasLast = true
	view.state.last = Step{Kind: Relax, Edge: 1}
	if col, _ := edgeStyle(0, view, lightGraphPalette, gtx); col != lightGraphPalette.path {
		t.Fatalf("path edge color = %v, want path", col)
	}
	if col, _ := edgeStyle(1, view, lightGraphPalette, gtx); col != lightGraphPalette.edgeActive {
		t.Fatalf("active edge color = %v, want active", col)
	}
	if col, _ := edgeStyle(1, graphView{state: newGraphState(3, 2)}, lightGraphPalette, gtx); col != lightGraphPalette.edge {
		t.Fatalf("default edge color = %v, want edge", col)
	}
}

func mathAbs(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
