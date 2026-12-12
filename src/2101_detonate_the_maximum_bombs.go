package main

func maximumDetonation(bombs [][]int) int {
	graph := make([][]int, len(bombs))
	for i, a := range bombs {
		for j, b := range bombs {
			dx, dy := a[0]-b[0], a[1]-b[1]
			if i != j && dx*dx+dy*dy <= a[2]*a[2] {
				graph[i] = append(graph[i], j)
			}
		}
	}
	var visit func(int, []bool) int
	visit = func(i int, seen []bool) int {
		seen[i] = true
		count := 1
		for _, j := range graph[i] {
			if !seen[j] {
				count += visit(j, seen)
			}
		}
		return count
	}
	best := 0
	for i := range bombs {
		best = max(best, visit(i, make([]bool, len(bombs))))
	}
	return best
}
