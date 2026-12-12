package main

import (
	"cmp"
	"slices"
)

func eraseOverlapIntervals(intervals [][]int) int {
	slices.SortFunc(intervals, func(a, b []int) int { return cmp.Compare(a[0], b[0]) })
	end, removed := intervals[0][1], 0
	for _, v := range intervals[1:] {
		if v[0] < end {
			removed++
			end = min(end, v[1])
		} else {
			end = v[1]
		}
	}
	return removed
}
