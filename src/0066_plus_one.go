package main

func plusOne(digits []int) []int {
	carry := 1
	for i := len(digits) - 1; i >= 0; i-- {
		sum := digits[i] + carry
		digits[i], carry = sum%10, sum/10
	}
	if carry != 0 {
		return append([]int{carry}, digits...)
	}
	return digits
}
