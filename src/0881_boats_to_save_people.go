package main

import "slices"

func numRescueBoats(people []int, limit int) int {
	slices.Sort(people)
	boats := 0
	for l, r := 0, len(people)-1; l <= r; r-- {
		if people[l]+people[r] <= limit {
			l++
		}
		boats++
	}
	return boats
}
