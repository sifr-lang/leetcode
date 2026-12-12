package main

func isHappy(n int) bool {
	for n > 0 {
		sum := 0
		for ; n > 0; n /= 10 {
			digit := n % 10
			sum += digit * digit
		}
		if sum == 1 || sum == 4 {
			return sum == 1
		}
		n = sum
	}
	return false
}
