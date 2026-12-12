package main

import "slices"

func sortList(head *ListNode) *ListNode {
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Val)
	}
	mergeSort(values)
	var result *ListNode
	for _, v := range slices.Backward(values) {
		result = &ListNode{v, result}
	}
	return result
}

func mergeSort(nums []int) {
	if len(nums) < 2 {
		return
	}
	mid := len(nums) / 2
	left, right := nums[:mid], nums[mid:]
	mergeSort(left)
	mergeSort(right)
	merged := make([]int, 0, len(nums))
	for len(left) > 0 && len(right) > 0 {
		if left[0] <= right[0] {
			merged = append(merged, left[0])
			left = left[1:]
		} else {
			merged = append(merged, right[0])
			right = right[1:]
		}
	}
	merged = append(merged, left...)
	merged = append(merged, right...)
	copy(nums, merged)
}
