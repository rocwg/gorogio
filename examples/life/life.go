package main

const (
	lifeCols        = 44
	lifeRows        = 28
	lifeGenerations = 40
	noCell          = -1
)

// LifeStep 描述一代生命游戏的演化结果。
//
// 算法层只产生每一代的新生与消散格子，不关心如何绘制与回放。
type LifeStep struct {
	Generation int
	Born       []int
	Died       []int
}

var (
	pulsarPattern = []string{
		"..OOO...OOO..",
		".............",
		"O....O.O....O",
		"O....O.O....O",
		"O....O.O....O",
		"..OOO...OOO..",
		".............",
		"..OOO...OOO..",
		"O....O.O....O",
		"O....O.O....O",
		"O....O.O....O",
		".............",
		"..OOO...OOO..",
	}

	gliderDownRightPattern = []string{
		".O.",
		"..O",
		"OOO",
	}

	gliderDownLeftPattern = []string{
		".O.",
		"O..",
		"OOO",
	}
)

// defaultLifeBoard 返回内置的初始图案：中央脉冲星与两侧滑翔机。
func defaultLifeBoard() []bool {
	cells := make([]bool, lifeCols*lifeRows)
	placeLifePattern(cells, lifeCols, lifeRows, 7, 15, pulsarPattern)
	placeLifePattern(cells, lifeCols, lifeRows, 12, 1, gliderDownRightPattern)
	placeLifePattern(cells, lifeCols, lifeRows, 12, 40, gliderDownLeftPattern)
	return cells
}

func placeLifePattern(cells []bool, cols, rows, top, left int, pattern []string) {
	for row, line := range pattern {
		for col := 0; col < len(line); col++ {
			if line[col] != 'O' {
				continue
			}
			r, c := top+row, left+col
			if r < 0 || r >= rows || c < 0 || c >= cols {
				continue
			}
			cells[r*cols+c] = true
		}
	}
}

// LifeSteps 为固定尺寸的生命游戏棋盘生成有限代步骤序列。
func LifeSteps(initial []bool) []LifeStep {
	return lifeSteps(lifeCols, lifeRows, initial, lifeGenerations)
}

// lifeSteps 按有限边界（棋盘外视为死亡）演化 generations 代。
//
// 不修改 initial；输入无效或 generations <= 0 时返回 nil。
func lifeSteps(cols, rows int, initial []bool, generations int) []LifeStep {
	if cols <= 0 || rows <= 0 || len(initial) != cols*rows || generations <= 0 {
		return nil
	}

	cells := append([]bool(nil), initial...)
	steps := make([]LifeStep, 0, generations)
	for generation := 1; generation <= generations; generation++ {
		next, born, died := nextLifeGeneration(cells, cols, rows)
		steps = append(steps, LifeStep{
			Generation: generation,
			Born:       born,
			Died:       died,
		})
		cells = next
	}
	return steps
}

func nextLifeGeneration(cells []bool, cols, rows int) (next []bool, born, died []int) {
	next = make([]bool, len(cells))
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			index := row*cols + col
			neighbors := 0
			for dr := -1; dr <= 1; dr++ {
				for dc := -1; dc <= 1; dc++ {
					if dr == 0 && dc == 0 {
						continue
					}
					r, c := row+dr, col+dc
					if r < 0 || r >= rows || c < 0 || c >= cols {
						continue
					}
					if cells[r*cols+c] {
						neighbors++
					}
				}
			}

			alive := cells[index]
			if alive && (neighbors == 2 || neighbors == 3) {
				next[index] = true
				continue
			}
			if !alive && neighbors == 3 {
				next[index] = true
				born = append(born, index)
				continue
			}
			if alive {
				died = append(died, index)
			}
		}
	}
	return next, born, died
}
