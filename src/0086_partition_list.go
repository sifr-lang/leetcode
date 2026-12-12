package main

import "slices"

func partition(head *ListNode, x int) *ListNode {
	var before, after []int
	for p := head; p != nil; p = p.Next {
		if p.Val < x {
			before = append(before, p.Val)
		} else {
			after = append(after, p.Val)
		}
	}
	var result *ListNode
	for _, val := range slices.Backward(append(before, after...)) {
		result = &ListNode{val, result}
	}
	return result
}
