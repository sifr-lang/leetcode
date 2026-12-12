package main

import "slices"

func finalPrices(prices []int) []int {
	var stack []int
	result := make([]int, len(prices))
	for i, price := range slices.Backward(prices) {
		for len(stack) > 0 && stack[len(stack)-1] > price {
			stack = stack[:len(stack)-1]
		}
		result[i] = price
		if len(stack) > 0 {
			result[i] -= stack[len(stack)-1]
		}
		stack = append(stack, price)
	}
	return result
}
