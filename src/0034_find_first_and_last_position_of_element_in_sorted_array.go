package main

func searchRange(nums []int, target int) []int {
	find := func(left bool) int {
		index := -1
		for l, r := 0, len(nums); l < r; {
			m := (l + r) / 2
			if nums[m] == target {
				index = m
			}
			if nums[m] > target || left && nums[m] == target {
				r = m
			} else {
				l = m + 1
			}
		}
		return index
	}
	return []int{find(true), find(false)}
}
