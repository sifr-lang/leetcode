package main

import "slices"

func combinationSum(candidates []int, target int) [][]int {
	var result [][]int
	var visit func([]int, []int)
	visit = func(choices, path []int) {
		sum := 0
		for _, v := range path {
			sum += v
		}
		if sum == target {
			result = append(result, slices.Clone(path))
			return
		}
		if sum > target {
			return
		}
		for i, x := range choices {
			visit(choices[i:], append(path, x))
		}
	}
	visit(candidates, nil)
	return result
}
