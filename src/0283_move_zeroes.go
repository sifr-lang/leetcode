package main

func moveZeroes(nums []int) {
	left := 0
	for i, x := range nums {
		if x != 0 {
			nums[left], nums[i] = nums[i], nums[left]
			left++
		}
	}
}
