package main

import "slices"

func minimizeMax(nums []int, p int) int {
	slices.Sort(nums)
	low, high := 0, nums[len(nums)-1]-nums[0]
	for low < high {
		mid := (low + high) / 2
		count := 0
		for i := 1; i < len(nums); i++ {
			if nums[i]-nums[i-1] <= mid {
				count++
				i++
			}
		}
		if count >= p {
			high = mid
		} else {
			low = mid + 1
		}
	}
	return low
}
