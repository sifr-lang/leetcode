package main

func maxAreaOfIsland(grid [][]int) int {
	var area func(int, int) int
	area = func(i, j int) int {
		if i < 0 || i >= len(grid) || j < 0 || j >= len(grid[i]) || grid[i][j] == 0 {
			return 0
		}
		grid[i][j] = 0
		return 1 + area(i-1, j) + area(i+1, j) + area(i, j-1) + area(i, j+1)
	}
	best := 0
	for i, row := range grid {
		for j := range row {
			best = max(best, area(i, j))
		}
	}
	return best
}
