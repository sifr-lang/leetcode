package main

import "slices"

func canPartitionKSubsets(nums []int, k int) bool {
	total := 0
	for _, x := range nums {
		total += x
	}
	if total%k != 0 {
		return false
	}
	slices.Sort(nums)
	slices.Reverse(nums)
	target := total / k
	used := make([]bool, len(nums))
	var visit func(int, int, int) bool
	visit = func(start, count, sum int) bool {
		if count == k {
			return true
		}
		if sum == target {
			return visit(0, count+1, 0)
		}
		for i := start; i < len(nums); i++ {
			if i > 0 && !used[i-1] && nums[i] == nums[i-1] {
				continue
			}
			if used[i] || sum+nums[i] > target {
				continue
			}
			used[i] = true
			if visit(i+1, count, sum+nums[i]) {
				return true
			}
			used[i] = false
		}
		return false
	}
	return visit(0, 0, 0)
}
