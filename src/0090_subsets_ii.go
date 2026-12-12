package main

import "slices"

func subsetsWithDup(nums []int) [][]int {
	slices.Sort(nums)
	var result [][]int
	var visit func(int, []int)
	visit = func(i int, path []int) {
		if i == len(nums) {
			result = append(result, slices.Clone(path))
			return
		}
		visit(i+1, append(path, nums[i]))
		for i+1 < len(nums) && nums[i] == nums[i+1] {
			i++
		}
		visit(i+1, path)
	}
	visit(0, nil)
	return result
}
