package main

import (
	"reflect"
	"testing"
)

func aliveAt(cells []bool, row, col int) bool {
	return cells[row*lifeCols+col]
}

func TestDefaultLifeBoard(t *testing.T) {
	board := defaultLifeBoard()
	if len(board) != lifeCols*lifeRows {
		t.Fatalf("board length = %d, want %d", len(board), lifeCols*lifeRows)
	}
	if got := countLifeAlive(board); got != 58 {
		t.Fatalf("initial alive = %d, want 58", got)
	}

	pulsarCells := [][2]int{
		{7, 17}, {7, 18}, {7, 19}, {7, 23}, {7, 24}, {7, 25},
		{9, 15}, {9, 20}, {9, 22}, {9, 27},
		{19, 17}, {19, 18}, {19, 19}, {19, 23}, {19, 24}, {19, 25},
	}
	for _, cell := range pulsarCells {
		if !aliveAt(board, cell[0], cell[1]) {
			t.Fatalf("pulsar cell (%d,%d) should be alive", cell[1], cell[0])
		}
	}
	if aliveAt(board, 7, 20) {
		t.Fatal("pulsar center gap should be dead")
	}

	leftGlider := [][2]int{{12, 2}, {13, 3}, {14, 1}, {14, 2}, {14, 3}}
	for _, cell := range leftGlider {
		if !aliveAt(board, cell[0], cell[1]) {
			t.Fatalf("left glider cell (%d,%d) should be alive", cell[1], cell[0])
		}
	}
	rightGlider := [][2]int{{12, 41}, {13, 40}, {14, 40}, {14, 41}, {14, 42}}
	for _, cell := range rightGlider {
		if !aliveAt(board, cell[0], cell[1]) {
			t.Fatalf("right glider cell (%d,%d) should be alive", cell[1], cell[0])
		}
	}
	if aliveAt(board, 0, 0) || aliveAt(board, 27, 43) {
		t.Fatal("corner cells should be dead")
	}
}

func TestLifeStepsBlinker(t *testing.T) {
	initial := make([]bool, 25)
	for _, index := range []int{11, 12, 13} {
		initial[index] = true
	}
	original := append([]bool(nil), initial...)

	steps := lifeSteps(5, 5, initial, 2)
	want := []LifeStep{
		{Generation: 1, Born: []int{7, 17}, Died: []int{11, 13}},
		{Generation: 2, Born: []int{11, 13}, Died: []int{7, 17}},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Fatalf("steps = %+v, want %+v", steps, want)
	}
	if !reflect.DeepEqual(initial, original) {
		t.Fatal("lifeSteps should not mutate initial")
	}

	state := replayLife(initial, steps, len(steps))
	for _, index := range []int{11, 12, 13} {
		if !state.cells[index] {
			t.Fatalf("blinker phase 2 cell %d should be alive", index)
		}
	}
	if state.alive != 3 {
		t.Fatalf("blinker alive = %d, want 3", state.alive)
	}
}

func TestLifeStepsBlockStillLife(t *testing.T) {
	initial := make([]bool, 36)
	for _, index := range []int{14, 15, 20, 21} {
		initial[index] = true
	}

	steps := lifeSteps(6, 6, initial, 3)
	want := []LifeStep{
		{Generation: 1},
		{Generation: 2},
		{Generation: 3},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Fatalf("still life steps = %+v, want %+v", steps, want)
	}
	state := replayLife(initial, steps, len(steps))
	if got := countLifeState(state); got != (lifeStats{Generation: 3, Alive: 4}) {
		t.Fatalf("still life stats = %+v, want generation 3 alive 4", got)
	}
}

func TestLifeStepsBoundary(t *testing.T) {
	initial := make([]bool, 16)
	initial[0] = true

	steps := lifeSteps(4, 4, initial, 2)
	want := []LifeStep{
		{Generation: 1, Died: []int{0}},
		{Generation: 2},
	}
	if !reflect.DeepEqual(steps, want) {
		t.Fatalf("boundary steps = %+v, want %+v", steps, want)
	}
	if state := replayLife(initial, steps, len(steps)); state.alive != 0 {
		t.Fatalf("alive after boundary extinction = %d, want 0", state.alive)
	}
}

func TestLifeStepsInvalidInputs(t *testing.T) {
	cases := []struct {
		name        string
		cols, rows  int
		initial     []bool
		generations int
	}{
		{name: "zero cols", cols: 0, rows: 3, initial: []bool{}, generations: 2},
		{name: "zero rows", cols: 3, rows: 0, initial: []bool{}, generations: 2},
		{name: "length mismatch", cols: 3, rows: 3, initial: make([]bool, 8), generations: 2},
		{name: "zero generations", cols: 3, rows: 3, initial: make([]bool, 9), generations: 0},
		{name: "negative generations", cols: 3, rows: 3, initial: make([]bool, 9), generations: -1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if steps := lifeSteps(tc.cols, tc.rows, tc.initial, tc.generations); steps != nil {
				t.Fatalf("steps = %+v, want nil", steps)
			}
		})
	}
}
