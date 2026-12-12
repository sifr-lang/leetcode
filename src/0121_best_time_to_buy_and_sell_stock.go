package main

func maxProfit(prices []int) int {
	buy, best := 0, 0
	for sell, price := range prices {
		if price <= prices[buy] {
			buy = sell
		} else {
			best = max(best, price-prices[buy])
		}
	}
	return best
}
