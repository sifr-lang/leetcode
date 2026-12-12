package main

func removeDuplicates(nums []int) int {
	skipped := 0
	for i := 1; i < len(nums); i++ {
		if nums[i] == nums[i-1] {
			skipped++
		} else {
			nums[i-skipped] = nums[i]
		}
	}
	return len(nums) - skipped
}
