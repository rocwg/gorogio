package main

import "slices"

// StepKind 表示 Dijkstra 过程中的一个可见动作。
type StepKind int

const (
	// Visit 从候选集合中确定一个节点的最短距离。
	Visit StepKind = iota

	// Relax 检查一条边，可能更新邻接节点的暂定距离。
	Relax

	// Path 回溯最短路径上的一条边或单个节点。
	Path

	// Done 寻路结束。
	Done
)

// Step 是 Dijkstra 过程的最小步骤单元。
//
// 算法层只产生 Step，不关心如何绘制和动画。
type Step struct {
	Kind StepKind

	// Node 是 Visit 确定的节点。
	Node int
	// From、To、Edge 描述 Relax 或 Path 涉及的边。
	From int
	To   int
	Edge int
	// Weight 是 Relax 检查的边权。
	Weight int
	// OldDist、NewDist 是 Relax 前后 To 的暂定距离，-1 表示不可达。
	OldDist int
	NewDist int
	// Updated 表示本次 Relax 是否更新了暂定距离。
	Updated bool
}

// DijkstraSteps 生成加权无向图中从 source 到 target 的 Dijkstra 步骤序列。
//
// 图权重视为非负；同一距离按节点下标升序打破平局。
// 输入无效时只返回 Done。
func DijkstraSteps(g weightedGraph, source, target int) []Step {
	steps := make([]Step, 0, len(g.Nodes)*4+1)
	if !validGraphNode(g, source) || !validGraphNode(g, target) {
		return append(steps, Step{Kind: Done})
	}

	n := len(g.Nodes)
	adjacency := graphAdjacency(g)
	dist := make([]int, n)
	prev := make([]int, n)
	prevEdge := make([]int, n)
	for i := range dist {
		dist[i] = noDistance
		prev[i] = noNode
		prevEdge[i] = noEdge
	}
	settled := make([]bool, n)
	dist[source] = 0

	for {
		current := noNode
		for i := 0; i < n; i++ {
			if settled[i] || dist[i] == noDistance {
				continue
			}
			if current == noNode ||
				dist[i] < dist[current] ||
				(dist[i] == dist[current] && i < current) {
				current = i
			}
		}
		if current == noNode {
			break
		}

		settled[current] = true
		steps = append(steps, Step{
			Kind:    Visit,
			Node:    current,
			NewDist: dist[current],
		})

		if current == target {
			path := make([]int, 0)
			for node := target; node != noNode; node = prev[node] {
				path = append(path, node)
			}
			slices.Reverse(path)
			if len(path) == 1 {
				steps = append(steps, Step{
					Kind: Path,
					From: noNode,
					To:   path[0],
					Edge: noEdge,
				})
			} else {
				for i := 1; i < len(path); i++ {
					node := path[i]
					steps = append(steps, Step{
						Kind: Path,
						From: path[i-1],
						To:   node,
						Edge: prevEdge[node],
					})
				}
			}
			break
		}

		for _, edgeIndex := range adjacency[current] {
			edge := g.Edges[edgeIndex]
			next := edge.From
			if next == current {
				next = edge.To
			}
			if settled[next] {
				continue
			}

			old := dist[next]
			candidate := dist[current] + edge.Weight
			updated := old == noDistance || candidate < old
			if updated {
				dist[next] = candidate
				prev[next] = current
				prevEdge[next] = edgeIndex
			}
			steps = append(steps, Step{
				Kind:    Relax,
				From:    current,
				To:      next,
				Edge:    edgeIndex,
				Weight:  edge.Weight,
				OldDist: old,
				NewDist: dist[next],
				Updated: updated,
			})
		}
	}

	steps = append(steps, Step{Kind: Done})
	return steps
}

func graphAdjacency(g weightedGraph) [][]int {
	adjacency := make([][]int, len(g.Nodes))
	for i, edge := range g.Edges {
		if !validGraphEdge(g, edge) {
			continue
		}
		adjacency[edge.From] = append(adjacency[edge.From], i)
		adjacency[edge.To] = append(adjacency[edge.To], i)
	}
	return adjacency
}

func validGraphNode(g weightedGraph, index int) bool {
	return index >= 0 && index < len(g.Nodes)
}

func validGraphEdge(g weightedGraph, edge graphEdge) bool {
	return validGraphNode(g, edge.From) &&
		validGraphNode(g, edge.To) &&
		edge.From != edge.To
}
