package main

func intersection(nums1, nums2 []int) []int {
	seen := map[int]bool{}
	for _, x := range nums1 {
		seen[x] = true
	}
	var result []int
	for _, x := range nums2 {
		if seen[x] {
			result = append(result, x)
			delete(seen, x)
		}
	}
	return result
}
