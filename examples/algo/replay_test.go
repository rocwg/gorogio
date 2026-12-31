package main

import (
	"slices"
	"testing"
)

func TestReplaySortMatchesSequentialSteps(t *testing.T) {
	initial := []int{5, 1, 4, 2, 8, 3}

	algorithms := []struct {
		name  string
		steps func([]int) []Step
	}{
		{name: "bubble", steps: BubbleSteps},
		{name: "insertion", steps: InsertionSteps},
		{name: "selection", steps: SelectionSteps},
	}

	for _, alg := range algorithms {
		t.Run(alg.name, func(t *testing.T) {
			steps := alg.steps(initial)

			for cursor := 0; cursor <= len(steps); cursor++ {
				values, sorted, last, hasLast := replaySort(initial, steps, cursor)

				wantValues := append([]int(nil), initial...)
				wantSorted := make([]bool, len(initial))
				var wantLast Step
				wantHasLast := false
				var wantStats stepStats
				for _, step := range steps[:cursor] {
					wantLast = step
					wantHasLast = true
					switch step.Kind {
					case Compare:
						wantStats.Comparisons++
					case Swap:
						wantStats.Swaps++
						wantValues[step.I], wantValues[step.J] = wantValues[step.J], wantValues[step.I]
					case MarkSorted:
						wantSorted[step.I] = true
					}
				}

				if !slices.Equal(values, wantValues) {
					t.Fatalf("cursor %d: values = %v, want %v", cursor, values, wantValues)
				}
				if !slices.Equal(sorted, wantSorted) {
					t.Fatalf("cursor %d: sorted = %v, want %v", cursor, sorted, wantSorted)
				}
				if last != wantLast || hasLast != wantHasLast {
					t.Fatalf(
						"cursor %d: last=%+v hasLast=%v, want %+v %v",
						cursor,
						last,
						hasLast,
						wantLast,
						wantHasLast,
					)
				}
				if got := countSteps(steps, cursor); got != wantStats {
					t.Fatalf("cursor %d: stats = %+v, want %+v", cursor, got, wantStats)
				}
			}
		})
	}
}

func TestReplaySortClampsCursor(t *testing.T) {
	initial := []int{2, 1}
	steps := BubbleSteps(initial)

	values, sorted, last, hasLast := replaySort(initial, steps, -3)
	if !slices.Equal(values, initial) || hasLast || last != (Step{}) {
		t.Fatalf("negative cursor: values=%v last=%+v hasLast=%v", values, last, hasLast)
	}
	for i, ok := range sorted {
		if ok {
			t.Fatalf("negative cursor: sorted[%d] = true, want false", i)
		}
	}

	values, _, last, hasLast = replaySort(initial, steps, len(steps)+10)
	if !slices.Equal(values, []int{1, 2}) {
		t.Fatalf("large cursor values = %v, want [1 2]", values)
	}
	if !hasLast || last.Kind != Done {
		t.Fatalf("large cursor last = %+v (hasLast=%v), want Done", last, hasLast)
	}

	if got := countSteps(steps, -3); got != (stepStats{}) {
		t.Fatalf("negative cursor stats = %+v, want zero", got)
	}
	if got := countSteps(steps, len(steps)+10); got != (stepStats{Comparisons: 1, Swaps: 1}) {
		t.Fatalf("large cursor stats = %+v, want 1 compare and 1 swap", got)
	}
}
