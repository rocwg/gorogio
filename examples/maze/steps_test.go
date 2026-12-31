package main

import (
	"slices"
	"testing"
)

func openWalls() []bool {
	return make([]bool, mazeCols*mazeRows)
}

func TestDefaultMazeBFSSteps(t *testing.T) {
	walls, start, end := defaultMaze()
	original := append([]bool(nil), walls...)
	steps := BFSSteps(walls, start, end)

	if !slices.Equal(walls, original) {
		t.Fatal("BFSSteps mutated walls")
	}
	if len(steps) == 0 || steps[len(steps)-1] != (Step{Kind: Done}) {
		t.Fatalf("steps must end with Done, got tail %v", steps[max(0, len(steps)-1):])
	}

	state := replayMaze(walls, steps, len(steps))
	if !state.path[start] || !state.path[end] {
		t.Fatalf("path should include start %d and end %d", start, end)
	}
	if !state.visited[start] || !state.visited[end] {
		t.Fatalf("start %d and end %d should be visited", start, end)
	}

	var path []int
	for _, step := range steps {
		if step.Kind == Path {
			path = append(path, step.Index)
		}
	}
	if len(path) == 0 || path[0] != start || path[len(path)-1] != end {
		t.Fatalf("path order = %v, want start %d ... end %d", path, start, end)
	}
	for i := 1; i < len(path); i++ {
		if !adjacent(path[i-1], path[i]) {
			t.Fatalf("path cells %d -> %d are not adjacent (path %v)", path[i-1], path[i], path)
		}
	}

	wantLen := shortestDistance(mazeCols, mazeRows, walls, start, end) + 1
	if len(path) != wantLen {
		t.Fatalf("path length = %d, want shortest %d", len(path), wantLen)
	}
}

func TestBFSStepsSmallGrid(t *testing.T) {
	// 3x3 全空，从左上角到右下角，最短路径 5 格。
	walls := openWallsFor(3, 3)
	steps := bfsSteps(3, 3, walls, 0, 8)

	want := []Step{
		{Kind: Discover, Index: 0},
		{Kind: Visit, Index: 0},
		{Kind: Discover, Index: 1},
		{Kind: Discover, Index: 3},
		{Kind: Visit, Index: 1},
		{Kind: Discover, Index: 2},
		{Kind: Discover, Index: 4},
		{Kind: Visit, Index: 3},
		{Kind: Discover, Index: 6},
		{Kind: Visit, Index: 2},
		{Kind: Discover, Index: 5},
		{Kind: Visit, Index: 4},
		{Kind: Discover, Index: 7},
		{Kind: Visit, Index: 6},
		{Kind: Visit, Index: 5},
		{Kind: Discover, Index: 8},
		{Kind: Visit, Index: 7},
		{Kind: Visit, Index: 8},
		{Kind: Path, Index: 0},
		{Kind: Path, Index: 1},
		{Kind: Path, Index: 2},
		{Kind: Path, Index: 5},
		{Kind: Path, Index: 8},
		{Kind: Done},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("steps =\n%v\nwant\n%v", steps, want)
	}
}

func TestBFSStepsNoPath(t *testing.T) {
	walls := openWalls()
	walls[1] = true
	walls[mazeCols] = true

	steps := BFSSteps(walls, 0, 2)
	if len(steps) != 3 {
		t.Fatalf("len(steps) = %d, want 3 (Discover, Visit, Done): %v", len(steps), steps)
	}
	if steps[0] != (Step{Kind: Discover, Index: 0}) ||
		steps[1] != (Step{Kind: Visit, Index: 0}) ||
		steps[2] != (Step{Kind: Done}) {
		t.Fatalf("steps = %v", steps)
	}

	state := replayMaze(walls, steps, len(steps))
	if state.path[2] || state.path[0] {
		t.Fatalf("no-path replay should have empty path, got %v", state.path)
	}
	if got := countMazeState(state); got != (mazeStats{Visited: 1}) {
		t.Fatalf("stats = %+v, want 1 visited", got)
	}
}

func TestBFSStepsStartEqualsEnd(t *testing.T) {
	walls := openWallsFor(3, 3)
	steps := bfsSteps(3, 3, walls, 4, 4)

	want := []Step{
		{Kind: Discover, Index: 4},
		{Kind: Visit, Index: 4},
		{Kind: Path, Index: 4},
		{Kind: Done},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("steps = %v, want %v", steps, want)
	}
}

func TestBFSStepsInvalidInputs(t *testing.T) {
	walls := openWallsFor(3, 3)
	walls[4] = true

	cases := []struct {
		name  string
		walls []bool
		start int
		end   int
	}{
		{name: "wrong wall length", walls: []bool{false, false}, start: 0, end: 8},
		{name: "start out of range", walls: walls, start: -1, end: 8},
		{name: "end out of range", walls: walls, start: 0, end: 9},
		{name: "start on wall", walls: walls, start: 4, end: 8},
		{name: "end on wall", walls: walls, start: 0, end: 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			steps := bfsSteps(3, 3, tc.walls, tc.start, tc.end)
			if !slices.Equal(steps, []Step{{Kind: Done}}) {
				t.Fatalf("steps = %v, want only Done", steps)
			}
		})
	}
}

func TestBFSStepsPathNeighbors(t *testing.T) {
	walls := openWalls()
	steps := BFSSteps(walls, 0, 33) // row 2, col 3

	var path []int
	for _, step := range steps {
		if step.Kind == Path {
			path = append(path, step.Index)
		}
	}
	if got, want := len(path), 6; got != want { // manhattan 2+3=5 edges
		t.Fatalf("path length = %d, want %d (%v)", got, want, path)
	}
	for i := 1; i < len(path); i++ {
		if !adjacent(path[i-1], path[i]) {
			t.Fatalf("path cells %d -> %d not adjacent", path[i-1], path[i])
		}
	}
}

func TestBFSStepsDoesNotMutateWalls(t *testing.T) {
	walls := openWalls()
	walls[3] = true
	original := append([]bool(nil), walls...)
	_ = BFSSteps(walls, 0, mazeCols*mazeRows-1)
	if !slices.Equal(walls, original) {
		t.Fatal("BFSSteps mutated walls")
	}
}

func openWallsFor(cols, rows int) []bool {
	return make([]bool, cols*rows)
}

func adjacent(a, b int) bool {
	ac, ar := a%mazeCols, a/mazeCols
	bc, br := b%mazeCols, b/mazeCols
	return abs(ac-bc)+abs(ar-br) == 1
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func shortestDistance(cols, rows int, walls []bool, start, end int) int {
	dist := make([]int, cols*rows)
	for i := range dist {
		dist[i] = -1
	}
	queue := []int{start}
	dist[start] = 0
	for head := 0; head < len(queue); head++ {
		current := queue[head]
		if current == end {
			return dist[current]
		}
		col := current % cols
		row := current / cols
		for _, dir := range neighborDirs {
			nc := col + dir[0]
			nr := row + dir[1]
			if nc < 0 || nc >= cols || nr < 0 || nr >= rows {
				continue
			}
			next := nr*cols + nc
			if walls[next] || dist[next] != -1 {
				continue
			}
			dist[next] = dist[current] + 1
			queue = append(queue, next)
		}
	}
	return -1
}
