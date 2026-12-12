package main

func countVowelPermutation(n int) int {
	if n < 1 {
		return 0
	}
	const mod = 1_000_000_007
	a, e, i, o, u := 1, 1, 1, 1, 1
	for range n - 1 {
		a, e, i, o, u = (e+i+u)%mod, (a+i)%mod, (e+o)%mod, i, (i+o)%mod
	}
	return (a + e + i + o + u) % mod
}
