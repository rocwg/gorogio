package main

import "time"

const basePulseDuration = 240 * time.Millisecond

// pulseAnimation 描述当前步骤格子的高亮脉冲。
type pulseAnimation struct {
	start    time.Time
	duration time.Duration
	index    int
}
