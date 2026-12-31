package main

import "github.com/rocwg/gorogio/playback"

// graphState 是回放到某一步时的可视状态。
type graphState struct {
	dist      []int
	frontier  []bool
	settled   []bool
	pathNodes []bool
	pathEdges []bool
	active    int
	updates   int
	last      Step
	hasLast   bool
}

func newGraphState(nodeCount, edgeCount int) graphState {
	dist := make([]int, nodeCount)
	for i := range dist {
		dist[i] = noDistance
	}
	return graphState{
		dist:      dist,
		frontier:  make([]bool, nodeCount),
		settled:   make([]bool, nodeCount),
		pathNodes: make([]bool, nodeCount),
		pathEdges: make([]bool, edgeCount),
		active:    noNode,
	}
}

// apply 顺序应用一个步骤，更新可视状态。
func (st *graphState) apply(step Step) {
	st.last = step
	st.hasLast = true

	switch step.Kind {
	case Visit:
		if !validGraphIndex(step.Node, len(st.dist)) {
			return
		}
		st.dist[step.Node] = step.NewDist
		st.frontier[step.Node] = false
		st.settled[step.Node] = true
		st.active = step.Node
	case Relax:
		if validGraphIndex(step.To, len(st.dist)) {
			st.dist[step.To] = step.NewDist
			if step.NewDist >= 0 && !st.settled[step.To] {
				st.frontier[step.To] = true
			}
			if step.Updated {
				st.updates++
			}
		}
		if validGraphIndex(step.From, len(st.dist)) {
			st.active = step.From
		}
	case Path:
		if validGraphIndex(step.From, len(st.dist)) {
			st.pathNodes[step.From] = true
		}
		if validGraphIndex(step.To, len(st.dist)) {
			st.pathNodes[step.To] = true
		}
		if validGraphIndex(step.Edge, len(st.pathEdges)) {
			st.pathEdges[step.Edge] = true
		}
		st.active = noNode
	case Done:
		st.active = noNode
	}
}

// replayDijkstra 重放前 cursor 步，重建对应时刻的搜索状态。
func replayDijkstra(g weightedGraph, steps []Step, cursor int) graphState {
	cursor = playback.ClampCursor(cursor, len(steps))

	state := newGraphState(len(g.Nodes), len(g.Edges))
	for _, step := range steps[:cursor] {
		state.apply(step)
	}
	return state
}

// graphStats 统计当前各状态的节点数量与松弛更新次数。
type graphStats struct {
	Settled  int
	Frontier int
	Updates  int
}

func countGraphState(state graphState) graphStats {
	stats := graphStats{Updates: state.updates}
	for i := range state.settled {
		if state.settled[i] {
			stats.Settled++
		}
		if state.frontier[i] {
			stats.Frontier++
		}
	}
	return stats
}

func validGraphIndex(index, length int) bool {
	return index >= 0 && index < length
}
