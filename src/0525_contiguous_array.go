package main

func findMaxLength(nums []int) int {
	first := map[int]int{0: -1}
	diff, best := 0, 0
	for i, x := range nums {
		if x == 0 {
			diff--
		} else {
			diff++
		}
		if j, ok := first[diff]; ok {
			best = max(best, i-j)
		} else {
			first[diff] = i
		}
	}
	return best
}
