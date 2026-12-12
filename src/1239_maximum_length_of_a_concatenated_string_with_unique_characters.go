package main

import "math/bits"

func maxLength(arr []string) int {
	masks := []uint{0}
	best := 0
words:
	for _, word := range arr {
		var mask uint
		for _, c := range word {
			bit := uint(1) << (c - 'a')
			if mask&bit != 0 {
				continue words
			}
			mask |= bit
		}
		for _, prev := range masks {
			if prev&mask == 0 {
				masks = append(masks, prev|mask)
				best = max(best, bits.OnesCount(prev|mask))
			}
		}
	}
	return best
}
