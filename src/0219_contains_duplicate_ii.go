package main

func containsNearbyDuplicate(nums []int, k int) bool {
	window := map[int]bool{}
	for i, x := range nums {
		if i > k {
			delete(window, nums[i-k-1])
		}
		if window[x] {
			return true
		}
		window[x] = true
	}
	return false
}
