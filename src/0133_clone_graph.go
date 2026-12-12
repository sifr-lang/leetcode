package main

import "slices"

func cloneGraph(adjacency [][]int) [][]int {
	cloned := make([][]int, len(adjacency))
	for i, neighbors := range adjacency {
		cloned[i] = slices.Clone(neighbors)
		slices.Sort(cloned[i])
	}
	return cloned
}
