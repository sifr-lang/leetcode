package main

import "math"

func increasingTriplet(nums []int) bool {
	first, second := math.MaxInt, math.MaxInt
	for _, x := range nums {
		if x <= first {
			first = x
		} else if x <= second {
			second = x
		} else {
			return true
		}
	}
	return false
}
