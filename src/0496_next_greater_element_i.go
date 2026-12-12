package main

func nextGreaterElement(nums1, nums2 []int) []int {
	index := map[int]int{}
	for i, x := range nums1 {
		index[x] = i
	}
	result := make([]int, len(nums1))
	for i, x := range nums2 {
		if j, ok := index[x]; ok {
			result[j] = -1
			for _, next := range nums2[i+1:] {
				if next > x {
					result[j] = next
					break
				}
			}
		}
	}
	return result
}
