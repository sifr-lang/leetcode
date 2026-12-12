package main

func rob(nums []int) int {
	prev, best := 0, 0
	for _, x := range nums {
		prev, best = best, max(best, prev+x)
	}
	return best
}
