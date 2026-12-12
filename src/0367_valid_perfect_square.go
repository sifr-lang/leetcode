package main

func isPerfectSquare(num int) bool {
	for i := 1; i <= num; i++ {
		if i*i >= num {
			return i*i == num
		}
	}
	return false
}
