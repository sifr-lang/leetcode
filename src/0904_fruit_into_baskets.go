package main

func totalFruit(fruits []int) int {
	counts := map[int]int{}
	left, best := 0, 0
	for right, x := range fruits {
		counts[x]++
		for len(counts) > 2 {
			y := fruits[left]
			counts[y]--
			if counts[y] == 0 {
				delete(counts, y)
			}
			left++
		}
		best = max(best, right-left+1)
	}
	return best
}
