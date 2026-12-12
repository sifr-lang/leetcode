package main

import "cmp"

func maxTurbulenceSize(arr []int) int {
	left, best, prev := 0, 1, 0
	for i := 1; i < len(arr); i++ {
		direction := cmp.Compare(arr[i], arr[i-1])
		if direction == 0 {
			left = i
		} else if direction == prev {
			left = i - 1
		}
		best = max(best, i-left+1)
		prev = direction
	}
	return best
}
