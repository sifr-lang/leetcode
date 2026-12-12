package main

import "slices"

func findMinArrowShots(points [][]int) int {
	slices.SortFunc(points, slices.Compare[[]int])
	arrows, end := 1, points[0][1]
	for _, p := range points[1:] {
		if p[0] > end {
			arrows++
			end = p[1]
		} else {
			end = min(end, p[1])
		}
	}
	return arrows
}
