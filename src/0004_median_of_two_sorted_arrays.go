package main

import "math"

func findMedianSortedArrays(a, b []int) float64 {
	if len(a) > len(b) {
		a, b = b, a
	}
	total := len(a) + len(b)
	for lo, hi := 0, len(a); lo <= hi; {
		i := (lo + hi) / 2
		j := total/2 - i
		al, ar, bl, br := math.MinInt, math.MaxInt, math.MinInt, math.MaxInt
		if i > 0 {
			al = a[i-1]
		}
		if j > 0 {
			bl = b[j-1]
		}
		if i < len(a) {
			ar = a[i]
		}
		if j < len(b) {
			br = b[j]
		}
		if al > br {
			hi = i - 1
		} else if bl > ar {
			lo = i + 1
		} else if total%2 == 1 {
			return float64(min(ar, br))
		} else {
			return (float64(max(al, bl)) + float64(min(ar, br))) / 2
		}
	}
	panic("unsorted inputs")
}
