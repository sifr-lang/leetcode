package main

import (
	"cmp"
	"slices"
)

func minMeetingRooms(intervals [][]int) int {
	type event struct{ time, delta int }
	events := make([]event, 0, 2*len(intervals))
	for _, v := range intervals {
		events = append(events, event{v[0], 1}, event{v[1], -1})
	}
	// End a meeting before starting another at the same time.
	slices.SortFunc(events, func(a, b event) int { return cmp.Or(cmp.Compare(a.time, b.time), cmp.Compare(a.delta, b.delta)) })
	count, best := 0, 0
	for _, e := range events {
		count += e.delta
		best = max(best, count)
	}
	return best
}
