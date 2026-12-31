package main

import (
	"reflect"
	"testing"
)

func TestReplayDijkstraMatchesSequentialSteps(t *testing.T) {
	g := defaultGraph()
	steps := DijkstraSteps(g, 0, len(g.Nodes)-1)

	for cursor := 0; cursor <= len(steps); cursor++ {
		got := replayDijkstra(g, steps, cursor)

		want := newGraphState(len(g.Nodes), len(g.Edges))
		for _, step := range steps[:cursor] {
			want.apply(step)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("cursor %d: replay state mismatch", cursor)
		}
		if gotStats, wantStats := countGraphState(got), countGraphState(want); gotStats != wantStats {
			t.Fatalf("cursor %d: stats = %+v, want %+v", cursor, gotStats, wantStats)
		}
	}
}

func TestReplayDijkstraClampsCursor(t *testing.T) {
	g := defaultGraph()
	steps := DijkstraSteps(g, 0, len(g.Nodes)-1)

	negative := replayDijkstra(g, steps, -5)
	if negative.hasLast || negative.last != (Step{}) {
		t.Fatalf("negative cursor: last=%+v hasLast=%v", negative.last, negative.hasLast)
	}
	if got := countGraphState(negative); got != (graphStats{}) {
		t.Fatalf("negative cursor stats = %+v, want zero", got)
	}
	if negative.active != noNode {
		t.Fatalf("negative cursor active = %d, want noNode", negative.active)
	}

	large := replayDijkstra(g, steps, len(steps)+10)
	full := replayDijkstra(g, steps, len(steps))
	if !reflect.DeepEqual(large, full) {
		t.Fatal("large cursor should clamp to total steps")
	}
	if !large.hasLast || large.last != (Step{Kind: Done}) {
		t.Fatalf("large cursor last = %+v (hasLast=%v), want Done", large.last, large.hasLast)
	}
	if large.active != noNode {
		t.Fatalf("large cursor active = %d, want noNode", large.active)
	}
}

func TestReplayDijkstraFinalState(t *testing.T) {
	g := defaultGraph()
	steps := DijkstraSteps(g, 0, 7)
	state := replayDijkstra(g, steps, len(steps))

	wantDist := []int{0, 3, 2, 4, 8, 8, 7, 12}
	if !reflect.DeepEqual(state.dist, wantDist) {
		t.Fatalf("dist = %v, want %v", state.dist, wantDist)
	}
	for node, settled := range state.settled {
		if !settled {
			t.Fatalf("node %d should be settled", node)
		}
	}
	for node, frontier := range state.frontier {
		if frontier {
			t.Fatalf("node %d should not remain frontier", node)
		}
	}
	if got, want := countGraphState(state), (graphStats{Settled: 8, Updates: 11}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}

func TestCountGraphState(t *testing.T) {
	state := newGraphState(3, 2)
	state.settled[0] = true
	state.settled[1] = true
	state.frontier[1] = true
	state.frontier[2] = true
	state.updates = 3
	if got, want := countGraphState(state), (graphStats{Settled: 2, Frontier: 2, Updates: 3}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}

func TestGraphStateApplyIgnoresInvalidIndexes(t *testing.T) {
	state := newGraphState(2, 1)
	state.apply(Step{Kind: Visit, Node: 9, NewDist: 1})
	state.apply(Step{Kind: Relax, From: -1, To: 5, Edge: -1, Updated: true})
	state.apply(Step{Kind: Path, From: -2, To: 7, Edge: 5})
	if state.updates != 0 || countGraphState(state) != (graphStats{}) {
		t.Fatalf("invalid steps changed state: %+v", countGraphState(state))
	}
}
