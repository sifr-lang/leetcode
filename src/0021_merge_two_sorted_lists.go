package main

import "slices"

func mergeTwoLists(a, b *ListNode) *ListNode {
	// Collect the merged values before rebuilding, leaving both inputs intact.
	var values []int
	for a != nil && b != nil {
		if a.Val < b.Val {
			values = append(values, a.Val)
			a = a.Next
		} else {
			values = append(values, b.Val)
			b = b.Next
		}
	}
	if a == nil {
		a = b
	}
	for ; a != nil; a = a.Next {
		values = append(values, a.Val)
	}
	var head *ListNode
	for _, v := range slices.Backward(values) {
		head = &ListNode{Val: v, Next: head}
	}
	return head
}
