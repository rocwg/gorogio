package main

import "github.com/rocwg/gorogio/playback"

// mazeState 是回放到某一步时的可视状态。
type mazeState struct {
	visited  []bool
	frontier []bool
	path     []bool
	last     Step
	hasLast  bool
}

// replayMaze 重放前 cursor 步，重建对应时刻的搜索状态。
func replayMaze(walls []bool, steps []Step, cursor int) mazeState {
	cursor = playback.ClampCursor(cursor, len(steps))

	state := mazeState{
		visited:  make([]bool, len(walls)),
		frontier: make([]bool, len(walls)),
		path:     make([]bool, len(walls)),
	}

	for _, step := range steps[:cursor] {
		state.last = step
		state.hasLast = true

		if step.Index < 0 || step.Index >= len(walls) {
			continue
		}
		switch step.Kind {
		case Discover:
			state.frontier[step.Index] = true
		case Visit:
			state.frontier[step.Index] = false
			state.visited[step.Index] = true
		case Path:
			state.path[step.Index] = true
		}
	}

	return state
}

// mazeStats 统计当前各状态的格子数量。
type mazeStats struct {
	Visited  int
	Frontier int
	Path     int
}

func countMazeState(state mazeState) mazeStats {
	var stats mazeStats
	for i := range state.visited {
		if state.visited[i] {
			stats.Visited++
		}
		if state.frontier[i] {
			stats.Frontier++
		}
		if state.path[i] {
			stats.Path++
		}
	}
	return stats
}
