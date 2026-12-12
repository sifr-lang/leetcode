package main

func countBits(n int) []int {
	result := make([]int, n+1)
	for i := range result {
		for x := i; x != 0; x &= x - 1 {
			result[i]++
		}
	}
	return result
}
