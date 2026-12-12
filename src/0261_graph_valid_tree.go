package main

func validTree(n int, edges [][]int) bool {
	adj := make([][]int, n)
	for _, edge := range edges {
		a, b := edge[0], edge[1]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	seen := map[int]bool{}
	var visit func(int, int) bool
	visit = func(node, parent int) bool {
		if seen[node] {
			return false
		}
		seen[node] = true
		for _, next := range adj[node] {
			if next != parent && !visit(next, node) {
				return false
			}
		}
		return true
	}
	return n == 0 || visit(0, -1) && len(seen) == n
}
