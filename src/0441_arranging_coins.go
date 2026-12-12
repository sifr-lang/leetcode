package main

func arrangeCoins(n int) int {
	l, r := 1, n
	for l <= r {
		mid := l + (r-l)/2
		if mid*(mid+1)/2 <= n {
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	return r
}
