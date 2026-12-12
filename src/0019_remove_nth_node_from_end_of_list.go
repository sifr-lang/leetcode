package main

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	dummy := ListNode{Next: head}
	slow, fast := &dummy, head
	for range n {
		fast = fast.Next
	}
	for fast != nil {
		slow, fast = slow.Next, fast.Next
	}
	slow.Next = slow.Next.Next
	return dummy.Next
}
