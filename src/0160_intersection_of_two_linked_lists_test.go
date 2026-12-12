package main

import "testing"

func TestExample1(t *testing.T) {
	shared := list(8, 4, 5)
	headA := &ListNode{4, &ListNode{1, shared}}
	headB := &ListNode{5, &ListNode{6, &ListNode{1, shared}}}
	checkEqual(t, listText(getIntersectionNode(headA, headB)), "8->4->5")
}

func TestExample2(t *testing.T) {
	headC := list(2, 6, 4)
	headD := list(1, 5)
	checkEqual(t, listText(getIntersectionNode(headC, headD)), "None")
}
