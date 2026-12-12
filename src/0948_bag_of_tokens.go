package main

import "slices"

func bagOfTokensScore(tokens []int, power int) int {
	slices.Sort(tokens)
	score, best := 0, 0
	for l, r := 0, len(tokens)-1; l <= r; {
		if power >= tokens[l] {
			power -= tokens[l]
			score++
			l++
			best = max(best, score)
		} else if score > 0 {
			power += tokens[r]
			score--
			r--
		} else {
			break
		}
	}
	return best
}
