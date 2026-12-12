package main

import (
	"maps"
	"slices"
)

func findAllPeople(n int, meetings [][]int, firstPerson int) []int {
	known := map[int]bool{0: true, firstPerson: true}
	byTime := map[int]map[int][]int{}
	for _, m := range meetings {
		a, b, t := m[0], m[1], m[2]
		if byTime[t] == nil {
			byTime[t] = map[int][]int{}
		}
		adj := byTime[t]
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
	for _, time := range slices.Sorted(maps.Keys(byTime)) {
		adj := byTime[time]
		seen := map[int]bool{}
		var visit func(int)
		visit = func(i int) {
			if seen[i] {
				return
			}
			seen[i], known[i] = true, true
			for _, j := range adj[i] {
				visit(j)
			}
		}
		for i := range adj {
			if known[i] {
				visit(i)
			}
		}
	}
	return slices.Sorted(maps.Keys(known))
}
