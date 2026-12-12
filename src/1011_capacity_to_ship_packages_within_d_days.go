package main

import "slices"

func shipWithinDays(weights []int, days int) int {
	low, high := slices.Max(weights), 0
	for _, x := range weights {
		high += x
	}
	for low < high {
		capacity := (low + high) / 2
		ships, load := 1, 0
		for _, w := range weights {
			if load+w > capacity {
				ships++
				load = 0
			}
			load += w
		}
		if ships > days {
			low = capacity + 1
		} else {
			high = capacity
		}
	}
	return low
}
