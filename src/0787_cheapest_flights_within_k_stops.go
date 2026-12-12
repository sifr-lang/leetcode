package main

import (
	"math"
	"slices"
)

func findCheapestPrice(n int, flights [][]int, src, dst, k int) int {
	prices := make([]int, n)
	for i := range prices {
		prices[i] = math.MaxInt
	}
	prices[src] = 0
	for range k + 1 {
		next := slices.Clone(prices)
		for _, f := range flights {
			a, b, cost := f[0], f[1], f[2]
			if prices[a] != math.MaxInt {
				next[b] = min(next[b], prices[a]+cost)
			}
		}
		prices = next
	}
	if prices[dst] == math.MaxInt {
		return -1
	}
	return prices[dst]
}
