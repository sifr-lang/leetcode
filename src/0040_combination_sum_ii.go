package main

import "slices"

func combinationSum2(candidates []int, target int) [][]int {
	slices.Sort(candidates)
	var result [][]int
	var visit func(int, int, []int)
	visit = func(start, remaining int, path []int) {
		if remaining == 0 {
			result = append(result, slices.Clone(path))
			return
		}
		for i := start; i < len(candidates); i++ {
			x := candidates[i]
			if x > remaining {
				break
			}
			if i > start && x == candidates[i-1] {
				continue
			}
			visit(i+1, remaining-x, append(path, x))
		}
	}
	visit(0, target, nil)
	return result
}
