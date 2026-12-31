package main

// StepKind 表示迷宫搜索过程中的一个可见动作。
type StepKind int

const (
	// Discover 将格子加入边界队列。
	Discover StepKind = iota

	// Visit 从队列取出并访问格子。
	Visit

	// Path 标记最短路径上的格子。
	Path

	// Done 搜索结束。
	Done
)

// Step 是迷宫寻路过程的最小步骤单元。
//
// 算法层只产生 Step，不关心如何绘制和动画。
type Step struct {
	Kind  StepKind
	Index int
}

var neighborDirs = [4][2]int{
	{0, -1},
	{1, 0},
	{0, 1},
	{-1, 0},
}

// BFSSteps 对固定尺寸迷宫生成 BFS 步骤序列。
func BFSSteps(walls []bool, start, end int) []Step {
	return bfsSteps(mazeCols, mazeRows, walls, start, end)
}

// bfsSteps 按 上、右、下、左 的固定顺序广度优先搜索。
//
// 不修改 walls；start/end 越界或落在墙上时只返回 Done。
func bfsSteps(cols, rows int, walls []bool, start, end int) []Step {
	steps := make([]Step, 0, cols*rows*2+1)
	n := cols * rows
	if cols <= 0 || rows <= 0 || len(walls) != n ||
		start < 0 || start >= n || end < 0 || end >= n ||
		walls[start] || walls[end] {
		return append(steps, Step{Kind: Done})
	}

	seen := make([]bool, n)
	parent := make([]int, n)
	for i := range parent {
		parent[i] = -1
	}

	queue := make([]int, 0, n)
	queue = append(queue, start)
	seen[start] = true
	steps = append(steps, Step{Kind: Discover, Index: start})

	for head := 0; head < len(queue); head++ {
		current := queue[head]
		steps = append(steps, Step{Kind: Visit, Index: current})

		if current == end {
			path := make([]int, 0)
			for index := end; index != -1; index = parent[index] {
				path = append(path, index)
			}
			for i := len(path) - 1; i >= 0; i-- {
				steps = append(steps, Step{Kind: Path, Index: path[i]})
			}
			steps = append(steps, Step{Kind: Done})
			return steps
		}

		col := current % cols
		row := current / cols
		for _, dir := range neighborDirs {
			nextCol := col + dir[0]
			nextRow := row + dir[1]
			if nextCol < 0 || nextCol >= cols || nextRow < 0 || nextRow >= rows {
				continue
			}
			next := nextRow*cols + nextCol
			if walls[next] || seen[next] {
				continue
			}
			seen[next] = true
			parent[next] = current
			queue = append(queue, next)
			steps = append(steps, Step{Kind: Discover, Index: next})
		}
	}

	steps = append(steps, Step{Kind: Done})
	return steps
}
