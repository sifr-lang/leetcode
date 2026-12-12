package main

func closedIsland(grid [][]int) int {
	rows, cols := len(grid), len(grid[0])
	seen := map[[2]int]bool{}
	var flood func(int, int)
	flood = func(i, j int) {
		p := [2]int{i, j}
		if i < 0 || i >= rows || j < 0 || j >= cols || seen[p] || grid[i][j] == 1 {
			return
		}
		seen[p] = true
		grid[i][j] = 1
		flood(i+1, j)
		flood(i, j+1)
		flood(i-1, j)
		flood(i, j-1)
	}
	for i := range rows {
		flood(i, 0)
		flood(i, cols-1)
	}
	for j := range cols {
		flood(0, j)
		flood(rows-1, j)
	}
	count := 0
	for i, row := range grid {
		for j, x := range row {
			if x == 0 {
				flood(i, j)
				count++
			}
		}
	}
	return count
}
