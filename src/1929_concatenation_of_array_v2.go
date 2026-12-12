package main

func getConcatenation(nums []int) []int {
	result := make([]int, 0, 2*len(nums))
	for range 2 {
		result = append(result, nums...)
	}
	return result
}
