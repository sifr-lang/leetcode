package main

import "slices"

func insertionSortList(head *ListNode) *ListNode {
	var sorted []int
	for node := head; node != nil; node = node.Next {
		i := 0
		for i < len(sorted) && sorted[i] <= node.Val {
			i++
		}
		sorted = slices.Insert(sorted, i, node.Val)
	}
	var result *ListNode
	for _, v := range slices.Backward(sorted) {
		result = &ListNode{v, result}
	}
	return result
}
