package main

import "slices"

func subsets(nums []int) [][]int {
	result := make([][]int, 0, 1<<len(nums))
	var visit func(int, []int)
	visit = func(i int, path []int) {
		if i == len(nums) {
			result = append(result, slices.Clone(path))
			return
		}
		visit(i+1, append(path, nums[i]))
		visit(i+1, path)
	}
	visit(0, nil)
	return result
}
