package main

import (
	"reflect"
	"testing"
)

func TestReplayLifeMatchesSequentialSteps(t *testing.T) {
	initial := defaultLifeBoard()
	steps := LifeSteps(initial)

	for cursor := 0; cursor <= len(steps); cursor++ {
		got := replayLife(initial, steps, cursor)

		want := newLifeState(initial)
		for _, step := range steps[:cursor] {
			want.apply(step)
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("cursor %d: replay state mismatch", cursor)
		}
		if gotStats, wantStats := countLifeState(got), countLifeState(want); gotStats != wantStats {
			t.Fatalf("cursor %d: stats = %+v, want %+v", cursor, gotStats, wantStats)
		}
	}
}

func TestReplayLifeClampsCursor(t *testing.T) {
	initial := defaultLifeBoard()
	steps := LifeSteps(initial)

	negative := replayLife(initial, steps, -5)
	if negative.hasLast || negative.last.Generation != 0 || negative.generation != 0 {
		t.Fatalf("negative cursor: generation=%d last=%+v hasLast=%v", negative.generation, negative.last, negative.hasLast)
	}
	if !reflect.DeepEqual(negative.cells, initial) || negative.alive != 58 {
		t.Fatalf("negative cursor cells/alive mismatch: alive=%d", negative.alive)
	}
	if got := countLifeState(negative); got != (lifeStats{Alive: 58}) {
		t.Fatalf("negative cursor stats = %+v, want alive 58", got)
	}

	large := replayLife(initial, steps, len(steps)+10)
	full := replayLife(initial, steps, len(steps))
	if !reflect.DeepEqual(large, full) {
		t.Fatal("large cursor should clamp to total steps")
	}
	if large.generation != lifeGenerations || !large.hasLast {
		t.Fatalf("large cursor: generation=%d hasLast=%v", large.generation, large.hasLast)
	}
	if !reflect.DeepEqual(large.last, steps[len(steps)-1]) {
		t.Fatalf("large cursor last = %+v, want final step", large.last)
	}
}

func TestReplayLifeFinalState(t *testing.T) {
	initial := defaultLifeBoard()
	steps := LifeSteps(initial)
	state := replayLife(initial, steps, len(steps))

	if state.generation != lifeGenerations {
		t.Fatalf("generation = %d, want %d", state.generation, lifeGenerations)
	}
	if state.alive == 0 {
		t.Fatal("final state should have live cells")
	}

	leftGlider := [][2]int{{22, 12}, {23, 13}, {24, 11}, {24, 12}, {24, 13}}
	for _, cell := range leftGlider {
		if !aliveAt(state.cells, cell[0], cell[1]) {
			t.Fatalf("left glider cell (%d,%d) should be alive at gen %d", cell[1], cell[0], lifeGenerations)
		}
	}
	rightGlider := [][2]int{{22, 31}, {23, 30}, {24, 30}, {24, 31}, {24, 32}}
	for _, cell := range rightGlider {
		if !aliveAt(state.cells, cell[0], cell[1]) {
			t.Fatalf("right glider cell (%d,%d) should be alive at gen %d", cell[1], cell[0], lifeGenerations)
		}
	}

	stats := countLifeState(state)
	if stats.Generation != lifeGenerations || stats.Alive != state.alive {
		t.Fatalf("stats = %+v, want generation %d alive %d", stats, lifeGenerations, state.alive)
	}
	if stats.Born != len(state.last.Born) || stats.Died != len(state.last.Died) {
		t.Fatalf("stats born/died = %d/%d, want %d/%d", stats.Born, stats.Died, len(state.last.Born), len(state.last.Died))
	}
}

func TestLifeStateApplyIgnoresInvalidIndexes(t *testing.T) {
	state := newLifeState(make([]bool, 9))
	state.apply(LifeStep{
		Generation: 1,
		Born:       []int{-1, 4, 9},
		Died:       []int{-2, 20},
	})
	if state.generation != 1 || !state.hasLast {
		t.Fatalf("state after apply: generation=%d hasLast=%v", state.generation, state.hasLast)
	}
	if !state.cells[4] || state.alive != 1 {
		t.Fatalf("cells/alive after mixed indexes: alive=%d cells=%v", state.alive, state.cells)
	}
	if got, want := countLifeState(state), (lifeStats{Generation: 1, Alive: 1, Born: 1}); got != want {
		t.Fatalf("stats after mixed indexes = %+v, want %+v", got, want)
	}

	state.apply(LifeStep{Generation: 2, Born: []int{99}, Died: []int{-1}})
	if state.alive != 1 || !state.cells[4] || state.generation != 2 {
		t.Fatalf("state after invalid step: generation=%d alive=%d cells=%v", state.generation, state.alive, state.cells)
	}
	if got, want := countLifeState(state), (lifeStats{Generation: 2, Alive: 1}); got != want {
		t.Fatalf("stats after invalid step = %+v, want %+v", got, want)
	}
}

func TestCountLifeState(t *testing.T) {
	state := newLifeState([]bool{true, false, false, false})
	state.apply(LifeStep{
		Generation: 4,
		Born:       []int{1, 2},
		Died:       []int{0},
	})
	if got, want := countLifeState(state), (lifeStats{
		Generation: 4,
		Alive:      2,
		Born:       2,
		Died:       1,
	}); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}
