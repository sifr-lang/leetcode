package main

func numEnclaves(grid [][]int) int {
	m, n := len(grid), len(grid[0])
	var flood func(int, int)
	flood = func(i, j int) {
		if i < 0 || i >= m || j < 0 || j >= n || grid[i][j] == 0 {
			return
		}
		grid[i][j] = 0
		flood(i+1, j)
		flood(i-1, j)
		flood(i, j+1)
		flood(i, j-1)
	}
	for i := range m {
		flood(i, 0)
		flood(i, n-1)
	}
	for j := range n {
		flood(0, j)
		flood(m-1, j)
	}
	total := 0
	for _, row := range grid {
		for _, x := range row {
			total += x
		}
	}
	return total
}
