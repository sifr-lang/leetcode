package main

func maxSlidingWindow(nums []int, k int) []int {
	var queue, result []int
	for i, x := range nums {
		for len(queue) > 0 && nums[queue[len(queue)-1]] < x {
			queue = queue[:len(queue)-1]
		}
		queue = append(queue, i)
		if queue[0] <= i-k {
			queue = queue[1:]
		}
		if i >= k-1 {
			result = append(result, nums[queue[0]])
		}
	}
	return result
}
