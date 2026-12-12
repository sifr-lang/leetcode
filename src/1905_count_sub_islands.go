package main

func countSubIslands(grid1, grid2 [][]int) int {
	seen := map[[2]int]bool{}
	var visit func(int, int) bool
	visit = func(i, j int) bool {
		p := [2]int{i, j}
		if i < 0 || i >= len(grid2) || j < 0 || j >= len(grid2[i]) || grid2[i][j] == 0 || seen[p] {
			return true
		}
		seen[p] = true
		valid := grid1[i][j] == 1
		// Always visit the entire island, even after finding a mismatch.
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if !visit(i+d[0], j+d[1]) {
				valid = false
			}
		}
		return valid
	}
	count := 0
	for i, row := range grid2 {
		for j, x := range row {
			if x == 1 && !seen[[2]int{i, j}] && visit(i, j) {
				count++
			}
		}
	}
	return count
}
