package main

import "slices"

func minJumps(arr []int) int {
	if len(arr) < 2 {
		return 0
	}
	positions := map[int][]int{}
	for i, x := range slices.Backward(arr) {
		positions[x] = append(positions[x], i)
	}
	seen := make([]bool, len(arr))
	seen[0] = true
	queue := []int{0}
	for steps := 1; len(queue) > 0; steps++ {
		for range len(queue) {
			i := queue[0]
			queue = queue[1:]
			next := append([]int{i - 1, i + 1}, positions[arr[i]]...)
			delete(positions, arr[i])
			for _, j := range next {
				if j < 0 || j >= len(arr) || seen[j] {
					continue
				}
				if j == len(arr)-1 {
					return steps
				}
				seen[j] = true
				queue = append(queue, j)
			}
		}
	}
	return -1
}
