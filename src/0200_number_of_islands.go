package main

func numIslands(grid [][]byte) int {
	var flood func(int, int)
	flood = func(i, j int) {
		if i < 0 || i >= len(grid) || j < 0 || j >= len(grid[i]) || grid[i][j] == '0' {
			return
		}
		grid[i][j] = '0'
		flood(i-1, j)
		flood(i+1, j)
		flood(i, j-1)
		flood(i, j+1)
	}
	count := 0
	for i, row := range grid {
		for j, c := range row {
			if c == '1' {
				count++
				flood(i, j)
			}
		}
	}
	return count
}
