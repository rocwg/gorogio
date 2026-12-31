package main

import "github.com/rocwg/gorogio/playback"

// lifeState 是回放到某一代时的可视状态。
type lifeState struct {
	cells      []bool
	born       []bool
	died       []bool
	generation int
	alive      int
	last       LifeStep
	hasLast    bool
}

func newLifeState(initial []bool) lifeState {
	cells := append([]bool(nil), initial...)
	return lifeState{
		cells: cells,
		born:  make([]bool, len(cells)),
		died:  make([]bool, len(cells)),
		alive: countLifeAlive(cells),
	}
}

// apply 顺序应用一代演化，更新棋盘与该代的新生/消散标记。
func (st *lifeState) apply(step LifeStep) {
	st.generation = step.Generation
	st.last = step
	st.hasLast = true
	clear(st.born)
	clear(st.died)

	for _, index := range step.Died {
		if !validLifeIndex(index, len(st.cells)) {
			continue
		}
		st.cells[index] = false
		st.died[index] = true
	}
	for _, index := range step.Born {
		if !validLifeIndex(index, len(st.cells)) {
			continue
		}
		st.cells[index] = true
		st.born[index] = true
		st.died[index] = false
	}
	st.alive = countLifeAlive(st.cells)
}

// replayLife 重放前 cursor 代，重建对应时刻的棋盘状态。
func replayLife(initial []bool, steps []LifeStep, cursor int) lifeState {
	cursor = playback.ClampCursor(cursor, len(steps))

	state := newLifeState(initial)
	for _, step := range steps[:cursor] {
		state.apply(step)
	}
	return state
}

// lifeStats 统计当前代与存活、新生、消散数量。
type lifeStats struct {
	Generation int
	Alive      int
	Born       int
	Died       int
}

func countLifeState(state lifeState) lifeStats {
	stats := lifeStats{
		Generation: state.generation,
		Alive:      state.alive,
	}
	for _, ok := range state.born {
		if ok {
			stats.Born++
		}
	}
	for _, ok := range state.died {
		if ok {
			stats.Died++
		}
	}
	return stats
}

func countLifeAlive(cells []bool) int {
	alive := 0
	for _, ok := range cells {
		if ok {
			alive++
		}
	}
	return alive
}

func validLifeIndex(index, length int) bool {
	return index >= 0 && index < length
}
