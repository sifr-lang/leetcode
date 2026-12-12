package main

func numOfSubarrays(arr []int, k, threshold int) int {
	target := k * threshold
	count, sum := 0, 0
	for i, x := range arr {
		sum += x
		if i >= k {
			sum -= arr[i-k]
		}
		if i+1 >= k && sum >= target {
			count++
		}
	}
	return count
}
