package main

import "time"

const baseSwapDuration = 280 * time.Millisecond

// swapAnimation 描述一次交换步骤的位移动画。
//
// 步骤应用后 values 已是交换后的结果，绘制时据此把两根柱从原位置滑到新位置。
type swapAnimation struct {
	start    time.Time
	duration time.Duration
	i, j     int
}
