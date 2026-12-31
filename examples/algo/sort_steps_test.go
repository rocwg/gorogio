package main

import (
	"slices"
	"testing"
)

// replay 按步骤序列回放，返回最终数组和各下标被标记排序的次数。
func replay(values []int, steps []Step) ([]int, map[int]int) {
	a := append([]int(nil), values...)
	sorted := make(map[int]int)

	for _, s := range steps {
		switch s.Kind {
		case Compare:
			if !inRange(s.I, len(a)) || !inRange(s.J, len(a)) {
				panic("compare index out of range")
			}
		case Swap:
			if !inRange(s.I, len(a)) || !inRange(s.J, len(a)) {
				panic("swap index out of range")
			}
			a[s.I], a[s.J] = a[s.J], a[s.I]
		case MarkSorted:
			if !inRange(s.I, len(a)) {
				panic("mark sorted index out of range")
			}
			sorted[s.I]++
		}
	}

	return a, sorted
}

func inRange(i, n int) bool {
	return i >= 0 && i < n
}

func TestBubbleStepsSorts(t *testing.T) {
	cases := [][]int{
		{},
		{1},
		{1, 2, 3},
		{5, 1, 4, 2, 8},
		{3, 2, 1},
		{2, 2, 1, 1},
		{9, 8, 7, 6, 5, 4, 3, 2, 1},
		{4, -1, 7, 0, 3},
	}

	for _, input := range cases {
		original := append([]int(nil), input...)
		steps := BubbleSteps(input)

		if !slices.Equal(input, original) {
			t.Fatalf("BubbleSteps mutated input: got %v, want %v", input, original)
		}

		if len(steps) == 0 || steps[len(steps)-1].Kind != Done {
			t.Fatalf("BubbleSteps(%v) must end with Done, got %v", input, steps)
		}
		if last := steps[len(steps)-1]; last != (Step{Kind: Done}) {
			t.Fatalf("Done step = %+v, want zero I/J", last)
		}

		got, marked := replay(input, steps)
		want := append([]int(nil), input...)
		slices.Sort(want)

		if !slices.Equal(got, want) {
			t.Fatalf("replay(%v) = %v, want %v", input, got, want)
		}

		for i := range input {
			if marked[i] != 1 {
				t.Fatalf("index %d marked sorted %d times, want 1 (input %v)", i, marked[i], input)
			}
		}
		if len(marked) != len(input) {
			t.Fatalf("marked %d indices, want %d (input %v)", len(marked), len(input), input)
		}
	}
}

func TestBubbleStepsEdgeCases(t *testing.T) {
	if steps := BubbleSteps(nil); len(steps) != 1 || steps[0].Kind != Done {
		t.Fatalf("empty steps = %v, want only Done", steps)
	}

	steps := BubbleSteps([]int{7})
	if len(steps) != 2 || steps[0] != (Step{Kind: MarkSorted, I: 0}) || steps[1].Kind != Done {
		t.Fatalf("single element steps = %v, want MarkSorted(0), Done", steps)
	}
}

func TestBubbleStepsAlreadySortedHasNoSwap(t *testing.T) {
	steps := BubbleSteps([]int{1, 2, 3, 4})

	for _, s := range steps {
		if s.Kind == Swap {
			t.Fatalf("already sorted input should not swap, got %v", steps)
		}
	}
}

func TestBubbleStepsReverseHasSwaps(t *testing.T) {
	steps := BubbleSteps([]int{3, 2, 1})
	swaps := 0
	for _, s := range steps {
		if s.Kind == Swap {
			swaps++
		}
	}
	if swaps != 3 {
		t.Fatalf("swaps for [3,2,1] = %d, want 3", swaps)
	}
}

func TestInsertionStepsSorts(t *testing.T) {
	cases := [][]int{
		{},
		{1},
		{1, 2, 3},
		{5, 1, 4, 2, 8},
		{3, 2, 1},
		{2, 2, 1, 1},
		{9, 8, 7, 6, 5, 4, 3, 2, 1},
		{4, -1, 7, 0, 3},
	}

	for _, input := range cases {
		original := append([]int(nil), input...)
		steps := InsertionSteps(input)

		if !slices.Equal(input, original) {
			t.Fatalf("InsertionSteps mutated input: got %v, want %v", input, original)
		}

		if len(steps) == 0 || steps[len(steps)-1].Kind != Done {
			t.Fatalf("InsertionSteps(%v) must end with Done, got %v", input, steps)
		}
		if last := steps[len(steps)-1]; last != (Step{Kind: Done}) {
			t.Fatalf("Done step = %+v, want zero I/J", last)
		}

		got, marked := replay(input, steps)
		want := append([]int(nil), input...)
		slices.Sort(want)

		if !slices.Equal(got, want) {
			t.Fatalf("replay(%v) = %v, want %v", input, got, want)
		}

		for i := range input {
			if marked[i] != 1 {
				t.Fatalf("index %d marked sorted %d times, want 1 (input %v)", i, marked[i], input)
			}
		}
		if len(marked) != len(input) {
			t.Fatalf("marked %d indices, want %d (input %v)", len(marked), len(input), input)
		}
	}
}

func TestInsertionStepsEdgeCases(t *testing.T) {
	if steps := InsertionSteps(nil); len(steps) != 1 || steps[0].Kind != Done {
		t.Fatalf("empty steps = %v, want only Done", steps)
	}

	steps := InsertionSteps([]int{7})
	if len(steps) != 2 || steps[0] != (Step{Kind: MarkSorted, I: 0}) || steps[1].Kind != Done {
		t.Fatalf("single element steps = %v, want MarkSorted(0), Done", steps)
	}

	steps = InsertionSteps([]int{2, 1})
	want := []Step{
		{Kind: MarkSorted, I: 0},
		{Kind: Compare, I: 0, J: 1},
		{Kind: Swap, I: 0, J: 1},
		{Kind: MarkSorted, I: 1},
		{Kind: Done},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("InsertionSteps([2,1]) = %v, want %v", steps, want)
	}
}

func TestInsertionStepsAlreadySortedHasNoSwap(t *testing.T) {
	steps := InsertionSteps([]int{1, 2, 3, 4})

	for _, s := range steps {
		if s.Kind == Swap {
			t.Fatalf("already sorted input should not swap, got %v", steps)
		}
	}
}

func TestInsertionStepsReverseHasSwaps(t *testing.T) {
	steps := InsertionSteps([]int{3, 2, 1})
	swaps := 0
	for _, s := range steps {
		if s.Kind == Swap {
			swaps++
		}
	}
	if swaps != 3 {
		t.Fatalf("swaps for [3,2,1] = %d, want 3", swaps)
	}
}

func TestSelectionStepsSorts(t *testing.T) {
	cases := [][]int{
		{},
		{1},
		{1, 2, 3},
		{5, 1, 4, 2, 8},
		{3, 2, 1},
		{2, 2, 1, 1},
		{9, 8, 7, 6, 5, 4, 3, 2, 1},
		{4, -1, 7, 0, 3},
	}

	for _, input := range cases {
		original := append([]int(nil), input...)
		steps := SelectionSteps(input)

		if !slices.Equal(input, original) {
			t.Fatalf("SelectionSteps mutated input: got %v, want %v", input, original)
		}

		if len(steps) == 0 || steps[len(steps)-1].Kind != Done {
			t.Fatalf("SelectionSteps(%v) must end with Done, got %v", input, steps)
		}
		if last := steps[len(steps)-1]; last != (Step{Kind: Done}) {
			t.Fatalf("Done step = %+v, want zero I/J", last)
		}

		got, marked := replay(input, steps)
		want := append([]int(nil), input...)
		slices.Sort(want)

		if !slices.Equal(got, want) {
			t.Fatalf("replay(%v) = %v, want %v", input, got, want)
		}

		for i := range input {
			if marked[i] != 1 {
				t.Fatalf("index %d marked sorted %d times, want 1 (input %v)", i, marked[i], input)
			}
		}
		if len(marked) != len(input) {
			t.Fatalf("marked %d indices, want %d (input %v)", len(marked), len(input), input)
		}
	}
}

func TestSelectionStepsEdgeCases(t *testing.T) {
	if steps := SelectionSteps(nil); len(steps) != 1 || steps[0].Kind != Done {
		t.Fatalf("empty steps = %v, want only Done", steps)
	}

	steps := SelectionSteps([]int{7})
	if len(steps) != 2 || steps[0] != (Step{Kind: MarkSorted, I: 0}) || steps[1].Kind != Done {
		t.Fatalf("single element steps = %v, want MarkSorted(0), Done", steps)
	}

	steps = SelectionSteps([]int{2, 1})
	want := []Step{
		{Kind: Compare, I: 0, J: 1},
		{Kind: Swap, I: 0, J: 1},
		{Kind: MarkSorted, I: 0},
		{Kind: MarkSorted, I: 1},
		{Kind: Done},
	}
	if !slices.Equal(steps, want) {
		t.Fatalf("SelectionSteps([2,1]) = %v, want %v", steps, want)
	}
}

func TestSelectionStepsSwaps(t *testing.T) {
	countSwaps := func(input []int) int {
		swaps := 0
		for _, s := range SelectionSteps(input) {
			if s.Kind == Swap {
				swaps++
			}
		}
		return swaps
	}

	if got := countSwaps([]int{1, 2, 3, 4}); got != 0 {
		t.Fatalf("sorted input swaps = %d, want 0", got)
	}
	if got := countSwaps([]int{3, 2, 1}); got != 1 {
		t.Fatalf("[3,2,1] swaps = %d, want 1", got)
	}
	if got := countSwaps([]int{2, 3, 1}); got != 2 {
		t.Fatalf("[2,3,1] swaps = %d, want 2", got)
	}
}
