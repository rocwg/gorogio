package main

import (
	"slices"
	"testing"
)

func TestDefaultGraphDijkstraSteps(t *testing.T) {
	g := defaultGraph()
	originalNodes := append([]graphNode(nil), g.Nodes...)
	originalEdges := append([]graphEdge(nil), g.Edges...)
	steps := DijkstraSteps(g, 0, len(g.Nodes)-1)

	if !slices.Equal(g.Nodes, originalNodes) || !slices.Equal(g.Edges, originalEdges) {
		t.Fatal("DijkstraSteps mutated the graph")
	}
	if len(steps) != 27 {
		t.Fatalf("len(steps) = %d, want 27", len(steps))
	}
	if steps[len(steps)-1] != (Step{Kind: Done}) {
		t.Fatalf("steps must end with Done, got %+v", steps[len(steps)-1])
	}

	var pathNodes []int
	var pathEdges []int
	for _, step := range steps {
		if step.Kind != Path {
			continue
		}
		if len(pathNodes) == 0 && step.From != noNode {
			pathNodes = append(pathNodes, step.From)
		}
		if len(pathNodes) > 0 && pathNodes[len(pathNodes)-1] != step.From {
			t.Fatalf("path step from %d does not continue from %d", step.From, pathNodes[len(pathNodes)-1])
		}
		pathNodes = append(pathNodes, step.To)
		pathEdges = append(pathEdges, step.Edge)
	}
	wantPath := []int{0, 2, 3, 6, 5, 7}
	if !slices.Equal(pathNodes, wantPath) {
		t.Fatalf("shortest path nodes = %v, want %v", pathNodes, wantPath)
	}
	wantEdges := []int{1, 5, 7, 10, 11}
	if !slices.Equal(pathEdges, wantEdges) {
		t.Fatalf("shortest path edges = %v, want %v", pathEdges, wantEdges)
	}

	state := replayDijkstra(g, steps, len(steps))
	if state.dist[7] != 12 {
		t.Fatalf("target distance = %d, want 12", state.dist[7])
	}
	if got, want := countGraphState(state), (graphStats{Settled: 8, Updates: 11}); got != want {
		t.Fatalf("final stats = %+v, want %+v", got, want)
	}
	for _, node := range wantPath {
		if !state.pathNodes[node] {
			t.Fatalf("path node %s missing", g.Nodes[node].Label)
		}
	}
	for node, ok := range state.pathNodes {
		if ok && !slices.Contains(wantPath, node) {
			t.Fatalf("unexpected path node %d", node)
		}
	}
	for i, ok := range state.pathEdges {
		if ok != slices.Contains(wantEdges, i) {
			t.Fatalf("path edge %d = %v, want %v", i, ok, slices.Contains(wantEdges, i))
		}
	}
}

func TestDijkstraStepsSmallGraph(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A"},
			{Label: "B"},
			{Label: "C"},
			{Label: "D"},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 1},
			{From: 0, To: 2, Weight: 1},
			{From: 1, To: 2, Weight: 5},
			{From: 1, To: 3, Weight: 10},
			{From: 2, To: 3, Weight: 2},
		},
	}

	want := []Step{
		{Kind: Visit, Node: 0, NewDist: 0},
		{Kind: Relax, From: 0, To: 1, Edge: 0, Weight: 1, OldDist: -1, NewDist: 1, Updated: true},
		{Kind: Relax, From: 0, To: 2, Edge: 1, Weight: 1, OldDist: -1, NewDist: 1, Updated: true},
		{Kind: Visit, Node: 1, NewDist: 1},
		{Kind: Relax, From: 1, To: 2, Edge: 2, Weight: 5, OldDist: 1, NewDist: 1, Updated: false},
		{Kind: Relax, From: 1, To: 3, Edge: 3, Weight: 10, OldDist: -1, NewDist: 11, Updated: true},
		{Kind: Visit, Node: 2, NewDist: 1},
		{Kind: Relax, From: 2, To: 3, Edge: 4, Weight: 2, OldDist: 11, NewDist: 3, Updated: true},
		{Kind: Visit, Node: 3, NewDist: 3},
		{Kind: Path, From: 0, To: 2, Edge: 1},
		{Kind: Path, From: 2, To: 3, Edge: 4},
		{Kind: Done},
	}

	got := DijkstraSteps(g, 0, 3)
	if !slices.Equal(got, want) {
		t.Fatalf("steps =\n%v\nwant\n%v", got, want)
	}
}

func TestDijkstraStepsUnreachable(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A"},
			{Label: "B"},
			{Label: "C"},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 1},
		},
	}
	steps := DijkstraSteps(g, 0, 2)
	want := []Step{
		{Kind: Visit, Node: 0, NewDist: 0},
		{Kind: Relax, From: 0, To: 1, Edge: 0, Weight: 1, OldDist: -1, NewDist: 1, Updated: true},
		{Kind: Visit, Node: 1, NewDist: 1},
		{Kind: Done},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("steps = %v, want %v", steps, want)
	}
}

func TestDijkstraStepsSourceEqualsTarget(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A"},
			{Label: "B"},
		},
		Edges: []graphEdge{
			{From: 0, To: 1, Weight: 1},
		},
	}
	want := []Step{
		{Kind: Visit, Node: 0, NewDist: 0},
		{Kind: Path, From: noNode, To: 0, Edge: noEdge},
		{Kind: Done},
	}
	if got := DijkstraSteps(g, 0, 0); !slices.Equal(got, want) {
		t.Fatalf("steps = %v, want %v", got, want)
	}
}

func TestDijkstraStepsInvalidInputs(t *testing.T) {
	g := defaultGraph()
	cases := []struct {
		name           string
		graph          weightedGraph
		source, target int
	}{
		{name: "source out of range", graph: g, source: -1, target: 0},
		{name: "target out of range", graph: g, source: 0, target: len(g.Nodes)},
		{name: "empty graph", graph: weightedGraph{}, source: 0, target: 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DijkstraSteps(tc.graph, tc.source, tc.target); !slices.Equal(got, []Step{{Kind: Done}}) {
				t.Fatalf("steps = %v, want only Done", got)
			}
		})
	}
}

func TestDijkstraStepsIgnoresInvalidEdges(t *testing.T) {
	g := weightedGraph{
		Nodes: []graphNode{
			{Label: "A"},
			{Label: "B"},
		},
		Edges: []graphEdge{
			{From: 0, To: 0, Weight: 1},
			{From: 0, To: 9, Weight: 1},
			{From: -1, To: 1, Weight: 1},
			{From: 0, To: 1, Weight: 4},
		},
	}
	steps := DijkstraSteps(g, 0, 1)
	state := replayDijkstra(g, steps, len(steps))
	if state.dist[1] != 4 || !state.pathNodes[1] {
		t.Fatalf("state after invalid edges: dist=%v path=%v", state.dist, state.pathNodes)
	}
}
