package main

import "slices"

func candy(ratings []int) int {
	candies := make([]int, len(ratings))
	for i, x := range ratings {
		candies[i] = 1
		if i > 0 && x > ratings[i-1] {
			candies[i] = candies[i-1] + 1
		}
	}
	total := 0
	for i, x := range slices.Backward(ratings) {
		if i+1 < len(ratings) && x > ratings[i+1] {
			candies[i] = max(candies[i], candies[i+1]+1)
		}
		total += candies[i]
	}
	return total
}
