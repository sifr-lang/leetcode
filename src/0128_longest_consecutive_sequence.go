package main

func longestConsecutive(nums []int) int {
	set := make(map[int]bool, len(nums))
	for _, x := range nums {
		set[x] = true
	}
	best := 0
	for x := range set {
		if set[x-1] {
			continue
		}
		end := x + 1
		for set[end] {
			end++
		}
		best = max(best, end-x)
	}
	return best
}
