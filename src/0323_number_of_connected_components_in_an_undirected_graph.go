package main

func countComponents(n int, edges [][]int) int {
	parent := map[int]int{}
	find := func(x int) int {
		if _, ok := parent[x]; !ok {
			parent[x] = x
		}
		for x != parent[x] {
			parent[x] = parent[parent[x]]
			x = parent[x]
		}
		return x
	}
	for _, edge := range edges {
		a, b := find(edge[0]), find(edge[1])
		parent[b] = a
	}
	roots := map[int]bool{}
	for i := range n {
		roots[find(i)] = true
	}
	return len(roots)
}
