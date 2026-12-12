package main

func maxProfit(prices []int) int {
	lowest, best := prices[0], 0
	for _, x := range prices[1:] {
		lowest = min(lowest, x)
		best = max(best, x-lowest)
	}
	return best
}
