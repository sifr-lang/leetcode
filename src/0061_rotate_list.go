package main

import "slices"

func rotateRight(head *ListNode, k int) *ListNode {
	var values []int
	for node := head; node != nil; node = node.Next {
		values = append(values, node.Val)
	}
	if len(values) < 2 || k%len(values) == 0 {
		return head
	}
	split := len(values) - k%len(values)
	rotated := append(slices.Clone(values[split:]), values[:split]...)
	var result *ListNode
	for _, v := range slices.Backward(rotated) {
		result = &ListNode{v, result}
	}
	return result
}
