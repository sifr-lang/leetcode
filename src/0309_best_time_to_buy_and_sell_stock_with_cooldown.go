package main

func maxProfit(prices []int) int {
	sell, rest := 0, 0
	for i := 1; i < len(prices); i++ {
		sell, rest = max(sell+prices[i]-prices[i-1], rest), max(sell, rest)
	}
	return max(sell, rest)
}
