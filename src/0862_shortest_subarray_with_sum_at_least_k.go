package main

func shortestSubarray(nums []int, k int) int {
	prefix := make([]int, len(nums)+1)
	for i, x := range nums {
		prefix[i+1] = prefix[i] + x
	}
	best := len(prefix)
	var queue []int
	for i, sum := range prefix {
		for len(queue) > 0 && sum-prefix[queue[0]] >= k {
			best = min(best, i-queue[0])
			queue = queue[1:]
		}
		for len(queue) > 0 && prefix[queue[len(queue)-1]] >= sum {
			queue = queue[:len(queue)-1]
		}
		queue = append(queue, i)
	}
	if best == len(prefix) {
		return -1
	}
	return best
}
