package main

func maxScore(cardPoints []int, k int) int {
	score := 0
	for _, x := range cardPoints[:k] {
		score += x
	}
	best := score
	for i := 1; i <= k; i++ {
		score += cardPoints[len(cardPoints)-i] - cardPoints[k-i]
		best = max(best, score)
	}
	return best
}
