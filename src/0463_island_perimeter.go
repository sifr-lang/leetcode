package main

func islandPerimeter(grid [][]int) int {
	seen := map[[2]int]bool{}
	var visit func(int, int) int
	visit = func(i, j int) int {
		if i < 0 || i >= len(grid) || j < 0 || j >= len(grid[i]) || grid[i][j] == 0 {
			return 1
		}
		p := [2]int{i, j}
		if seen[p] {
			return 0
		}
		seen[p] = true
		return visit(i+1, j) + visit(i-1, j) + visit(i, j+1) + visit(i, j-1)
	}
	for i, row := range grid {
		for j, x := range row {
			if x == 1 {
				return visit(i, j)
			}
		}
	}
	return 0
}
