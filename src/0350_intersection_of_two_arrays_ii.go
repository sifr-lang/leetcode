package main

func intersect(nums1, nums2 []int) []int {
	a, b := map[int]int{}, map[int]int{}
	var order, result []int
	for _, x := range nums1 {
		if a[x] == 0 {
			order = append(order, x)
		}
		a[x]++
	}
	for _, x := range nums2 {
		b[x]++
	}
	for _, x := range order {
		for range min(a[x], b[x]) {
			result = append(result, x)
		}
	}
	return result
}
