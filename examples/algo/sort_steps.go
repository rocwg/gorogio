package main

// StepKind 表示排序过程中的一个可见动作。
type StepKind int

const (
	// Compare 比较下标 I 和 J 两根柱。
	Compare StepKind = iota

	// Swap 交换下标 I 和 J 两根柱。
	Swap

	// MarkSorted 标记下标 I 已就位。
	MarkSorted

	// Done 排序结束。
	Done
)

// Step 是排序过程的最小步骤单元。
//
// 算法层只产生 Step，不关心如何绘制和动画。
type Step struct {
	Kind StepKind
	I    int
	J    int
}

// BubbleSteps 生成冒泡排序的步骤序列。
//
// 不修改 values，返回的步骤可回放得到排序结果。
func BubbleSteps(values []int) []Step {
	n := len(values)
	a := append([]int(nil), values...)
	steps := make([]Step, 0, n*n+1)

	for end := n - 1; end > 0; end-- {
		swapped := false

		for i := 0; i < end; i++ {
			steps = append(steps, Step{Kind: Compare, I: i, J: i + 1})

			if a[i] > a[i+1] {
				a[i], a[i+1] = a[i+1], a[i]
				steps = append(steps, Step{Kind: Swap, I: i, J: i + 1})
				swapped = true
			}
		}

		steps = append(steps, Step{Kind: MarkSorted, I: end})

		if !swapped {
			for i := end - 1; i >= 0; i-- {
				steps = append(steps, Step{Kind: MarkSorted, I: i})
			}
			steps = append(steps, Step{Kind: Done})
			return steps
		}
	}

	if n > 0 {
		steps = append(steps, Step{Kind: MarkSorted, I: 0})
	}
	steps = append(steps, Step{Kind: Done})
	return steps
}

// InsertionSteps 生成插入排序的步骤序列。
//
// 使用相邻交换把当前元素插入左侧有序前缀；不修改 values。
func InsertionSteps(values []int) []Step {
	n := len(values)
	a := append([]int(nil), values...)
	steps := make([]Step, 0, n*n+1)

	if n > 0 {
		steps = append(steps, Step{Kind: MarkSorted, I: 0})
	}

	for i := 1; i < n; i++ {
		for j := i; j > 0; j-- {
			steps = append(steps, Step{Kind: Compare, I: j - 1, J: j})
			if a[j-1] <= a[j] {
				break
			}
			a[j-1], a[j] = a[j], a[j-1]
			steps = append(steps, Step{Kind: Swap, I: j - 1, J: j})
		}
		steps = append(steps, Step{Kind: MarkSorted, I: i})
	}

	steps = append(steps, Step{Kind: Done})
	return steps
}

// SelectionSteps 生成选择排序的步骤序列。
//
// 每轮从未排序区选出最小值，再与未排序区首位交换；不修改 values。
func SelectionSteps(values []int) []Step {
	n := len(values)
	a := append([]int(nil), values...)
	steps := make([]Step, 0, n*n+1)

	for i := 0; i < n-1; i++ {
		minIdx := i

		for j := i + 1; j < n; j++ {
			steps = append(steps, Step{Kind: Compare, I: minIdx, J: j})
			if a[j] < a[minIdx] {
				minIdx = j
			}
		}

		if minIdx != i {
			a[i], a[minIdx] = a[minIdx], a[i]
			steps = append(steps, Step{Kind: Swap, I: i, J: minIdx})
		}

		steps = append(steps, Step{Kind: MarkSorted, I: i})
	}

	if n > 0 {
		steps = append(steps, Step{Kind: MarkSorted, I: n - 1})
	}
	steps = append(steps, Step{Kind: Done})
	return steps
}
