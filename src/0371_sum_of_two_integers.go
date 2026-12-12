package main

func getSum(a, b int) int {
	carry := (a & b) << 1
	if carry == 0 {
		return a ^ b
	}
	return getSum(a^b, carry)
}
