package main

import "slices"

func topKFrequent(nums []int, k int) []int {
	counts := map[int]int{}
	var order []int
	for _, x := range nums {
		if counts[x] == 0 {
			order = append(order, x)
		}
		counts[x]++
	}
	buckets := make([][]int, len(nums)+1)
	for _, x := range order {
		n := counts[x]
		buckets[n] = append(buckets[n], x)
	}
	var result []int
	for _, bucket := range slices.Backward(buckets) {
		result = append(result, bucket...)
		if len(result) >= k {
			return result[:k]
		}
	}
	return result
}
