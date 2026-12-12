package main

func addTwoNumbers(a, b *ListNode) *ListNode {
	var dummy ListNode
	tail := &dummy
	for carry := 0; a != nil || b != nil || carry != 0; carry /= 10 {
		if a != nil {
			carry += a.Val
			a = a.Next
		}
		if b != nil {
			carry += b.Val
			b = b.Next
		}
		tail.Next = &ListNode{Val: carry % 10}
		tail = tail.Next
	}
	return dummy.Next
}
