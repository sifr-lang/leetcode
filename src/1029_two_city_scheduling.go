package main

import (
	"cmp"
	"slices"
)

func twoCitySchedCost(costs [][]int) int {
	slices.SortFunc(costs, func(a, b []int) int { return cmp.Compare(a[1]-a[0], b[1]-b[0]) })
	total := 0
	n := len(costs) / 2
	for i := range n {
		total += costs[i][1] + costs[n+i][0]
	}
	return total
}
