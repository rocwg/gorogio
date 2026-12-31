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
				for _, step := range steps[:cursor] {
					wantLast = step
					wantHasLast = true
					switch step.Kind {
					case Swap:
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
}
