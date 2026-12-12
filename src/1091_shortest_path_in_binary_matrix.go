package main

func shortestPathBinaryMatrix(grid [][]int) int {
	n := len(grid)
	if grid[0][0] != 0 {
		return -1
	}
	type cell struct{ i, j int }
	queue := []cell{{0, 0}}
	seen := map[cell]bool{{0, 0}: true}
	for length := 1; len(queue) > 0; length++ {
		for range len(queue) {
			p := queue[0]
			queue = queue[1:]
			if p.i == n-1 && p.j == n-1 {
				return length
			}
			for i := max(0, p.i-1); i <= min(n-1, p.i+1); i++ {
				for j := max(0, p.j-1); j <= min(n-1, p.j+1); j++ {
					next := cell{i, j}
					if grid[i][j] == 0 && !seen[next] {
						seen[next] = true
						queue = append(queue, next)
					}
				}
			}
		}
	}
	return -1
}
