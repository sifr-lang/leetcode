package main

func checkPossibility(nums []int) bool {
	changed := false
	for i := 0; i+1 < len(nums); i++ {
		if nums[i] <= nums[i+1] {
			continue
		}
		if changed {
			return false
		}
		changed = true
		if i == 0 || nums[i-1] <= nums[i+1] {
			nums[i] = nums[i+1]
		} else {
			nums[i+1] = nums[i]
		}
	}
	return true
}
