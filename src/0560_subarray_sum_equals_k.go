package main

func subarraySum(nums []int, k int) int {
	counts := map[int]int{0: 1}
	sum, result := 0, 0
	for _, x := range nums {
		sum += x
		result += counts[sum-k]
		counts[sum]++
	}
	return result
}
