package main

import "slices"

func combine(n, k int) [][]int {
	var result [][]int
	var visit func(int, []int)
	visit = func(start int, path []int) {
		if len(path) == k {
			result = append(result, slices.Clone(path))
			return
		}
		for i := start; i <= n; i++ {
			visit(i+1, append(path, i))
		}
	}
	visit(1, nil)
	return result
}
