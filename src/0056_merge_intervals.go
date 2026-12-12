package main

import (
	"cmp"
	"slices"
)

func merge(intervals [][]int) [][]int {
	slices.SortFunc(intervals, func(a, b []int) int { return cmp.Compare(a[0], b[0]) })
	var merged [][]int
	for _, v := range intervals {
		if len(merged) == 0 || v[0] > merged[len(merged)-1][1] {
			merged = append(merged, v)
		} else {
			last := merged[len(merged)-1]
			last[1] = max(last[1], v[1])
		}
	}
	return merged
}
