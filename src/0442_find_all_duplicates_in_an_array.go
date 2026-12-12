package main

func findDuplicates(nums []int) []int {
	var duplicates []int
	for _, x := range nums {
		if x < 0 {
			x = -x
		}
		if nums[x-1] < 0 {
			duplicates = append(duplicates, x)
		} else {
			nums[x-1] *= -1
		}
	}
	return duplicates
}
