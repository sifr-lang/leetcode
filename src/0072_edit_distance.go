package main

func minDistance(a, b string) int {
	prev := make([]int, len(a)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := range len(b) {
		row := make([]int, len(prev))
		row[0] = i + 1
		for j := range len(a) {
			if a[j] == b[i] {
				row[j+1] = prev[j]
			} else {
				row[j+1] = 1 + min(prev[j], prev[j+1], row[j])
			}
		}
		prev = row
	}
	return prev[len(a)]
}
