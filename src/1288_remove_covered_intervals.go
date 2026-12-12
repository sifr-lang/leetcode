package main

import (
	"cmp"
	"math"
	"slices"
)

func removeCoveredIntervals(intervals [][]int) int {
	slices.SortFunc(intervals, func(a, b []int) int { return cmp.Or(cmp.Compare(a[0], b[0]), cmp.Compare(b[1], a[1])) })
	count, end := 0, math.MinInt
	for _, v := range intervals {
		if v[1] > end {
			end = v[1]
			count++
		}
	}
	return count
}
