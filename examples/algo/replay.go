package main

// replaySort 重放前 cursor 步，重建对应时刻的可视状态。
func replaySort(initial []int, steps []Step, cursor int) (
	values []int,
	sorted []bool,
	last Step,
	hasLast bool,
) {
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(steps) {
		cursor = len(steps)
	}

	values = append([]int(nil), initial...)
	sorted = make([]bool, len(initial))

	for _, step := range steps[:cursor] {
		last = step
		hasLast = true
		switch step.Kind {
		case Swap:
			values[step.I], values[step.J] = values[step.J], values[step.I]
		case MarkSorted:
			sorted[step.I] = true
		}
	}

	return values, sorted, last, hasLast
}

// stepStats 统计前 cursor 步中的比较与交换次数。
type stepStats struct {
	Comparisons int
	Swaps       int
}

func countSteps(steps []Step, cursor int) stepStats {
	if cursor < 0 {
		cursor = 0
	}
	if cursor > len(steps) {
		cursor = len(steps)
	}

	var stats stepStats
	for _, step := range steps[:cursor] {
		switch step.Kind {
		case Compare:
			stats.Comparisons++
		case Swap:
			stats.Swaps++
		}
	}
	return stats
}
