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

// validTreeDSU mirrors the second implementation exercised by the Python examples.
func validTreeDSU(n int, edges [][]int) bool {
	if n == 0 {
		return true
	}
	parent, rank := make([]int, n), make([]int, n)
	for i := range parent {
		parent[i] = i
	}
	find := func(i int) int {
		for i != parent[i] {
			parent[i] = parent[parent[i]]
			i = parent[i]
		}
		return i
	}
	components := n
	for _, edge := range edges {
		a, b := find(edge[0]), find(edge[1])
		if a == b {
			return false
		}
		if rank[a] < rank[b] {
			a, b = b, a
		}
		parent[b] = a
		if rank[a] == rank[b] {
			rank[a]++
		}
		components--
	}
	return components == 1
}
