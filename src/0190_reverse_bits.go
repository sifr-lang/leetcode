package main

func reverseBits(x int) int {
	result := 0
	for range 32 {
		result = result<<1 | x&1
		x >>= 1
	}
	return result
}
