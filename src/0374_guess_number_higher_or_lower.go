package main

import "cmp"

func guessNumber(n int) int {
	for l, r := 1, n; l <= r; {
		mid := l + (r-l)/2
		switch guess(mid) {
		case 1:
			l = mid + 1
		case -1:
			r = mid - 1
		default:
			return mid
		}
	}
	return -1
}

// Match the fixed pick in the corpus.
func guess(n int) int { return cmp.Compare(6, n) }
