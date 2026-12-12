package main

import "slices"

func minMeetingRooms(intervals [][]int) int {
	starts, ends := make([]int, len(intervals)), make([]int, len(intervals))
	for i, v := range intervals {
		starts[i], ends[i] = v[0], v[1]
	}
	slices.Sort(starts)
	slices.Sort(ends)
	active, peak := 0, 0
	for i, j := 0, 0; i < len(starts); {
		if starts[i] < ends[j] {
			active++
			i++
		} else {
			active--
			j++
		}
		peak = max(peak, active)
	}
	return peak
}
