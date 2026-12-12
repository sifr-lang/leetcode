package main

import (
	"cmp"
	"math"
	"slices"
)

func findCriticalAndPseudoCriticalEdges(n int, edges [][]int) [][]int {
	type edge struct{ u, v, weight, id int }
	sorted := make([]edge, len(edges))
	for i, e := range edges {
		sorted[i] = edge{e[0], e[1], e[2], i}
	}
	slices.SortStableFunc(sorted, func(a, b edge) int { return cmp.Compare(a.weight, b.weight) })
	// Run Kruskal with one edge omitted or forced into the tree.
	weight := func(skip int, force *edge) int {
		parent, size := make([]int, n), make([]int, n)
		for i := range n {
			parent[i], size[i] = i, 1
		}
		find := func(x int) int {
			for x != parent[x] {
				parent[x] = parent[parent[x]]
				x = parent[x]
			}
			return x
		}
		total := 0
		add := func(e edge) {
			a, b := find(e.u), find(e.v)
			if a == b {
				return
			}
			if size[a] > size[b] {
				a, b = b, a
			}
			parent[a] = b
			size[b] += size[a]
			total += e.weight
		}
		if force != nil {
			add(*force)
		}
		for _, e := range sorted {
			if e.id != skip {
				add(e)
			}
		}
		if slices.Max(size) != n {
			return math.MaxInt
		}
		return total
	}
	base := weight(-1, nil)
	var critical, pseudo []int
	for _, e := range sorted {
		if weight(e.id, nil) > base {
			critical = append(critical, e.id)
		} else if weight(-1, &e) == base {
			pseudo = append(pseudo, e.id)
		}
	}
	return [][]int{critical, pseudo}
}
