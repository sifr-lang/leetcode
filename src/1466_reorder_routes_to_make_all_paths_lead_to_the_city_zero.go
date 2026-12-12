package main

func minReorder(n int, connections [][]int) int {
	edges := map[[2]int]bool{}
	adj := make([][]int, n)
	for _, e := range connections {
		a, b := e[0], e[1]
		edges[[2]int{a, b}] = true
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	seen := make([]bool, n)
	changes := 0
	var visit func(int)
	visit = func(i int) {
		seen[i] = true
		for _, j := range adj[i] {
			if seen[j] {
				continue
			}
			if !edges[[2]int{j, i}] {
				changes++
			}
			visit(j)
		}
	}
	visit(0)
	return changes
}
