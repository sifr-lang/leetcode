package main

func mySqrt(x int) int {
	l, r := 0, x
	for l <= r {
		m := l + (r-l)/2
		if m == 0 || m <= x/m {
			l = m + 1
		} else {
			r = m - 1
		}
	}
	return r
}
