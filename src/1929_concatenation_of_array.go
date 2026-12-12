package main

func getConcatenation(nums []int) []int {
	out := make([]int, 2*len(nums))
	copy(out, nums)
	copy(out[len(nums):], nums)
	return out
}
