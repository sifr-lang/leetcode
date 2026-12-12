package main

func myPow(x float64, n int) float64 {
	if n == 0 {
		return 1
	}
	if n < 0 {
		return 1 / myPow(x, -n)
	}
	half := myPow(x*x, n/2)
	if n%2 != 0 {
		return x * half
	}
	return half
}
