package main

func findLeastNumOfUniqueInts(arr []int, k int) int {
	counts := map[int]int{}
	for _, x := range arr {
		counts[x]++
	}
	buckets := make([]int, len(arr)+1)
	for _, freq := range counts {
		buckets[freq]++
	}
	left := len(counts)
	for freq := 1; freq < len(buckets) && k > 0; freq++ {
		remove := min(k/freq, buckets[freq])
		left -= remove
		k -= remove * freq
	}
	return left
}
