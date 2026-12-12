package main

func insert(intervals [][]int, added []int) [][]int {
	result := make([][]int, 0, len(intervals)+1)
	left, right := added[0], added[1]
	for i, v := range intervals {
		if right < v[0] {
			result = append(result, []int{left, right})
			return append(result, intervals[i:]...)
		}
		if left > v[1] {
			result = append(result, v)
		} else {
			left, right = min(left, v[0]), max(right, v[1])
		}
	}
	return append(result, []int{left, right})
}
