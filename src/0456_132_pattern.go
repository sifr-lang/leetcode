package main

func find132pattern(nums []int) bool {
	type pair struct{ high, low int }
	var stack []pair
	low := nums[0]
	for _, x := range nums[1:] {
		for len(stack) > 0 && x >= stack[len(stack)-1].high {
			stack = stack[:len(stack)-1]
		}
		if len(stack) > 0 && x > stack[len(stack)-1].low {
			return true
		}
		stack = append(stack, pair{x, low})
		low = min(low, x)
	}
	return false
}
