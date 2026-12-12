package main

func zeroFilledSubarray(nums []int) int {
	count := 0
	for i := 0; i < len(nums); i++ {
		start := i
		for i < len(nums) && nums[i] == 0 {
			i++
		}
		n := i - start
		count += n * (n + 1) / 2
	}
	return count
}
