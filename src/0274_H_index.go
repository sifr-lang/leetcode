package main

import "slices"

func hIndex(citations []int) int {
	slices.Sort(citations)
	for i, c := range citations {
		if c >= len(citations)-i {
			return len(citations) - i
		}
	}
	return 0
}
