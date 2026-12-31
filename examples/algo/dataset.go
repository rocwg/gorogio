package main

import "math/rand/v2"

const barCount = 20

var sizeChoices = []int{10, barCount, 50}

func randomValues(n int) []int {
	values := make([]int, n)
	for i := range values {
		values[i] = rand.IntN(100) + 1
	}
	return values
}

// nextSize 返回大于 current 的下一个规模；超过最大值后回到最小规模。
func nextSize(current int) int {
	for _, size := range sizeChoices {
		if size > current {
			return size
		}
	}
	return sizeChoices[0]
}
