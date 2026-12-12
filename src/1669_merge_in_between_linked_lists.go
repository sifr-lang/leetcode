package main

func mergeInBetween(list1 *ListNode, a, b int, list2 *ListNode) *ListNode {
	dummy := ListNode{Next: list1}
	before := &dummy
	for range a {
		before = before.Next
	}
	after := before.Next
	for range b - a + 1 {
		after = after.Next
	}
	before.Next = list2
	for before.Next != nil {
		before = before.Next
	}
	before.Next = after
	return dummy.Next
}
