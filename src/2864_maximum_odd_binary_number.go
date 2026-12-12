package main

func maximumOddBinaryNumber(s string) string {
	digits := []byte(s)
	left := 0
	for i, c := range digits {
		if c == '1' {
			digits[i], digits[left] = digits[left], digits[i]
			left++
		}
	}
	last := len(digits) - 1
	digits[left-1], digits[last] = digits[last], digits[left-1]
	return string(digits)
}
