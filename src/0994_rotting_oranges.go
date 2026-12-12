package main

func orangesRotting(grid [][]int) int {
	var queue [][2]int
	fresh, time := 0, 0
	for i, row := range grid {
		for j, x := range row {
			switch x {
			case 1:
				fresh++
			case 2:
				queue = append(queue, [2]int{i, j})
			}
		}
	}
	for len(queue) > 0 && fresh > 0 {
		time++
		for range len(queue) {
			cell := queue[0]
			queue = queue[1:]
			for _, d := range [][2]int{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
				i, j := cell[0]+d[0], cell[1]+d[1]
				if i >= 0 && i < len(grid) && j >= 0 && j < len(grid[i]) && grid[i][j] == 1 {
					grid[i][j] = 2
					fresh--
					queue = append(queue, [2]int{i, j})
				}
			}
		}
	}
	if fresh > 0 {
		return -1
	}
	return time
}
