package main

import "slices"

func numSubseq(nums []int, target int) int {
	const mod = 1_000_000_007
	slices.Sort(nums)
	powers := make([]int, len(nums))
	powers[0] = 1
	for i := 1; i < len(nums); i++ {
		powers[i] = powers[i-1] * 2 % mod
	}
	count := 0
	for l, r := 0, len(nums)-1; l <= r; {
		if nums[l]+nums[r] > target {
			r--
		} else {
			count = (count + powers[r-l]) % mod
			l++
		}
	}
	return count
}
