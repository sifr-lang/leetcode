package main

func leastBricks(wall [][]int) int {
	edges := map[int]int{}
	best := 0
	for _, row := range wall {
		sum := 0
		for _, w := range row[:len(row)-1] {
			sum += w
			edges[sum]++
			best = max(best, edges[sum])
		}
	}
	return len(wall) - best
}
