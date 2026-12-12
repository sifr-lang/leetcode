package main

func findClosestElements(arr []int, k, x int) []int {
	l, r := 0, len(arr)-1
	for r-l >= k {
		if x-arr[l] <= arr[r]-x {
			r--
		} else {
			l++
		}
	}
	return arr[l : r+1]
}
