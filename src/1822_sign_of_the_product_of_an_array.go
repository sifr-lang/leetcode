package main

func arraySign(nums []int) int {
	sign := 1
	for _, x := range nums {
		if x == 0 {
			return 0
		}
		if x < 0 {
			sign = -sign
		}
	}
	return sign
}
