package main

func maxProduct(nums []int) int {
	first, second := 0, 0
	for _, x := range nums {
		if x > first {
			first, second = x, first
		} else {
			second = max(second, x)
		}
	}
	return (first - 1) * (second - 1)
}
