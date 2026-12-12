package main

func maxNumberOfBalloons(text string) int {
	counts, need := map[rune]int{}, map[rune]int{}
	for _, c := range text {
		counts[c]++
	}
	for _, c := range "balloon" {
		need[c]++
	}
	result := len(text)
	for c, n := range need {
		result = min(result, counts[c]/n)
	}
	return result
}
