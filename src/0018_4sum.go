package main

import "slices"

func fourSum(nums []int, target int) [][]int {
	slices.Sort(nums)
	var result [][]int
	for i, a := range nums {
		if i > 0 && nums[i-1] == a {
			continue
		}
		for j := i + 1; j < len(nums); j++ {
			if j > i+1 && nums[j] == nums[j-1] {
				continue
			}
			for l, r := j+1, len(nums)-1; l < r; {
				sum := a + nums[j] + nums[l] + nums[r]
				switch {
				case sum < target:
					l++
				case sum > target:
					r--
				default:
					result = append(result, []int{a, nums[j], nums[l], nums[r]})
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
	}
	return result
}
