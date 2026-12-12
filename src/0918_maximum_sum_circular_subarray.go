package main

func maxSubarraySumCircular(nums []int) int {
	high, low := nums[0], nums[0]
	largest, smallest, total := 0, 0, 0
	for _, x := range nums {
		total += x
		largest = max(largest+x, x)
		smallest = min(smallest+x, x)
		high = max(high, largest)
		low = min(low, smallest)
	}
	if high < 0 {
		return high
	}
	return max(high, total-low)
}
