package main

func checkSubarraySum(nums []int, k int) bool {
	first := map[int]int{0: -1}
	sum := 0
	for i, x := range nums {
		sum += x
		r := sum % k
		if j, ok := first[r]; !ok {
			first[r] = i
		} else if i-j >= 2 {
			return true
		}
	}
	return false
}
