package main

import "time"

const basePulseDuration = 260 * time.Millisecond

// pulseAnimation 描述当前步骤节点的脉冲圆环。
type pulseAnimation struct {
	start    time.Time
	duration time.Duration
	node     int
}
