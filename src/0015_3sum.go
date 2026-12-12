package main

import "slices"

func threeSum(nums []int) [][]int {
	slices.Sort(nums)
	var result [][]int
	for i, x := range nums {
		if i > 0 && nums[i-1] == x {
			continue
		}
		for l, r := i+1, len(nums)-1; l < r; {
			sum := x + nums[l] + nums[r]
			switch {
			case sum < 0:
				l++
			case sum > 0:
				r--
			default:
				result = append(result, []int{x, nums[l], nums[r]})
				l++
				r--
				for l < r && nums[l] == nums[l-1] {
					l++
				}
				for l < r && nums[r] == nums[r+1] {
					r--
				}
			}
		}
	}
	return result
}
