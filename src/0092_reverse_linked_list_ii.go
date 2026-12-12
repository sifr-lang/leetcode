package main

import "slices"

func reverseBetween(head *ListNode, left, right int) *ListNode {
	var values []int
	for p := head; p != nil; p = p.Next {
		values = append(values, p.Val)
	}
	slices.Reverse(values[left-1 : right])
	var result *ListNode
	for _, val := range slices.Backward(values) {
		result = &ListNode{val, result}
	}
	return result
}
