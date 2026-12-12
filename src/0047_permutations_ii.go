package main

import (
	"maps"
	"slices"
)

func permuteUnique(nums []int) [][]int {
	counts := map[int]int{}
	for _, x := range nums {
		counts[x]++
	}
	keys := slices.Sorted(maps.Keys(counts))
	var result [][]int
	var visit func([]int)
	visit = func(path []int) {
		if len(path) == len(nums) {
			result = append(result, slices.Clone(path))
			return
		}
		for _, x := range keys {
			if counts[x] > 0 {
				counts[x]--
				visit(append(path, x))
				counts[x]++
			}
		}
	}
	visit(nil)
	return result
}
