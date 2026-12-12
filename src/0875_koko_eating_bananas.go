package main

import "slices"

func minEatingSpeed(piles []int, h int) int {
	l, r := 1, slices.Max(piles)
	for l < r {
		speed := (l + r) / 2
		hours := 0
		for _, pile := range piles {
			hours += (pile + speed - 1) / speed
		}
		if hours <= h {
			r = speed
		} else {
			l = speed + 1
		}
	}
	return l
}
