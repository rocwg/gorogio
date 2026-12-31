package main

import (
	"slices"
	"testing"
)

func TestReplayMazeMatchesSequentialSteps(t *testing.T) {
	walls, start, end := defaultMaze()
	steps := BFSSteps(walls, start, end)

	for cursor := 0; cursor <= len(steps); cursor++ {
		got := replayMaze(walls, steps, cursor)

		want := mazeState{
			visited:  make([]bool, len(walls)),
			frontier: make([]bool, len(walls)),
			path:     make([]bool, len(walls)),
		}
		for _, step := range steps[:cursor] {
			want.last = step
			want.hasLast = true
			switch step.Kind {
			case Discover:
				want.frontier[step.Index] = true
			case Visit:
				want.frontier[step.Index] = false
				want.visited[step.Index] = true
			case Path:
				want.path[step.Index] = true
			}
		}

		if !slices.Equal(got.visited, want.visited) {
			t.Fatalf("cursor %d: visited mismatch", cursor)
		}
		if !slices.Equal(got.frontier, want.frontier) {
			t.Fatalf("cursor %d: frontier mismatch", cursor)
		}
		if !slices.Equal(got.path, want.path) {
			t.Fatalf("cursor %d: path mismatch", cursor)
		}
		if got.last != want.last || got.hasLast != want.hasLast {
			t.Fatalf("cursor %d: last=%+v hasLast=%v, want %+v %v", cursor, got.last, got.hasLast, want.last, want.hasLast)
		}

		if gotStats, wantStats := countMazeState(got), countMazeState(want); gotStats != wantStats {
			t.Fatalf("cursor %d: stats = %+v, want %+v", cursor, gotStats, wantStats)
		}
	}
}

func TestReplayMazeClampsCursor(t *testing.T) {
	walls := openWalls()
	steps := []Step{
		{Kind: Discover, Index: 0},
		{Kind: Visit, Index: 0},
		{Kind: Discover, Index: 1},
		{Kind: Done},
	}

	negative := replayMaze(walls, steps, -5)
	if negative.hasLast || negative.last != (Step{}) {
		t.Fatalf("negative cursor: last=%+v hasLast=%v", negative.last, negative.hasLast)
	}
	if got := countMazeState(negative); got != (mazeStats{}) {
		t.Fatalf("negative cursor stats = %+v, want zero", got)
	}

	large := replayMaze(walls, steps, len(steps)+10)
	if !large.hasLast || large.last != (Step{Kind: Done}) {
		t.Fatalf("large cursor: last=%+v hasLast=%v, want Done", large.last, large.hasLast)
	}
	if got, want := countMazeState(large), (mazeStats{Visited: 1, Frontier: 1}); got != want {
		t.Fatalf("large cursor stats = %+v, want %+v", got, want)
	}
}

func TestCountMazeState(t *testing.T) {
	state := mazeState{
		visited:  []bool{true, false, true},
		frontier: []bool{false, true, true},
		path:     []bool{true, false, false},
	}
	if got, want := countMazeState(state), (mazeStats{Visited: 2, Frontier: 2, Path: 1}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}
