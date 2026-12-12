package main

import "slices"

func makesquare(matchsticks []int) bool {
	total := 0
	for _, x := range matchsticks {
		total += x
	}
	if total%4 != 0 {
		return false
	}
	slices.Sort(matchsticks)
	slices.Reverse(matchsticks)
	var sides [4]int
	var place func(int) bool
	place = func(i int) bool {
		if i == len(matchsticks) {
			return true
		}
		for j := range sides {
			if sides[j]+matchsticks[i] <= total/4 {
				sides[j] += matchsticks[i]
				if place(i + 1) {
					return true
				}
				sides[j] -= matchsticks[i]
			}
		}
		return false
	}
	return place(0)
}
