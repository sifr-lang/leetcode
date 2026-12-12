package main

func partitionLabels(s string) []int {
	last := map[byte]int{}
	for i := range len(s) {
		last[s[i]] = i
	}
	var result []int
	start, end := 0, 0
	for i := range len(s) {
		end = max(end, last[s[i]])
		if i == end {
			result = append(result, i-start+1)
			start = i + 1
		}
	}
	return result
}
