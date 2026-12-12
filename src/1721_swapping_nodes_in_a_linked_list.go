package main

import "slices"

func swapNodes(head *ListNode, k int) *ListNode {
	var values []int
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	i, j := k-1, len(values)-k
	values[i], values[j] = values[j], values[i]
	var result *ListNode
	for _, v := range slices.Backward(values) {
		result = &ListNode{v, result}
	}
	return result
}
